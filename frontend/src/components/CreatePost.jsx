import { useEffect, useState } from "react";
import { api } from "../lib/api";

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

        setForm((previous) => ({
            ...previous,
            [name]: value,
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
                onMouseDown={(e) => e.stopPropagation()}
            >
                <div className="modal-header">
                    <div>
                        <h2>Create a post</h2>
                        <p>Share something with the SUST community.</p>
                    </div>

                    <button
                        type="button"
                        className="modal-close"
                        onClick={onClose}
                    >
                        ×
                    </button>
                </div>

                <form onSubmit={handleSubmit}>
                    <label>Category *</label>

                    <select
                        name="category_id"
                        value={form.category_id}
                        onChange={handleChange}
                        required
                        disabled={loadingCategories}
                    >
                        <option value="">
                            {loadingCategories ? "Loading..." : "Select category"}
                        </option>

                        {categories.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.name}
                            </option>
                        ))}
                    </select>

                    <label>Post title *</label>

                    <input
                        name="title"
                        value={form.title}
                        onChange={handleChange}
                        placeholder="What is your post about?"
                        minLength={3}
                        maxLength={200}
                        required
                    />

                    <label>Description *</label>

                    <textarea
                        name="content"
                        value={form.content}
                        onChange={handleChange}
                        placeholder="Write the details of your post..."
                        rows={5}
                        required
                    />

                    <div className="form-row">
                        <div>
                            <label>Price (optional)</label>
                            <input
                                type="number"
                                name="price"
                                value={form.price}
                                onChange={handleChange}
                                placeholder="৳ Amount"
                                min="0"
                                step="0.01"
                            />
                        </div>

                        <div>
                            <label>Location (optional)</label>
                            <input
                                name="location"
                                value={form.location}
                                onChange={handleChange}
                                placeholder="e.g. SUST Campus"
                            />
                        </div>
                    </div>

                    <label>Contact number (optional)</label>

                    <input
                        name="contact_phone"
                        value={form.contact_phone}
                        onChange={handleChange}
                        placeholder="01XXXXXXXXX"
                    />

                    {error && <div className="form-error">{error}</div>}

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
                        >
                            {submitting ? "Publishing..." : "Publish Post"}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}

export default CreatePost;