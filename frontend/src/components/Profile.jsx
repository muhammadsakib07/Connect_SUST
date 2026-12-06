
import { useEffect, useState } from "react";
import { api } from "../lib/api";
import {
    countPostContentCharacters,
    limitPostContent,
    MAX_POST_CONTENT_CODE_UNITS,
    MAX_POST_CONTENT_LENGTH,
} from "../lib/postContent";

export default function Profile({ onLogout }) {
    const [profile, setProfile] = useState(null);
    const [posts, setPosts] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [editing, setEditing] = useState(false);
    const [saving, setSaving] = useState(false);
        const [editingPostId, setEditingPostId] = useState(null);
    const [postForm, setPostForm] = useState({
        title: "",
        content: "",
    });
    const [postActionLoading, setPostActionLoading] = useState(false);

    const [form, setForm] = useState({
        full_name: "",
        bio: "",
        avatar_url: "",
    });

    useEffect(() => {
        async function loadProfile() {
            try {
                setLoading(true);

                const [profileData, postsData] = await Promise.all([
                    api.getMyProfile(),
                    api.getMyPosts(),
                ]);

                setProfile(profileData);
                setPosts(postsData.posts || []);

                setForm({
                    full_name: profileData.full_name || "",
                    bio: profileData.bio || "",
                    avatar_url: profileData.avatar_url || "",
                });
            } catch (err) {
                setError(err.message || "Could not load profile.");
            } finally {
                setLoading(false);
            }
        }

        loadProfile();
    }, []);

    async function handleUpdate(e) {
        e.preventDefault();

        try {
            setSaving(true);
            setError("");

            await api.updateMyProfile(form);

            const updatedProfile = await api.getMyProfile();

            setProfile(updatedProfile);
            setEditing(false);
        } catch (err) {
            setError(err.message || "Could not update profile.");
        } finally {
            setSaving(false);
        }
    }
    async function reloadMyPosts() {
    const data = await api.getMyPosts();
    setPosts(data.posts || []);
}

function startPostEditing(post) {
    setEditingPostId(post.id);
    setPostForm({
        title: post.title,
        content: post.content,
    });
}

async function handlePostUpdate(postId) {
    if (!postForm.title.trim() || !postForm.content.trim()) {
        alert("Title and content are required.");
        return;
    }

    try {
        setPostActionLoading(true);

        await api.updatePost(postId, {
            title: postForm.title.trim(),
            content: postForm.content.trim(),
        });

        setEditingPostId(null);
        await reloadMyPosts();
    } catch (err) {
        alert(err.message || "Could not update post.");
    } finally {
        setPostActionLoading(false);
    }
}

async function handlePostDelete(postId) {
    if (!window.confirm("Are you sure you want to delete this post?")) {
        return;
    }

    try {
        setPostActionLoading(true);
        await api.deletePost(postId);
        await reloadMyPosts();
    } catch (err) {
        alert(err.message || "Could not delete post.");
    } finally {
        setPostActionLoading(false);
    }
}

async function handlePostStatus(postId, status) {
    try {
        setPostActionLoading(true);

        await api.updatePostStatus(postId, status);

        await reloadMyPosts();
    } catch (err) {
        alert(err.message || "Could not update post status.");
    } finally {
        setPostActionLoading(false);
    }
}

    if (loading) {
        return <div className="feed-message">Loading profile...</div>;
    }

    if (error && !profile) {
        return <div className="feed-message">{error}</div>;
    }

    return (
        <div className="profile-page">
            <div className="profile-page-header">
                <h2>My Profile</h2>

                <button onClick={onLogout} className="logout-button">
                    Log Out
                </button>
            </div>

            {error && <p className="profile-error">{error}</p>}

            <section className="profile-card">
                <div className="profile-avatar-large">
                    {profile?.avatar_url ? (
                        <img src={profile.avatar_url} alt={profile.full_name} />
                    ) : (
                        (profile?.full_name || "S").charAt(0).toUpperCase()
                    )}
                </div>

                {!editing ? (
                    <>
                        <h2>{profile?.full_name}</h2>
                        <p>@{profile?.username}</p>

                        {profile?.is_verified && (
                            <span className="verified-label">✓ Verified Student</span>
                        )}

                        <p className="profile-bio">
                            {profile?.bio || "No bio added yet."}
                        </p>

                        <button
                            className="edit-profile-button"
                            onClick={() => setEditing(true)}
                        >
                            Edit Profile
                        </button>
                    </>
                ) : (
                    <form className="profile-edit-form" onSubmit={handleUpdate}>
                        <label>Full Name</label>
                        <input
                            value={form.full_name}
                            onChange={(e) =>
                                setForm({ ...form, full_name: e.target.value })
                            }
                            required
                        />

                        <label>Bio</label>
                        <textarea
                            value={form.bio}
                            onChange={(e) =>
                                setForm({ ...form, bio: e.target.value })
                            }
                            maxLength={500}
                        />

                        <label>Avatar URL</label>
                        <input
                            value={form.avatar_url}
                            onChange={(e) =>
                                setForm({ ...form, avatar_url: e.target.value })
                            }
                            placeholder="https://example.com/photo.jpg"
                        />

                        <button type="submit" disabled={saving}>
                            {saving ? "Saving..." : "Save Changes"}
                        </button>

                        <button
                            type="button"
                            onClick={() => setEditing(false)}
                        >
                            Cancel
                        </button>
                    </form>
                )}
            </section>

            
<section className="my-posts-section">
    <h2>My Posts ({posts.length})</h2>

    {posts.length === 0 ? (
        <p>You haven't created any posts yet.</p>
    ) : (
        <div className="feed-list">
            {posts.map((post) => (
                <article className="post-card" key={post.id}>
                    {editingPostId === post.id ? (
                        <div className="post-edit-form">
                            <input
                                value={postForm.title}
                                onChange={(e) =>
                                    setPostForm({
                                        ...postForm,
                                        title: e.target.value,
                                    })
                                }
                                placeholder="Post title"
                            />

                            <textarea
                                value={postForm.content}
                                onChange={(e) => setPostForm((current) => ({
                                    ...current,
                                    content: limitPostContent(e.target.value),
                                }))}
                                maxLength={MAX_POST_CONTENT_CODE_UNITS}
                                aria-label="Post content"
                                aria-describedby={`profile-post-content-limit-${post.id}`}
                                rows={4}
                                placeholder="Post content"
                            />
                            <p id={`profile-post-content-limit-${post.id}`} className="form-help">
                                {countPostContentCharacters(postForm.content)} / {MAX_POST_CONTENT_LENGTH.toLocaleString()} characters
                            </p>

                            <div className="post-management-actions">
                                <button
                                    disabled={postActionLoading}
                                    onClick={() => handlePostUpdate(post.id)}
                                >
                                    Save Changes
                                </button>

                                <button
                                    disabled={postActionLoading}
                                    onClick={() => setEditingPostId(null)}
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    ) : (
                        <>
                            <div className="post-body">
                                <h3>{post.title}</h3>
                                <p>{post.content}</p>
                            </div>

                            <div className="post-footer">
                                <span>{post.category_name || post.post_type}</span>
                                <span>Status: {post.status}</span>
                            </div>

                            <div className="post-management">
                                <div className="post-management-actions">
                                    {post.status === "active" && (
                                        <>
                                            <button
                                                disabled={postActionLoading || editingPostId !== null}
                                                onClick={() => startPostEditing(post)}
                                            >
                                                Edit
                                            </button>

                                            <button
                                                disabled={postActionLoading}
                                                onClick={() => handlePostStatus(post.id, "closed")}
                                            >
                                                Close
                                            </button>

                                            <button
                                                disabled={postActionLoading}
                                                onClick={() => handlePostDelete(post.id)}
                                            >
                                                Delete
                                            </button>

                                            {post.post_type === "marketplace" && (
                                                <button
                                                    disabled={postActionLoading}
                                                    onClick={() => handlePostStatus(post.id, "sold")}
                                                >
                                                    Mark as Sold
                                                </button>
                                            )}
                                        </>
                                    )}

                                    {post.status === "closed" && (
                                        <button
                                            disabled={postActionLoading}
                                            onClick={() => handlePostStatus(post.id, "active")}
                                        >
                                            Reactivate
                                        </button>
                                    )}

                                    {post.status === "sold" && (
                                        <span>Sold</span>
                                    )}

                                    {post.status === "hidden" && (
                                        <span>Deleted</span>
                                    )}
                                </div>
                            </div>
                        </>
                    )}
                </article>
            ))}
        </div>
    )}
</section>

        </div>
    );
}
