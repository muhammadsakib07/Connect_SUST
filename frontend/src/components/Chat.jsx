import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../lib/api";
import "./Chat.css";

function displayName(user) {
  return user?.full_name || user?.username || "SUST student";
}

export default function Chat({ currentUser, initialUser, onInitialUserHandled }) {
  const [conversations, setConversations] = useState([]);
  const [activeId, setActiveId] = useState(null);
  const [messages, setMessages] = useState([]);
  const [historyFor, setHistoryFor] = useState(null);
  const [draft, setDraft] = useState("");
  const [loading, setLoading] = useState(true);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [error, setError] = useState("");
  const [connection, setConnection] = useState("connecting");
  const [socketVersion, setSocketVersion] = useState(0);
  const [refreshVersion, setRefreshVersion] = useState(0);
  const socketRef = useRef(null);
  const bottomRef = useRef(null);
  const activeConversation = conversations.find((item) => item.id === activeId);
  const visibleMessages = historyFor === activeId ? messages : [];

  const loadConversations = useCallback(async () => {
    const data = await api.getChatConversations();
    const list = data.conversations || [];
    setConversations(list);
    setActiveId((selected) => selected && list.some((item) => item.id === selected)
      ? selected
      : list[0]?.id ?? null);
    return list;
  }, []);

  useEffect(() => {
    let active = true;
    api.getChatConversations()
      .then((data) => {
        if (!active) return;
        const list = data.conversations || [];
        setConversations(list);
        setActiveId((selected) => selected && list.some((item) => item.id === selected)
          ? selected
          : list[0]?.id ?? null);
        setError("");
      })
      .catch((requestError) => active && setError(requestError.message || "Could not load conversations."))
      .finally(() => active && setLoading(false));
    return () => { active = false; };
  }, [refreshVersion]);

  useEffect(() => {
    if (!initialUser?.id) return;
    let active = true;
    api.startChatConversation(initialUser.id)
      .then(async ({ conversation_id: id }) => {
        await loadConversations();
        if (active) setActiveId(id);
      })
      .catch((requestError) => active && setError(requestError.message || "Could not start this conversation."))
      .finally(() => {
        if (active) onInitialUserHandled?.();
      });
    return () => { active = false; };
  }, [initialUser, loadConversations, onInitialUserHandled]);

  useEffect(() => {
    let active = true;
    let socket;
    let retryTimer;
    async function connect() {
      setConnection("connecting");
      try {
        const { ticket } = await api.createChatWebSocketTicket();
        if (!active) return;
        socket = new WebSocket(api.chatWebSocketURL(ticket));
        socketRef.current = socket;
        socket.onopen = () => active && setConnection("connected");
        socket.onmessage = (event) => {
          let payload;
          try { payload = JSON.parse(event.data); } catch { return; }
          if (payload.type === "message.created" && payload.message) {
            const message = payload.message;
            setConversations((items) => items
              .map((item) => item.id === payload.conversation_id
                ? {
                    ...item,
                    latest_message: message,
                    unread_count: message.sender_id === Number(currentUser.id)
                      ? item.unread_count
                      : payload.conversation_id === activeId ? 0 : item.unread_count + 1,
                  }
                : item)
              .sort((left, right) => new Date(right.latest_message?.created_at || 0) - new Date(left.latest_message?.created_at || 0)));
            if (payload.conversation_id === activeId) {
              setHistoryFor(activeId);
              setMessages((items) => items.some((item) => item.id === message.id)
                ? items
                : [...items, message]);
              if (message.sender_id !== Number(currentUser.id)) {
                api.markChatRead(payload.conversation_id).catch(() => {});
              }
            }
          } else if (payload.type === "error") {
            setError(payload.error || "Message could not be sent.");
          }
        };
        socket.onerror = () => socket.close();
        socket.onclose = () => {
          if (!active) return;
          setConnection("reconnecting");
          retryTimer = window.setTimeout(() => setSocketVersion((value) => value + 1), 2000);
        };
      } catch {
        if (active) {
          setConnection("reconnecting");
          retryTimer = window.setTimeout(() => setSocketVersion((value) => value + 1), 3000);
        }
      }
    }
    connect();
    return () => {
      active = false;
      window.clearTimeout(retryTimer);
      socket?.close();
      if (socketRef.current === socket) socketRef.current = null;
    };
  }, [activeId, currentUser.id, socketVersion]);

  useEffect(() => {
    if (!activeId) return;
    let active = true;
    api.getChatHistory(activeId)
      .then((data) => {
        if (!active) return;
        setMessages(data.messages || []);
        setHistoryFor(activeId);
        setHasMore(Boolean(data.has_more));
        setError("");
        api.markChatRead(activeId).catch(() => {});
        setConversations((items) => items.map((item) => item.id === activeId ? { ...item, unread_count: 0 } : item));
      })
      .catch((requestError) => active && setError(requestError.message || "Could not load messages."));
    return () => { active = false; };
  }, [activeId]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth", block: "end" });
  }, [messages.length, activeId]);

  async function loadOlder() {
    if (!visibleMessages.length || historyLoading) return;
    setHistoryLoading(true);
    try {
      const data = await api.getChatHistory(activeId, { before: visibleMessages[0].id });
      setMessages((items) => [...(data.messages || []), ...items]);
      setHasMore(Boolean(data.has_more));
    } catch (requestError) {
      setError(requestError.message || "Could not load older messages.");
    } finally {
      setHistoryLoading(false);
    }
  }

  async function sendMessage(event) {
    event.preventDefault();
    const content = draft.trim();
    if (!content || !activeId) return;
    const socket = socketRef.current;
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ type: "message.send", conversation_id: activeId, content }));
      setDraft("");
      setError("");
      return;
    }
    try {
      const message = await api.sendChatMessage(activeId, content);
      setMessages((items) => items.some((item) => item.id === message.id) ? items : [...items, message]);
      setDraft("");
      setError("");
      setRefreshVersion((value) => value + 1);
    } catch (requestError) {
      setError(requestError.message || "Could not send message.");
    }
  }

  return (
    <section className="chat-workspace" aria-label="Messages">
      <aside className="chat-list-panel">
        <div className="chat-panel-heading">
          <div><p className="eyebrow">YOUR COMMUNITY</p><h2>Messages</h2></div>
          <button type="button" aria-label="Refresh conversations" onClick={() => setRefreshVersion((value) => value + 1)}>↻</button>
        </div>
        {loading ? <p className="chat-empty">Loading conversations…</p> : conversations.length === 0 ? (
          <p className="chat-empty">No conversations yet. Open a student profile and choose Message to start one.</p>
        ) : conversations.map((conversation) => (
          <button key={conversation.id} type="button" className={`chat-conversation ${conversation.id === activeId ? "selected" : ""}`} onClick={() => setActiveId(conversation.id)}>
            <span className="chat-avatar">{conversation.other_user.avatar_url ? <img src={conversation.other_user.avatar_url} alt="" /> : displayName(conversation.other_user).charAt(0).toUpperCase()}</span>
            <span className="chat-conversation-copy"><strong>{displayName(conversation.other_user)}</strong><small>{conversation.latest_message?.content || "Start a conversation"}</small></span>
            {conversation.unread_count > 0 && <span className="chat-unread">{conversation.unread_count}</span>}
          </button>
        ))}
      </aside>

      <div className="chat-thread-panel">
        {activeConversation ? <>
          <header className="chat-thread-header">
            <span className="chat-avatar">{activeConversation.other_user.avatar_url ? <img src={activeConversation.other_user.avatar_url} alt="" /> : displayName(activeConversation.other_user).charAt(0).toUpperCase()}</span>
            <div><strong>{displayName(activeConversation.other_user)}</strong><small>@{activeConversation.other_user.username}</small></div>
            <span className={`chat-connection ${connection}`}><i />{connection === "connected" ? "Live" : connection === "connecting" ? "Connecting" : "Reconnecting"}</span>
          </header>
          <div className="chat-message-list" aria-live="polite">
            {historyFor === activeId && hasMore && <button className="chat-load-older" type="button" disabled={historyLoading} onClick={loadOlder}>{historyLoading ? "Loading…" : "Load older messages"}</button>}
            {visibleMessages.length === 0 && <p className="chat-empty">Say hello to start the conversation.</p>}
            {visibleMessages.map((message) => <div key={message.id} className={`chat-message ${message.sender_id === Number(currentUser.id) ? "mine" : "theirs"}`}><p>{message.content}</p><time>{new Date(message.created_at).toLocaleString([], { dateStyle: "short", timeStyle: "short" })}</time></div>)}
            <div ref={bottomRef} />
          </div>
          <form className="chat-compose" onSubmit={sendMessage}>
            <textarea aria-label="Write a message" placeholder="Write a message…" maxLength={4000} rows={1} value={draft} onChange={(event) => setDraft(event.target.value)} onKeyDown={(event) => { if (event.key === "Enter" && !event.shiftKey) { event.preventDefault(); event.currentTarget.form.requestSubmit(); } }} />
            <button type="submit" disabled={!draft.trim()} aria-label="Send message">Send</button>
          </form>
        </> : <div className="chat-no-selection"><span>✉</span><h2>Your messages</h2><p>Choose a conversation or start one from a student profile.</p></div>}
        {error && <p className="chat-error" role="alert">{error}</p>}
      </div>
    </section>
  );
}
