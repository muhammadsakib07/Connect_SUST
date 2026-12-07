
import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../lib/api";
import {
  countPostContentCharacters,
  limitPostContent,
  MAX_POST_CONTENT_CODE_UNITS,
  MAX_POST_CONTENT_LENGTH,
} from "../lib/postContent";
import Comments from "./Comments";
import LikeButton from "./LikeButton";

const PAGE_SIZE = 20;
// Keep requests within the backend's accepted offset range.
const MAX_PAGE_OFFSET = 10000;

function formatPostTimestamp(value) {
  if (!value) return "Recently";

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Recently";

  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function Feed({
  currentUser,
  onLoginRequired,
  onViewProfile,
  searchQuery = "",
  selectedCategory = "",
  refreshKey = 0,
  targetPostId = null,
  targetPostKey = 0,
}) {
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [loadedRequestKey, setLoadedRequestKey] = useState(null);
  const [error, setError] = useState("");
  const [offset, setOffset] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [loadMoreError, setLoadMoreError] = useState("");
  const requestGeneration = useRef(0);
  const [editingPostId, setEditingPostId] = useState(null);
  const [editForm, setEditForm] = useState({
    title: "",
    content: "",
  });
  const [actionLoading, setActionLoading] = useState(false);
  const [loadedTarget, setLoadedTarget] = useState(null);
  const isSearching = Boolean(searchQuery.trim());
  const isShortSearch = isSearching && searchQuery.trim().length < 2;
  const isFilteringCategory = Boolean(selectedCategory);
  const requestKey = JSON.stringify([
    searchQuery.trim(),
    selectedCategory,
    refreshKey,
  ]);
  const isLoading = loading || loadedRequestKey !== requestKey;
  const canLoadMore = hasMore && offset <= MAX_PAGE_OFFSET;
  const reachedPaginationLimit = offset > MAX_PAGE_OFFSET;
  const isCurrentTarget = loadedTarget?.postId === targetPostId
    && loadedTarget?.requestId === targetPostKey;
  const targetPost = isCurrentTarget ? loadedTarget.post : null;
  const targetPostError = isCurrentTarget ? loadedTarget.error : "";
  const displayPosts = targetPost && !posts.some(
    (post) => String(post.id) === String(targetPost.id)
  )
    ? [targetPost, ...posts]
    : posts;

  const fetchPosts = useCallback((pageOffset) => {
    if (searchQuery.trim()) {
      return api.searchPosts(searchQuery.trim(), PAGE_SIZE, pageOffset);
    }
    if (selectedCategory) {
      return api.getCategoryPosts(selectedCategory, PAGE_SIZE, pageOffset);
    }
    return api.getFeed(PAGE_SIZE, pageOffset);
  }, [searchQuery, selectedCategory]);

  const loadPosts = useCallback(async () => {
    const generation = ++requestGeneration.current;
    try {
      setLoading(true);
      setError("");
      setLoadingMore(false);
      setLoadMoreError("");

      const data = await fetchPosts(0);
      if (generation !== requestGeneration.current) return;

      const firstPage = data.posts || [];
      setPosts(firstPage);
      setOffset(firstPage.length);
      setHasMore(Boolean(data.has_more));
      setLoadedRequestKey(requestKey);
    } catch (err) {
      if (generation === requestGeneration.current) {
        setError(err.message || "Unable to load posts.");
      }
    } finally {
      if (generation === requestGeneration.current) {
        setLoading(false);
        setLoadedRequestKey(requestKey);
      }
    }
  }, [fetchPosts, requestKey]);

  useEffect(() => {
    const generation = ++requestGeneration.current;
    let active = true;

    async function loadInitialPosts() {
      const query = searchQuery.trim();
      if (query && query.length < 2) {
        setPosts([]);
        setOffset(0);
        setHasMore(false);
        setError("");
        setLoading(false);
        setLoadingMore(false);
        setLoadMoreError("");
        setLoadedRequestKey(requestKey);
        return;
      }

      try {
        const data = await fetchPosts(0);
        if (!active || generation !== requestGeneration.current) return;

        const firstPage = data.posts || [];
        setPosts(firstPage);
        setOffset(firstPage.length);
        setHasMore(Boolean(data.has_more));
        setError("");
      } catch (err) {
        if (active && generation === requestGeneration.current) {
          setError(err.message || "Unable to load posts.");
        }
      } finally {
        if (active && generation === requestGeneration.current) {
          setLoading(false);
          setLoadingMore(false);
          setLoadMoreError("");
          setLoadedRequestKey(requestKey);
        }
      }
    }

    void loadInitialPosts();

    return () => {
      active = false;
    };
  }, [fetchPosts, requestKey, searchQuery]);

  useEffect(() => {
    if (!targetPostId) return;

    let active = true;

    api.getPost(targetPostId)
      .then((post) => {
        if (active) {
          setLoadedTarget({
            postId: targetPostId,
            requestId: targetPostKey,
            post,
            error: "",
          });
        }
      })
      .catch((err) => {
        if (active) {
          setLoadedTarget({
            postId: targetPostId,
            requestId: targetPostKey,
            post: null,
            error: err.message || "Could not load this post.",
          });
        }
      });

    return () => {
      active = false;
    };
  }, [targetPostId, targetPostKey]);

  useEffect(() => {
    if (!targetPost || isLoading || error) return;

    document.getElementById(`post-${targetPost.id}`)?.scrollIntoView({
      behavior: "smooth",
      block: "center",
    });
  }, [targetPost, targetPostId, isLoading, error]);

  async function loadMore() {
    if (loadingMore || offset > MAX_PAGE_OFFSET) return;

    const generation = requestGeneration.current;
    try {
      setLoadingMore(true);
      setLoadMoreError("");

      const data = await fetchPosts(offset);
      if (generation !== requestGeneration.current) return;

      const nextPage = data.posts || [];
      setPosts((current) => [...current, ...nextPage]);
      setOffset((current) => current + nextPage.length);
      setHasMore(Boolean(data.has_more));
    } catch (err) {
      if (generation === requestGeneration.current) {
        setLoadMoreError(err.message || "Unable to load more posts.");
      }
    } finally {
      if (generation === requestGeneration.current) {
        setLoadingMore(false);
      }
    }
  }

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

  if (isShortSearch) {
    return (
      <div className="feed-message feed-status-message" role="status">
        <h3>Keep searching</h3>
        <p>Enter at least two characters to search community posts.</p>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="feed-message feed-status-message" role="status" aria-live="polite">
        <div className="spinner" aria-hidden="true" />
        <h3>
          {isSearching
            ? "Searching community posts"
            : isFilteringCategory
              ? "Loading category posts"
              : "Loading the community feed"}
        </h3>
        <p>Fetching posts shared with the SUST community.</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="feed-message feed-status-message" role="alert">
        <h3>Couldn't load posts</h3>
        <p>{error}</p>
        <button type="button" className="retry-button" onClick={loadPosts}>
          Try Again
        </button>
      </div>
    );
  }

  if (displayPosts.length === 0) {
    return (
      <>
        {targetPostError && (
          <div className="feed-message feed-status-message" role="alert">
            <p>Unable to open this post: {targetPostError}</p>
          </div>
        )}
        <div className="feed-message feed-empty-state" role="status">
          <div className="empty-icon" aria-hidden="true">✦</div>
          <h3>
            {isSearching
              ? `No results for “${searchQuery.trim()}”`
              : isFilteringCategory
                ? "No posts in this category yet"
                : "No community posts yet"}
          </h3>
          <p>
            {isSearching
              ? "Try a different search term."
              : isFilteringCategory
                ? "There are no active posts in this category right now."
                : "Be the first to share an update with the SUST community."}
          </p>
        </div>
      </>
    );
  }

  return (
    <>
      {targetPostError && (
        <div className="feed-message feed-status-message" role="alert">
          <p>Unable to open this post: {targetPostError}</p>
        </div>
      )}
      <div className="feed-list">
        {displayPosts.map((post) => (
          <article className="post-card" id={`post-${post.id}`} key={post.id}>
            <div className="post-header">
              <div className="post-avatar">
                {post.author?.avatar_url ? (
                  <img
                    src={post.author.avatar_url}
                    alt={`${post.author.full_name || "Student"}'s profile`}
                  />
                ) : (
                  (post.author?.full_name || "S").charAt(0).toUpperCase()
                )}
              </div>

              <div className="post-author">
                <strong>{post.author?.full_name || "SUST Student"}</strong>
                <span>
                  {post.author?.username ? (
                    <button
                      type="button"
                      className="post-author-profile-link"
                      onClick={() => onViewProfile?.(post.author.username)}
                    >
                      @{post.author.username}
                    </button>
                  ) : (
                    "@student"
                  )}
                  <span className="post-meta-separator" aria-hidden="true">·</span>
                  <time dateTime={post.created_at || undefined}>
                    {formatPostTimestamp(post.created_at)}
                  </time>
                </span>
              </div>

              <div className="post-badges">
                {post.category_name && (
                  <span className="post-category">{post.category_name}</span>
                )}
                {post.status && (
                  <span className={`post-status post-status-${post.status}`}>
                    {post.status === "active"
                      ? "Active"
                      : post.status.replace(/_/g, " ")}
                  </span>
                )}
              </div>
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
                    onChange={(e) => setEditForm((current) => ({
                      ...current,
                      content: limitPostContent(e.target.value),
                    }))}
                    maxLength={MAX_POST_CONTENT_CODE_UNITS}
                    aria-label="Post content"
                    aria-describedby={`post-content-limit-${post.id}`}
                    placeholder="Post content"
                    rows={4}
                  />
                  <p id={`post-content-limit-${post.id}`} className="form-help">
                    {countPostContentCharacters(editForm.content)} / {MAX_POST_CONTENT_LENGTH.toLocaleString()} characters
                  </p>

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

                  {(post.location || (post.price !== null && post.price !== undefined)) && (
                    <div className="post-details">
                      {post.location && (
                        <div className="post-detail post-location">
                          <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
                            <path d="M20 10c0 5-8 12-8 12S4 15 4 10a8 8 0 1 1 16 0Z" />
                            <circle cx="12" cy="10" r="2.5" />
                          </svg>
                          <span>{post.location}</span>
                        </div>
                      )}

                      {post.price !== null && post.price !== undefined && (
                        <div className="post-price">
                          <span>Price</span>
                          <strong>
                            ৳ {Number(post.price).toLocaleString(undefined, {
                              maximumFractionDigits: 2,
                            })}
                          </strong>
                        </div>
                      )}
                    </div>
                  )}
                </>
              )}
            </div>

            {post.images?.length > 0 && (
              <div className="post-image-gallery" aria-label="Post images">
                {post.images.map((image, index) => (
                  <img
                    key={image.id || image.image_url}
                    src={image.image_url}
                    alt={`Image ${index + 1} for ${post.title}`}
                    loading="lazy"
                    decoding="async"
                  />
                ))}
              </div>
            )}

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

            <div className="post-engagement">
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
            </div>

            <div className="post-footer">
              <span className="post-type">
                {post.post_type?.replace("_", " ") || "general"}
              </span>
            </div>
          </article>
        ))}
      </div>
      {loadMoreError && (
        <div className="load-more-error" role="alert">
          <span>{loadMoreError}</span>
          <button type="button" onClick={loadMore} disabled={loadingMore}>
            Retry
          </button>
        </div>
      )}
      {canLoadMore && (
        <div className="load-more-wrap">
          <button
            type="button"
            className="load-more-button"
            onClick={loadMore}
            disabled={loadingMore}
          >
            {loadingMore ? "Loading more posts..." : "Load more posts"}
          </button>
        </div>
      )}
      {reachedPaginationLimit && (
        <p className="load-more-end-message" role="status">
          You've reached the maximum number of results available to load.
        </p>
      )}
    </>
  );
}

export default Feed;
