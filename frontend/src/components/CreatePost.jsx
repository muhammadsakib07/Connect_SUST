import { useEffect, useRef, useState } from "react";
import { api } from "../lib/api";
import {
    countPostContentCharacters,
    limitPostContent,
    MAX_POST_CONTENT_CODE_UNITS,
    MAX_POST_CONTENT_LENGTH,
} from "../lib/postContent";

const MAX_POST_IMAGES = 5;
const MAX_POST_IMAGE_SIZE = 5 * 1024 * 1024;
const acceptedImageTypes = new Set(["image/jpeg", "image/png", "image/webp"]);

const categoryPostTypes = {
    "Lost & Found": "lost_found",
    Marketplace: "marketplace",
    "To-Let": "to_let",
    "Give Away": "giveaway",
    Services: "service",
    General: "general",
};

function CreatePost({ onClose, onCreated, selectedCategory = "" }) {
    const [categories, setCategories] = useState([]);
    const [loadingCategories, setLoadingCategories] = useState(true);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState("");
    const [selectedImages, setSelectedImages] = useState([]);
    const selectedImagesRef = useRef([]);

    const [form, setForm] = useState({
        category_id: selectedCategory ? String(selectedCategory) : "",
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

    useEffect(() => () => {
        selectedImagesRef.current.forEach((image) => URL.revokeObjectURL(image.preview));
    }, []);

    function handleChange(e) {
        const { name, value } = e.target;
        const nextValue = name === "content" ? limitPostContent(value) : value;

        if (name === "category_id") {
            const selected = categories.find(
                (category) => String(category.id) === value
            );
            setForm((previous) => ({
                ...previous,
                category_id: value,
                post_type: categoryPostTypes[selected?.name] || "",
            }));
            return;
        }

        setForm((previous) => ({
            ...previous,
            [name]: nextValue,
        }));
    }

    function handleImageSelection(e) {
        const files = Array.from(e.target.files || []);
        e.target.value = "";
        const currentImages = selectedImagesRef.current;
        const accepted = [];
        const errors = [];
        const identities = new Set(
            currentImages.map(({ file }) =>
                `${file.name}:${file.size}:${file.lastModified}:${file.type}`
            )
        );

        for (const file of files) {
            if (!acceptedImageTypes.has(file.type)) {
                errors.push(`${file.name}: choose a JPEG, PNG, or WebP image.`);
                continue;
            }
            if (file.size === 0 || file.size > MAX_POST_IMAGE_SIZE) {
                errors.push(`${file.name}: each image must be 5 MB or smaller.`);
                continue;
            }

            const identity = `${file.name}:${file.size}:${file.lastModified}:${file.type}`;
            if (identities.has(identity)) {
                errors.push(`${file.name}: this image is already selected.`);
                continue;
            }
            if (currentImages.length + accepted.length >= MAX_POST_IMAGES) {
                errors.push(`You can select up to ${MAX_POST_IMAGES} images.`);
                break;
            }

            identities.add(identity);
            accepted.push({
                id: `${identity}:${accepted.length}`,
                file,
                preview: URL.createObjectURL(file),
            });
        }

        const nextImages = [...currentImages, ...accepted];
        selectedImagesRef.current = nextImages;
        setSelectedImages(nextImages);
        setError(errors.join(" "));
    }

    function handleRemoveImage(imageID) {
        const currentImages = selectedImagesRef.current;
        const removedImage = currentImages.find((image) => image.id === imageID);
        if (!removedImage) return;

        URL.revokeObjectURL(removedImage.preview);
        const nextImages = currentImages.filter((image) => image.id !== imageID);
        selectedImagesRef.current = nextImages;
        setSelectedImages(nextImages);
    }

    async function handleSubmit(e) {
        e.preventDefault();
        setError("");

        const categoryId = selectedCategory
            ? String(selectedCategory)
            : form.category_id;
        const category = categories.find(
            (item) => String(item.id) === categoryId
        );
        if (!category) {
            setError(
                selectedCategory
                    ? "Could not load the current category. Please try again."
                    : "Please select a valid category."
            );
            return;
        }
        const postType = categoryPostTypes[category.name];
        if (!postType) {
            setError("The selected category is not supported.");
            return;
        }

        const payload = {
            ...form,
            category_id: Number(categoryId),
            post_type: postType,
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

            await api.createPost(
                payload,
                selectedImages.map((image) => image.file)
            );

            onCreated();
            onClose();
        } catch (err) {
            setError(err.message || "Unable to create post.");
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <div className="modal-overlay" onMouseDown={() => {
            if (!submitting) onClose();
        }}>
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
                        disabled={submitting}
                        aria-label="Close create post dialog"
                    >
                        ×
                    </button>
                </div>

                <form onSubmit={handleSubmit} aria-busy={submitting || loadingCategories}>
                    {!selectedCategory && (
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
                    )}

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

                    <div className="create-post-field">
                        <label htmlFor="create-post-images">
                            Photos <span className="optional-mark">(optional)</span>
                        </label>
                        <input
                            id="create-post-images"
                            className="create-post-image-picker"
                            type="file"
                            accept="image/jpeg,image/png,image/webp"
                            multiple
                            onChange={handleImageSelection}
                            disabled={submitting || selectedImages.length >= MAX_POST_IMAGES}
                            aria-describedby="create-post-images-help"
                        />
                        <p id="create-post-images-help" className="form-help">
                            Select up to {MAX_POST_IMAGES} JPEG, PNG, or WebP images, up to 5 MB each.
                        </p>
                        {selectedImages.length > 0 && (
                            <div className="create-post-image-previews">
                                {selectedImages.map((image) => (
                                    <div className="create-post-image-preview" key={image.id}>
                                        <img src={image.preview} alt={`Preview of ${image.file.name}`} />
                                        <button
                                            type="button"
                                            onClick={() => handleRemoveImage(image.id)}
                                            disabled={submitting}
                                            aria-label={`Remove ${image.file.name}`}
                                        >
                                            Remove
                                        </button>
                                    </div>
                                ))}
                            </div>
                        )}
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
                                ? selectedImages.length > 0
                                    ? "Uploading images..."
                                    : "Publishing..."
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