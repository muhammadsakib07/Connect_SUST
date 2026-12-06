CREATE TABLE email_verifications (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    otp_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts SMALLINT NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5),
    last_sent_at TIMESTAMPTZ NOT NULL
);

-- Existing verification flags predate OTP verification and cannot be trusted.
-- Accounts must complete the documented SUST mailbox migration flow.
UPDATE users
SET is_verified = FALSE,
    updated_at = NOW()
WHERE is_verified = TRUE;
