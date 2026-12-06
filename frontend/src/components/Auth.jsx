import { useState } from "react";
import { api } from "../lib/api";
import "./Auth.css";

function Auth({ onClose, onLogin, initialMode = "login" }) {
    const [mode, setMode] = useState(initialMode);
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
        <div className="auth-screen">
            <header className="auth-screen-header">
                <a className="auth-screen-brand" href="/" aria-label="ConnectSUST home">
                    <span className="auth-screen-brand-mark">C</span>
                    <span>Connect<span>SUST</span></span>
                </a>
                <button className="auth-back" onClick={onClose} type="button">
                    Back to community
                </button>
            </header>

            <main className="auth-screen-main">
                <section className="auth-screen-intro">
                    <span className="auth-screen-eyebrow">YOUR SUST COMMUNITY</span>
                    <h1>
                        Campus life is better
                        <span> together.</span>
                    </h1>
                    <p>
                        Sign in to catch up with campus, share what you need,
                        and stay connected with the SUST community.
                    </p>
                </section>

                <section className="auth-card" aria-label="ConnectSUST account">
                    <div className="auth-card-heading">
                        <h2>{mode === "login" ? "Log in to ConnectSUST" : "Create your account"}</h2>
                        <p>
                            {mode === "login"
                                ? "Your campus community is waiting."
                                : "Join students sharing and helping on campus."}
                        </p>
                    </div>

                    <div className="auth-tabs">
                        <button
                            type="button"
                            className={mode === "login" ? "selected" : ""}
                            onClick={() => {
                                setMode("login");
                                setError("");
                            }}
                        >
                            Log in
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
                                <label htmlFor="auth-full-name">Full name</label>
                                <input
                                    id="auth-full-name"
                                    name="full_name"
                                    value={form.full_name}
                                    onChange={handleChange}
                                    placeholder="Your full name"
                                    minLength={2}
                                    maxLength={100}
                                    autoComplete="name"
                                    required
                                />

                                <label htmlFor="auth-username">Username</label>
                                <input
                                    id="auth-username"
                                    name="username"
                                    value={form.username}
                                    onChange={handleChange}
                                    placeholder="e.g. student_01"
                                    minLength={3}
                                    maxLength={30}
                                    pattern="[a-zA-Z0-9_]+"
                                    title="Use letters, numbers and underscores only."
                                    autoComplete="username"
                                    required
                                />

                                <label htmlFor="auth-email">Email</label>
                                <input
                                    id="auth-email"
                                    type="email"
                                    name="email"
                                    value={form.email}
                                    onChange={handleChange}
                                    placeholder="you@example.com"
                                    autoComplete="email"
                                    required
                                />
                            </>
                        )}

                        {mode === "login" && (
                            <>
                                <label htmlFor="auth-identifier">Username or email</label>
                                <input
                                    id="auth-identifier"
                                    name="identifier"
                                    value={form.identifier}
                                    onChange={handleChange}
                                    placeholder="Enter username or email"
                                    autoComplete="username"
                                    required
                                />
                            </>
                        )}

                        <label htmlFor="auth-password">Password</label>
                        <input
                            id="auth-password"
                            type="password"
                            name="password"
                            value={form.password}
                            onChange={handleChange}
                            placeholder="Enter your password"
                            minLength={8}
                            maxLength={72}
                            autoComplete={mode === "login" ? "current-password" : "new-password"}
                            required
                        />

                        {error && <div className="form-error" role="alert">{error}</div>}

                        <button
                            type="submit"
                            className="submit-button auth-submit"
                            disabled={loading}
                        >
                            {loading
                                ? "Please wait..."
                                : mode === "login"
                                    ? "Log in"
                                    : "Create account"}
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
                            {mode === "login" ? "Create an account" : "Log in"}
                        </button>
                    </p>
                </section>
            </main>

            <footer className="auth-screen-footer">
                ConnectSUST · Built for the SUST community
            </footer>
        </div>
    );
}

export default Auth;