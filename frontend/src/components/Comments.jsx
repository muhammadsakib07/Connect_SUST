
import { useEffect, useState } from "react";
import { api } from "../lib/api";

export default function Comments({ postId, currentUser, onLoginRequired }) {
    const [commentsState, setCommentsState] = useState(() => ({
        postId,
        comments: [],
        loading: true,
        error: "",
    }));
    const [content, setContent] = useState("");
    const [submitting, setSubmitting] = useState(false);
    const currentCommentsState =
        commentsState.postId === postId
            ? commentsState
            : { postId, comments: [], loading: true, error: "" };
    const { comments, loading, error } = currentCommentsState;

    async function loadComments() {
        setCommentsState((current) => ({
            postId,
            comments: current.postId === postId ? current.comments : [],
            loading: true,
            error: "",
        }));

        try {
            const data = await api.getComments(postId);
            setCommentsState({
                postId,
                comments: data.comments || [],
                loading: false,
                error: "",
            });
        } catch (err) {
            setCommentsState((current) => ({
                postId,
                comments: current.postId === postId ? current.comments : [],
                loading: false,
                error: err.message || "Could not load comments.",
            }));
        }
    }

    useEffect(() => {
        let active = true;

        async function fetchComments() {
            try {
                const data = await api.getComments(postId);
                if (active) {
                    setCommentsState({
                        postId,
                        comments: data.comments || [],
                        loading: false,
                        error: "",
                    });
                }
            } catch (err) {
                if (active) {
                    setCommentsState({
                        postId,
                        comments: [],
                        loading: false,
                        error: err.message || "Could not load comments.",
                    });
                }
            }
        }

        void fetchComments();

        return () => {
            active = false;
        };
    }, [postId]);

    async function handleSubmit(e) {
        e.preventDefault();

        if (!currentUser) {
            onLoginRequired();
            return;
        }

        const trimmedContent = content.trim();
        if (!trimmedContent) return;

        try {
            setSubmitting(true);

            await api.createComment(postId, trimmedContent);
            setContent("");
            await loadComments();
        } catch (err) {
            setCommentsState((current) => ({
                postId,
                comments: current.postId === postId ? current.comments : [],
                loading: current.postId === postId ? current.loading : false,
                error: err.message || "Could not submit comment.",
            }));
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <div className="comments-section">
            <div className="comments-heading">
                Comments ({comments.length})
            </div>

            {loading ? (
                <p className="comments-message">Loading comments...</p>
            ) : comments.length === 0 ? (
                <p className="comments-message">No comments yet. Start the conversation!</p>
            ) : (
                <div className="comments-list">
                    {comments.map((comment) => (
                        <div className="comment-item" key={comment.id}>
                            <div className="comment-avatar">
                                {(comment.author.full_name || "U")
                                    .charAt(0)
                                    .toUpperCase()}
                            </div>

                            <div className="comment-body">
                                <strong>{comment.author.full_name}</strong>
                                <p>{comment.content}</p>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {error && <p className="comments-error">{error}</p>}

            <form className="comment-form" onSubmit={handleSubmit}>
                <input
                    type="text"
                    placeholder={
                        currentUser ? "Write a comment..." : "Log in to comment..."
                    }
                    value={content}
                    onChange={(e) => setContent(e.target.value)}
                    maxLength={1000}
                    disabled={!currentUser || submitting}
                />

                {currentUser ? (
                    <button
                        type="submit"
                        disabled={submitting || !content.trim()}
                    >
                        {submitting ? "Posting..." : "Comment"}
                    </button>
                ) : (
                    <button type="button" onClick={onLoginRequired}>
                        Log In
                    </button>
                )}
            </form>
        </div>
    );
}
