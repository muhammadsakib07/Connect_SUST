
import { useEffect, useState } from "react";
import { api } from "../lib/api";

export default function Comments({ postId, currentUser, onLoginRequired }) {
    const [comments, setComments] = useState([]);
    const [content, setContent] = useState("");
    const [loading, setLoading] = useState(true);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState("");

    async function loadComments() {
        try {
            setLoading(true);
            const data = await api.getComments(postId);
            setComments(data.comments || []);
            setError("");
        } catch (err) {
            setError(err.message || "Could not load comments.");
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        loadComments();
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
            setError("");

            await api.createComment(postId, trimmedContent);
            setContent("");
            await loadComments();
        } catch (err) {
            setError(err.message || "Could not submit comment.");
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
