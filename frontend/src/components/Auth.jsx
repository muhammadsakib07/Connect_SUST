import { useState } from "react";
import { api } from "../lib/api";

function Auth({ onClose, onLogin }) {
    const [mode, setMode] = useState("login");
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState("");

    const [form, setForm] = useState({
        full_name: "",
        username: "",
        email: "",
        identifier: "",
        password: "",
    });

    function handleChange(e) {
        setForm({ ...form, [e.target.name]: e.target.value });
    }

    async function handleSubmit(e) {
        e.preventDefault();
        setError("");
        setLoading(true);

        try {
            if (mode === "register") {
                await api.register({
                    full_name: form.full_name.trim(),
                    username: form.username.trim().toLowerCase(),
                    email: form.email.trim(),
                    password: form.password,
                });

                // Automatically log in after successful registration.
                await api.login({
                    identifier: form.username.trim().toLowerCase(),
                    password: form.password,
                });
            } else {
                await api.login({
                    identifier: form.identifier.trim(),
                    password: form.password,
                });
            }

            const profile = await api.getMyProfile();
            onLogin(profile);
            onClose();
        } catch (err) {
            api.logout();
            setError(err.message || "Authentication failed.");
        } finally {
            setLoading(false);
        }
    }

    return (
        <div className="modal-overlay" onMouseDown={onClose}>
            <div
                className="auth-modal"
                onMouseDown={(e) => e.stopPropagation()}
            >
                <button
                    className="modal-close auth-close"
                    onClick={onClose}
                    type="button"
                >
                    ×
                </button>

                <div className="auth-brand">
                    <div className="brand-icon">C</div>
                    <span>
                        Connect<span className="brand-highlight">SUST</span>
                    </span>
                </div>

                <h2>{mode === "login" ? "Welcome back!" : "Join ConnectSUST"}</h2>

                <p className="auth-description">
                    {mode === "login"
                        ? "Log in to connect with your campus community."
                        : "Create your account and become part of the community."}
                </p>

                <div className="auth-tabs">
                    <button
                        type="button"
                        className={mode === "login" ? "selected" : ""}
                        onClick={() => {
                            setMode("login");
                            setError("");
                        }}
                    >
                        Login
                    </button>

                    <button
                        type="button"
                        className={mode === "register" ? "selected" : ""}
                        onClick={() => {
                            setMode("register");
                            setError("");
                        }}
                    >
                        Register
                    </button>
                </div>

                <form onSubmit={handleSubmit} className="auth-form">
                    {mode === "register" && (
                        <>
                            <label>Full name</label>
                            <input
                                name="full_name"
                                value={form.full_name}
                                onChange={handleChange}
                                placeholder="Your full name"
                                minLength={2}
                                maxLength={100}
                                required
                            />

                            <label>Username</label>
                            <input
                                name="username"
                                value={form.username}
                                onChange={handleChange}
                                placeholder="e.g. student_01"
                                minLength={3}
                                maxLength={30}
                                pattern="[a-zA-Z0-9_]+"
                                title="Use letters, numbers and underscores only."
                                required
                            />

                            <label>Email</label>
                            <input
                                type="email"
                                name="email"
                                value={form.email}
                                onChange={handleChange}
                                placeholder="you@example.com"
                                required
                            />
                        </>
                    )}

                    {mode === "login" && (
                        <>
                            <label>Username or email</label>
                            <input
                                name="identifier"
                                value={form.identifier}
                                onChange={handleChange}
                                placeholder="Enter username or email"
                                required
                            />
                        </>
                    )}

                    <label>Password</label>
                    <input
                        type="password"
                        name="password"
                        value={form.password}
                        onChange={handleChange}
                        placeholder="Enter your password"
                        minLength={8}
                        maxLength={72}
                        required
                    />

                    {error && <div className="form-error">{error}</div>}

                    <button
                        type="submit"
                        className="submit-button auth-submit"
                        disabled={loading}
                    >
                        {loading
                            ? "Please wait..."
                            : mode === "login"
                                ? "Log In"
                                : "Create Account"}
                    </button>
                </form>

                <p className="auth-switch">
                    {mode === "login"
                        ? "New to ConnectSUST?"
                        : "Already have an account?"}{" "}
                    <button
                        type="button"
                        onClick={() => {
                            setMode(mode === "login" ? "register" : "login");
                            setError("");
                        }}
                    >
                        {mode === "login" ? "Register" : "Log in"}
                    </button>
                </p>
            </div>
        </div>
    );
}

export default Auth;