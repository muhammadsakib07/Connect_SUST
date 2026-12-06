
import { useEffect, useState } from "react";
import { api } from "../lib/api";

function LikeButton({ postId, currentUser, onLoginRequired }) {
  const [likesCount, setLikesCount] = useState(0);
  const [liked, setLiked] = useState(false);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let cancelled = false;

    async function loadLikes() {
      try {
        const countData = await api.getLikes(postId);

        if (!cancelled) {
          setLikesCount(countData.likes_count);
        }

        if (currentUser) {
          const statusData = await api.getMyLikeStatus(postId);

          if (!cancelled) {
            setLiked(statusData.liked);
          }
        }
      } catch (error) {
        console.error("Could not load likes:", error);
      }
    }

    loadLikes();

    return () => {
      cancelled = true;
    };
  }, [postId, currentUser]);

  async function handleLike() {
    if (!currentUser) {
      onLoginRequired();
      return;
    }

    if (loading) return;

    setLoading(true);

    try {
      if (liked) {
        await api.unlikePost(postId);
        setLiked(false);
        setLikesCount((count) => Math.max(0, count - 1));
      } else {
        await api.likePost(postId);
        setLiked(true);
        setLikesCount((count) => count + 1);
      }
    } catch (error) {
      alert(error.message || "Could not update like");
    } finally {
      setLoading(false);
    }
  }

  return (
    <button
      type="button"
      className={`like-button ${liked ? "liked" : ""}`}
      onClick={handleLike}
      disabled={loading}
      aria-pressed={liked}
      aria-label={`${liked ? "Unlike" : "Like"} post. ${likesCount} ${
        likesCount === 1 ? "like" : "likes"
      }`}
    >
      <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
        <path d="M20.8 8.8c0 5.2-8.8 11-8.8 11s-8.8-5.8-8.8-11A4.8 4.8 0 0 1 12 6.4a4.8 4.8 0 0 1 8.8 2.4Z" />
      </svg>
      <span>{liked ? "Liked" : "Like"}</span>
      <span className="like-count">{likesCount}</span>
    </button>
  );
}

export default LikeButton;
