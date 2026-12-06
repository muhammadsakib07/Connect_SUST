import { useEffect, useState } from "react";
import { api } from "../lib/api";
import {
    countPostContentCharacters,
    limitPostContent,
    MAX_POST_CONTENT_CODE_UNITS,
    MAX_POST_CONTENT_LENGTH,
} from "../lib/postContent";

function CreatePost({ onClose, onCreated }) {
    const [categories, setCategories] = useState([]);
    const [loadingCategories, setLoadingCategories] = useState(true);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState("");

    const [form, setForm] = useState({
        category_id: "",
        post_type: "general",
        title: "",
        content: "",
        price: "",
        location: "",
        contact_phone: "",
    });

    useEffect(() => {
        api.getCategories()
            .then((data) => {
                setCategories(data.categories || []);
            })
            .catch((err) => setError(err.message))
            .finally(() => setLoadingCategories(false));
    }, []);

    function handleChange(e) {
        const { name, value } = e.target;
        const nextValue = name === "content" ? limitPostContent(value) : value;

        setForm((previous) => ({
            ...previous,
            [name]: nextValue,
        }));

        if (name === "category_id") {
            const selected = categories.find(
                (category) => String(category.id) === value
            );

            const typeMap = {
                "Lost & Found": "lost_found",
                Marketplace: "marketplace",
                "To-Let": "to_let",
                "Give Away": "giveaway",
                Services: "service",
                General: "general",
            };

            setForm((previous) => ({
                ...previous,
                category_id: value,
                post_type: typeMap[selected?.name] || "general",
            }));
        }
    }

    async function handleSubmit(e) {
        e.preventDefault();
        setError("");

        if (!form.category_id) {
            setError("Please select a category.");
            return;
        }

        const payload = {
            ...form,
            category_id: Number(form.category_id),
            price: form.price.trim() === "" ? null : Number(form.price),
            location: form.location.trim(),
            contact_phone: form.contact_phone.trim(),
        };

        if (payload.price !== null && (
            !Number.isFinite(payload.price) || payload.price < 0
        )) {
            setError("Please enter a valid price.");
            return;
        }

        try {
            setSubmitting(true);

            await api.createPost(payload);

            onCreated();
            onClose();
        } catch (err) {
            setError(err.message || "Unable to create post.");
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <div className="modal-overlay" onMouseDown={onClose}>
            <div
                className="create-post-modal"
                role="dialog"
                aria-modal="true"
                aria-labelledby="create-post-heading"
                onMouseDown={(e) => e.stopPropagation()}
            >
                <div className="modal-header">
                    <div>
                        <p className="modal-eyebrow">SUST COMMUNITY</p>
                        <h2 id="create-post-heading">Create a post</h2>
                        <p>Share something with the SUST community.</p>
                    </div>

                    <button
                        type="button"
                        className="modal-close"
                        onClick={onClose}
                        aria-label="Close create post dialog"
                    >
                        ×
                    </button>
                </div>

                <form onSubmit={handleSubmit} aria-busy={submitting || loadingCategories}>
                    <div className="create-post-field">
                        <label htmlFor="create-post-category">Category <span className="required-mark">*</span></label>
                        <select
                            id="create-post-category"
                            name="category_id"
                            value={form.category_id}
                            onChange={handleChange}
                            required
                            disabled={loadingCategories}
                            aria-describedby="create-post-category-help"
                        >
                            <option value="">
                                {loadingCategories ? "Loading categories..." : "Choose a category"}
                            </option>

                            {categories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.name}
                                </option>
                            ))}
                        </select>
                        <p id="create-post-category-help" className="form-help">
                            Category sets the post type: <strong className="post-type-preview">
                                {form.post_type.replace("_", " ")}
                            </strong>
                        </p>
                    </div>

                    <div className="create-post-field">
                        <label htmlFor="create-post-title">Post title <span className="required-mark">*</span></label>
                        <input
                            id="create-post-title"
                            name="title"
                            value={form.title}
                            onChange={handleChange}
                            placeholder="What is your post about?"
                            minLength={3}
                            maxLength={200}
                            required
                            aria-describedby="create-post-title-help"
                        />
                        <p id="create-post-title-help" className="form-help">
                            A clear title helps other students understand your post.
                        </p>
                    </div>

                    <div className="create-post-field">
                        <label htmlFor="create-post-content">Description <span className="required-mark">*</span></label>
                        <textarea
                            id="create-post-content"
                            name="content"
                            value={form.content}
                            onChange={handleChange}
                            maxLength={MAX_POST_CONTENT_CODE_UNITS}
                            placeholder="Write the details of your post..."
                            rows={5}
                            required
                            aria-describedby="create-post-content-limit"
                        />
                        <p id="create-post-content-limit" className="form-help">
                            {countPostContentCharacters(form.content)} / {MAX_POST_CONTENT_LENGTH.toLocaleString()} characters
                        </p>
                    </div>

                    <div className="form-row">
                        <div className="create-post-field">
                            <label htmlFor="create-post-price">Price <span className="optional-mark">(optional)</span></label>
                            <input
                                id="create-post-price"
                                type="number"
                                name="price"
                                value={form.price}
                                onChange={handleChange}
                                placeholder="৳ Amount"
                                min="0"
                                step="0.01"
                            />
                        </div>

                        <div className="create-post-field">
                            <label htmlFor="create-post-location">Location <span className="optional-mark">(optional)</span></label>
                            <input
                                id="create-post-location"
                                name="location"
                                value={form.location}
                                onChange={handleChange}
                                placeholder="e.g. SUST Campus"
                            />
                        </div>
                    </div>

                    <div className="create-post-field">
                        <label htmlFor="create-post-phone">Contact number <span className="optional-mark">(optional)</span></label>
                        <input
                            id="create-post-phone"
                            name="contact_phone"
                            value={form.contact_phone}
                            onChange={handleChange}
                            placeholder="01XXXXXXXXX"
                        />
                    </div>

                    {error && (
                        <div className="form-error" role="alert" aria-live="polite">
                            {error}
                        </div>
                    )}

                    <div className="modal-actions">
                        <button
                            type="button"
                            className="cancel-button"
                            onClick={onClose}
                            disabled={submitting}
                        >
                            Cancel
                        </button>

                        <button
                            type="submit"
                            className="submit-button"
                            disabled={submitting || loadingCategories}
                            aria-busy={submitting || loadingCategories}
                        >
                            {(submitting || loadingCategories) && (
                                <span className="button-spinner" aria-hidden="true" />
                            )}
                            {submitting
                                ? "Publishing..."
                                : loadingCategories
                                    ? "Loading categories..."
                                    : "Publish post"}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}

export default CreatePost;