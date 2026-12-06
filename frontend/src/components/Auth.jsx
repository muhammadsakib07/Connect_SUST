import { useState } from "react";
import { api } from "../lib/api";
import "./Auth.css";

function Auth({ onClose, onLogin, initialMode = "login" }) {
    const [mode, setMode] = useState(initialMode);
    const [loading, setLoading] = useState(false);
    const [resending, setResending] = useState(false);
    const [error, setError] = useState("");
    const [notice, setNotice] = useState("");
    const [pendingEmail, setPendingEmail] = useState("");
    const [code, setCode] = useState("");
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

    function changeMode(nextMode) {
        setMode(nextMode);
        setError("");
        setNotice("");
    }

    async function handleSubmit(e) {
        e.preventDefault();
        setError("");
        setNotice("");
        setLoading(true);

        try {
            if (mode === "register") {
                const email = form.email.trim().toLowerCase();
                await api.register({
                    full_name: form.full_name.trim(),
                    username: form.username.trim().toLowerCase(),
                    email,
                    password: form.password,
                });
                setPendingEmail(email);
                setCode("");
                setMode("verify");
                setNotice(`A verification code was sent to ${email}.`);
                return;
            }

            if (mode === "migrate") {
                const email = form.email.trim().toLowerCase();
                await api.migrateEmail({
                    username: form.username.trim().toLowerCase(),
                    password: form.password,
                    email,
                });
                setPendingEmail(email);
                setCode("");
                setMode("verify");
                setNotice(`A verification code was sent to ${email}.`);
                return;
            }

            if (mode === "verify") {
                await api.verifyEmail({ email: pendingEmail, code });
                setForm((current) => ({ ...current, identifier: pendingEmail, password: "" }));
                setMode("login");
                setCode("");
                setNotice("Email verified. Log in with your account to continue.");
                return;
            }

            const identifier = form.identifier.trim().toLowerCase();
            await api.login({
                identifier,
                password: form.password,
            });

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

    async function handleResend() {
        setError("");
        setNotice("");
        setResending(true);
        try {
            await api.resendOTP({ email: pendingEmail });
            setNotice(`A new verification code was sent to ${pendingEmail}.`);
        } catch (err) {
            setError(err.message || "Could not resend verification code.");
        } finally {
            setResending(false);
        }
    }

    const isRegister = mode === "register";
    const isMigration = mode === "migrate";
    const isVerification = mode === "verify";

    return (
        <div className="auth-screen">
            <header className="auth-screen-header">
                <a className="auth-screen-brand" href="/" aria-label="Connect SUST home">
                    <img className="auth-screen-brand-logo" src="/images/logo.png" alt="" />
                    <span>Connect SUST</span>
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

                <section className="auth-card" aria-label="Connect SUST account">
                    <div className="auth-card-heading">
                        <h2>
                            {isVerification
                                ? "Verify your SUST email"
                                : isMigration
                                    ? "Update your existing account"
                                    : isRegister
                                        ? "Create your account"
                                        : "Log in to Connect SUST"}
                        </h2>
                        <p>
                            {isVerification
                                ? `Enter the 6-digit code sent to ${pendingEmail}.`
                                : isMigration
                                    ? "Confirm your existing account, then verify a SUST student mailbox."
                                    : isRegister
                                        ? "Join students sharing and helping on campus."
                                        : "Your campus community is waiting."}
                        </p>
                    </div>

                    {!isVerification && !isMigration && (
                        <div className="auth-tabs">
                            <button
                                type="button"
                                className={mode === "login" ? "selected" : ""}
                                onClick={() => changeMode("login")}
                            >
                                Log in
                            </button>
                            <button
                                type="button"
                                className={isRegister ? "selected" : ""}
                                onClick={() => changeMode("register")}
                            >
                                Register
                            </button>
                        </div>
                    )}

                    <form onSubmit={handleSubmit} className="auth-form">
                        {isRegister && (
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
                            </>
                        )}

                        {(isRegister || isMigration) && (
                            <>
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
                            </>
                        )}

                        {(isRegister || isMigration) && (
                            <>
                                <label htmlFor="auth-email">SUST student email</label>
                                <input
                                    id="auth-email"
                                    type="email"
                                    name="email"
                                    value={form.email}
                                    onChange={(event) => setForm({
                                        ...form,
                                        email: event.target.value.toLowerCase(),
                                    })}
                                    onBlur={(event) => setForm({
                                        ...form,
                                        email: event.target.value.trim().toLowerCase(),
                                    })}
                                    placeholder="you@student.sust.edu"
                                    pattern=".+@student\.sust\.edu"
                                    title="Use your @student.sust.edu email address."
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
                                    placeholder="Username or email address"
                                    autoComplete="username"
                                    required
                                />
                            </>
                        )}

                        {(mode === "login" || isRegister || isMigration) && (
                            <>
                                <label htmlFor="auth-password">
                                    {isMigration ? "Existing account password" : "Password"}
                                </label>
                                <input
                                    id="auth-password"
                                    type="password"
                                    name="password"
                                    value={form.password}
                                    onChange={handleChange}
                                    placeholder={isMigration ? "Enter your current password" : "Enter your password"}
                                    minLength={isMigration ? undefined : 8}
                                    maxLength={72}
                                    autoComplete={mode === "login" || isMigration ? "current-password" : "new-password"}
                                    required
                                />
                            </>
                        )}

                        {isVerification && (
                            <>
                                <label htmlFor="auth-code">6-digit verification code</label>
                                <input
                                    id="auth-code"
                                    name="code"
                                    value={code}
                                    onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
                                    placeholder="000000"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    pattern="[0-9]{6}"
                                    minLength={6}
                                    maxLength={6}
                                    required
                                />
                            </>
                        )}

                        {error && <div className="form-error" role="alert">{error}</div>}
                        {notice && <div className="form-success" role="status">{notice}</div>}

                        <button
                            type="submit"
                            className="submit-button auth-submit"
                            disabled={loading || resending}
                        >
                            {loading
                                ? "Please wait..."
                                : isVerification
                                    ? "Verify email"
                                    : isMigration
                                        ? "Send verification code"
                                        : isRegister
                                            ? "Create account"
                                            : "Log in"}
                        </button>

                        {isVerification && (
                            <button
                                type="button"
                                className="auth-resend"
                                onClick={handleResend}
                                disabled={loading || resending}
                            >
                                {resending ? "Sending..." : "Resend verification code"}
                            </button>
                        )}
                    </form>

                    {!isVerification && (
                        <p className="auth-switch">
                            {isMigration
                                ? "Already verified your email?"
                                : mode === "login"
                                    ? "New to Connect SUST?"
                                    : "Already have an account?"}{" "}
                            <button
                                type="button"
                                onClick={() => changeMode(
                                    isMigration ? "login" : mode === "login" ? "register" : "login",
                                )}
                            >
                                {isMigration
                                    ? "Log in"
                                    : mode === "login"
                                        ? "Create an account"
                                        : "Log in"}
                            </button>
                        </p>
                    )}

                    {mode === "login" && (
                        <p className="auth-switch auth-migration-switch">
                            Existing account that needs email verification?{" "}
                            <button type="button" onClick={() => changeMode("migrate")}>
                                Update it here
                            </button>
                        </p>
                    )}
                </section>
            </main>
        </div>
    );
}

export default Auth;
