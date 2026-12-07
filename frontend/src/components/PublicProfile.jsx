import { useEffect, useState } from "react";
import { api } from "../lib/api";

export default function PublicProfile({ username, onBack, onMessage }) {
  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;

    api.getPublicProfile(username)
      .then((data) => {
        if (active) setProfile(data);
      })
      .catch((requestError) => {
        if (active) setError(requestError.message || "Could not load profile.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [username]);

  if (loading) {
    return <div className="feed-message">Loading profile...</div>;
  }
  if (error || !profile) {
    return (
      <section className="profile-page">
        <button type="button" className="public-profile-back" onClick={onBack}>
          Back to posts
        </button>
        <p className="profile-error" role="alert">{error || "Profile not found."}</p>
      </section>
    );
  }

  return (
    <div className="profile-page">
      <button type="button" className="public-profile-back" onClick={onBack}>
        Back to posts
      </button>
      <section className="profile-card">
        <div className="profile-avatar-large">
          {profile.avatar_url ? (
            <img src={profile.avatar_url} alt={`${profile.full_name}'s profile`} />
          ) : (
            (profile.full_name || "S").charAt(0).toUpperCase()
          )}
        </div>
        <h2>{profile.full_name}</h2>
        <p>@{profile.username}</p>
        {profile.is_verified && (
          <span className="verified-label">✓ Verified Student</span>
        )}
        <p className="profile-bio">{profile.bio || "No bio added yet."}</p>
        <p>{profile.active_post_count} active posts</p>
        {profile.is_verified && onMessage && (
          <button
            type="button"
            className="public-profile-message"
            onClick={() => onMessage(profile)}
          >
            Message
          </button>
        )}
      </section>
    </div>
  );
}
