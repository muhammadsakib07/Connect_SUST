package handlers

import (
	"sync"
)

const (
	chatClientQueueSize = 64
	maxChatConnections  = 5
)

type chatHubClient struct {
	outgoing chan []byte
	done     chan struct{}
	stopOnce sync.Once
}

func (c *chatHubClient) stop() {
	c.stopOnce.Do(func() { close(c.done) })
}

type ChatHub struct {
	mu      sync.Mutex
	clients map[int64]map[*chatHubClient]struct{}
	closed  bool
}

func NewChatHub() *ChatHub {
	return &ChatHub{clients: make(map[int64]map[*chatHubClient]struct{})}
}

func (h *ChatHub) subscribe(userID int64) (*chatHubClient, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.clients[userID]) >= maxChatConnections {
		return nil, false
	}
	client := &chatHubClient{
		outgoing: make(chan []byte, chatClientQueueSize),
		done:     make(chan struct{}),
	}
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*chatHubClient]struct{})
	}
	h.clients[userID][client] = struct{}{}
	return client, true
}

func (h *ChatHub) unsubscribe(userID int64, client *chatHubClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients := h.clients[userID]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.clients, userID)
		}
	}
	client.stop()
}

func (h *ChatHub) publish(userIDs []int64, message []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, userID := range userIDs {
		for client := range h.clients[userID] {
			select {
			case <-client.done:
			case client.outgoing <- message:
			default:
				client.stop()
			}
		}
	}
}

func (h *ChatHub) Shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for _, clients := range h.clients {
		for client := range clients {
			client.stop()
		}
	}
	h.clients = make(map[int64]map[*chatHubClient]struct{})
}
