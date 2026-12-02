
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
      className={`like-button ${liked ? "liked" : ""}`}
      onClick={handleLike}
      disabled={loading}
    >
      {liked ? "♥ Liked" : "♡ Like"} · {likesCount}
    </button>
  );
}

export default LikeButton;
