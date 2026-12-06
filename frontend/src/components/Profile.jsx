
import { useEffect, useRef, useState } from "react";
import { api } from "../lib/api";
import {
    countPostContentCharacters,
    limitPostContent,
    MAX_POST_CONTENT_CODE_UNITS,
    MAX_POST_CONTENT_LENGTH,
} from "../lib/postContent";

const MAX_PROFILE_PHOTO_SIZE = 5 * 1024 * 1024;
const PROFILE_PHOTO_TYPES = ["image/jpeg", "image/png", "image/webp"];

export default function Profile({ onLogout, onProfileUpdated }) {
    const [profile, setProfile] = useState(null);
    const [posts, setPosts] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [editing, setEditing] = useState(false);
    const [saving, setSaving] = useState(false);
    const [avatarSaving, setAvatarSaving] = useState(false);
    const [avatarError, setAvatarError] = useState("");
    const [selectedAvatar, setSelectedAvatar] = useState(null);
    const selectedAvatarRef = useRef(null);
    const [editingPostId, setEditingPostId] = useState(null);
    const [postForm, setPostForm] = useState({
        title: "",
        content: "",
    });
    const [postActionLoading, setPostActionLoading] = useState(false);

    const [form, setForm] = useState({
        full_name: "",
        bio: "",
    });

    useEffect(() => () => {
        if (selectedAvatarRef.current) {
            URL.revokeObjectURL(selectedAvatarRef.current.previewUrl);
        }
    }, []);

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

            const updatedProfile = await api.updateMyProfile(form);
            setProfile(updatedProfile);
            setForm({
                full_name: updatedProfile.full_name || "",
                bio: updatedProfile.bio || "",
            });
            onProfileUpdated?.(updatedProfile);
            setEditing(false);
        } catch (err) {
            setError(err.message || "Could not update profile.");
        } finally {
            setSaving(false);
        }
    }

    function clearSelectedAvatar() {
        if (selectedAvatarRef.current) {
            URL.revokeObjectURL(selectedAvatarRef.current.previewUrl);
            selectedAvatarRef.current = null;
        }
        setSelectedAvatar(null);
    }

    function handleAvatarSelection(event) {
        const file = event.target.files?.[0];
        event.target.value = "";
        if (!file) return;

        if (!PROFILE_PHOTO_TYPES.includes(file.type)) {
            setAvatarError("Choose a JPEG, PNG, or WebP image.");
            return;
        }
        if (file.size <= 0 || file.size > MAX_PROFILE_PHOTO_SIZE) {
            setAvatarError("Profile photos must be no larger than 5 MiB.");
            return;
        }

        clearSelectedAvatar();
        const nextAvatar = { file, previewUrl: URL.createObjectURL(file) };
        selectedAvatarRef.current = nextAvatar;
        setSelectedAvatar(nextAvatar);
        setAvatarError("");
    }

    async function handleAvatarUpload() {
        if (!selectedAvatar) return;

        try {
            setAvatarSaving(true);
            setAvatarError("");
            const updatedProfile = await api.uploadMyProfileAvatar(selectedAvatar.file);
            setProfile(updatedProfile);
            setForm({
                full_name: updatedProfile.full_name || "",
                bio: updatedProfile.bio || "",
            });
            onProfileUpdated?.(updatedProfile);
            clearSelectedAvatar();
        } catch (err) {
            setAvatarError(err.message || "Could not upload profile photo.");
        } finally {
            setAvatarSaving(false);
        }
    }

    async function handleAvatarRemoval() {
        if (!profile?.avatar_url || !window.confirm("Remove your profile photo?")) {
            return;
        }

        try {
            setAvatarSaving(true);
            setAvatarError("");
            const updatedProfile = await api.removeMyProfileAvatar();
            setProfile(updatedProfile);
            setForm({
                full_name: updatedProfile.full_name || "",
                bio: updatedProfile.bio || "",
            });
            onProfileUpdated?.(updatedProfile);
        } catch (err) {
            setAvatarError(err.message || "Could not remove profile photo.");
        } finally {
            setAvatarSaving(false);
        }
    }

    function cancelProfileEditing() {
        setEditing(false);
        setError("");
        setAvatarError("");
        clearSelectedAvatar();
        setForm({
            full_name: profile?.full_name || "",
            bio: profile?.bio || "",
        });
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
                    {selectedAvatar ? (
                        <img src={selectedAvatar.previewUrl} alt="Selected profile preview" />
                    ) : profile?.avatar_url ? (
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
                            onClick={() => {
                                setForm({
                                    full_name: profile?.full_name || "",
                                    bio: profile?.bio || "",
                                });
                                setEditing(true);
                            }}
                        >
                            Edit Profile
                        </button>
                    </>
                ) : (
                    <div className="profile-edit-area">
                        <form className="profile-edit-form" onSubmit={handleUpdate}>
                            <label htmlFor="profile-full-name">Full Name</label>
                            <input
                                id="profile-full-name"
                                value={form.full_name}
                                onChange={(e) =>
                                    setForm({ ...form, full_name: e.target.value })
                                }
                                minLength={2}
                                maxLength={100}
                                required
                                disabled={saving || avatarSaving}
                            />

                            <label htmlFor="profile-bio">Bio</label>
                            <textarea
                                id="profile-bio"
                                value={form.bio}
                                onChange={(e) =>
                                    setForm({ ...form, bio: e.target.value })
                                }
                                maxLength={500}
                                disabled={saving || avatarSaving}
                            />

                            <button type="submit" disabled={saving || avatarSaving}>
                                {saving ? "Saving..." : "Save Changes"}
                            </button>
                            <button
                                type="button"
                                onClick={cancelProfileEditing}
                                disabled={saving || avatarSaving}
                            >
                                Cancel
                            </button>
                        </form>

                        <div className="profile-photo-editor">
                            <h3>Profile Photo</h3>
                            <label htmlFor="profile-photo-input">Choose an image</label>
                            <input
                                id="profile-photo-input"
                                type="file"
                                accept="image/jpeg,image/png,image/webp"
                                onChange={handleAvatarSelection}
                                disabled={saving || avatarSaving}
                            />
                            <p>JPEG, PNG, or WebP; maximum 5 MiB.</p>
                            {avatarError && (
                                <p className="profile-error" role="alert">{avatarError}</p>
                            )}
                            <div className="profile-photo-actions">
                                {selectedAvatar && (
                                    <>
                                        <button
                                            type="button"
                                            onClick={handleAvatarUpload}
                                            disabled={saving || avatarSaving}
                                        >
                                            {avatarSaving ? "Uploading..." : "Save Photo"}
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                clearSelectedAvatar();
                                                setAvatarError("");
                                            }}
                                            disabled={saving || avatarSaving}
                                        >
                                            Cancel Photo
                                        </button>
                                    </>
                                )}
                                {profile?.avatar_url && !selectedAvatar && (
                                    <button
                                        type="button"
                                        className="profile-photo-remove"
                                        onClick={handleAvatarRemoval}
                                        disabled={saving || avatarSaving}
                                    >
                                        {avatarSaving ? "Removing..." : "Remove Photo"}
                                    </button>
                                )}
                            </div>
                        </div>
                    </div>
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
