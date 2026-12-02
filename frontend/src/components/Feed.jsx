
import { useCallback, useEffect, useState } from "react";
import { api } from "../lib/api";
import Comments from "./Comments";
import LikeButton from "./LikeButton";

function Feed({
  currentUser,
  onLoginRequired,
  searchQuery = "",
  selectedCategory = "",
  refreshKey = 0,
}) {
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [editingPostId, setEditingPostId] = useState(null);
    const [editForm, setEditForm] = useState({
      title: "",
      content: "",
    });
    const [actionLoading, setActionLoading] = useState(false);

  const loadPosts = useCallback(async () => {
    try {
      setLoading(true);
      setError("");

      let data;

      if (searchQuery.trim()) {
        data = await api.searchPosts(searchQuery.trim(), 20, 0);
      } else if (selectedCategory) {
        data = await api.getCategoryPosts(selectedCategory, 20, 0);
      } else {
        data = await api.getFeed(20, 0);
      }

      setPosts(data.posts || []);
    } catch (err) {
      setError(err.message || "Unable to load posts.");
    } finally {
      setLoading(false);
    }
  }, [searchQuery, selectedCategory, refreshKey]);

  useEffect(() => {
    loadPosts();
  }, [loadPosts]);

  function startEditing(post) {
  setEditingPostId(post.id);
  setEditForm({
    title: post.title,
    content: post.content,
  });
}

async function handleUpdatePost(postId) {
  if (!editForm.title.trim() || !editForm.content.trim()) {
    alert("Title and content are required.");
    return;
  }

  try {
    setActionLoading(true);

    await api.updatePost(postId, {
      title: editForm.title.trim(),
      content: editForm.content.trim(),
    });

    setEditingPostId(null);
    await loadPosts();
  } catch (err) {
    alert(err.message || "Could not update post.");
  } finally {
    setActionLoading(false);
  }
}

async function handleDeletePost(postId) {
  const confirmed = window.confirm(
    "Are you sure you want to delete this post?"
  );

  if (!confirmed) return;

  try {
    setActionLoading(true);
    await api.deletePost(postId);
    await loadPosts();
      } catch (err) {
        alert(err.message || "Could not delete post.");
      } finally {
        setActionLoading(false);
      }
    }

        async function handleStatusChange(postId, status) {
      try {
        setActionLoading(true);
        await api.updatePostStatus(postId, status);
        await loadPosts();
      } catch (err) {
        alert(err.message || "Could not update post status.");
      } finally {
        setActionLoading(false);
      }
    }
  if (loading) {
    return (
      <div className="feed-message">
        <div className="spinner" />
        <p>Loading community posts...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="feed-message">
        <h3>Couldn't load posts</h3>
        <p>{error}</p>
        <button className="retry-button" onClick={loadPosts}>
          Try Again
        </button>
      </div>
    );
  }

  if (posts.length === 0) {
    return (
      <div className="feed-message">
        <div className="empty-icon">✦</div>
        <h3>No matching posts found</h3>
        <p>Try another search or category.</p>
      </div>
    );
  }

  return (
    <div className="feed-list">
      {posts.map((post) => (
        <article className="post-card" key={post.id}>
          <div className="post-header">
            <div className="post-avatar">
              {post.author?.avatar_url ? (
                <img
                  src={post.author.avatar_url}
                  alt={post.author.full_name}
                />
              ) : (
                (post.author?.full_name || "S").charAt(0).toUpperCase()
              )}
            </div>

            <div className="post-author">
              <strong>{post.author?.full_name || "SUST Student"}</strong>
              <span>
                @{post.author?.username || "student"} ·{" "}
                {post.created_at
                  ? new Date(post.created_at).toLocaleString()
                  : "Recently"}
              </span>
            </div>

            {post.category_name && (
              <span className="post-category">{post.category_name}</span>
            )}
          </div>

         <div className="post-body">
  {editingPostId === post.id ? (
    <div className="post-edit-form">
      <input
        type="text"
        value={editForm.title}
        onChange={(e) =>
          setEditForm({
            ...editForm,
            title: e.target.value,
          })
        }
        placeholder="Post title"
      />

      <textarea
        value={editForm.content}
        onChange={(e) =>
          setEditForm({
            ...editForm,
            content: e.target.value,
          })
        }
        placeholder="Post content"
        rows={4}
      />

            <div className="post-management-actions">
              <button
                onClick={() => handleUpdatePost(post.id)}
                disabled={actionLoading}
              >
                Save Changes
              </button>

              <button
                onClick={() => setEditingPostId(null)}
                disabled={actionLoading}
              >
                Cancel
              </button>
            </div>
          </div>
        ) : (
          <>
            <h3>{post.title}</h3>
            <p>{post.content}</p>

            {post.location && (
              <div className="post-detail">📍 {post.location}</div>
            )}

            {post.price !== null && post.price !== undefined && (
              <div className="post-price">৳ {post.price}</div>
            )}
          </>
        )}
      </div>
      {currentUser &&
  String(currentUser.id) === String(post.author?.id) && (
    <div className="post-management">
      <div className="post-management-actions">
        <button
          onClick={() => startEditing(post)}
          disabled={actionLoading || editingPostId !== null}
        >
          Edit
        </button>

        <button
          onClick={() => handleDeletePost(post.id)}
          disabled={actionLoading}
        >
          Delete
        </button>

        {post.status === "active" && (
          <button
            onClick={() => handleStatusChange(post.id, "closed")}
            disabled={actionLoading}
          >
            Close
          </button>
        )}

        {post.status === "closed" && (
          <button
            onClick={() => handleStatusChange(post.id, "active")}
            disabled={actionLoading}
          >
            Reactivate
          </button>
        )}

        {post.post_type === "marketplace" &&
          post.status === "active" && (
            <button
              onClick={() => handleStatusChange(post.id, "sold")}
              disabled={actionLoading}
            >
              Mark as Sold
            </button>
          )}
      </div>
    </div>
  )}
          <LikeButton
            postId={post.id}
            currentUser={currentUser}
            onLoginRequired={onLoginRequired}
          />

          <Comments
            postId={post.id}
            currentUser={currentUser}
            onLoginRequired={onLoginRequired}
          />

          <div className="post-footer">
            <span>{post.post_type?.replace("_", " ") || "general"}</span>
            <span>
              {post.status === "active" ? "● Active" : post.status}
            </span>
          </div>
        </article>
      ))}
    </div>
  );
}

export default Feed;
