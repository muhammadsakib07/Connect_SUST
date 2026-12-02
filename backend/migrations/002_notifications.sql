CREATE TABLE notifications (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    recipient_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    actor_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    post_id BIGINT
        REFERENCES posts(id) ON DELETE CASCADE,

    comment_id BIGINT
        REFERENCES comments(id) ON DELETE CASCADE,

    type VARCHAR(30) NOT NULL
        CHECK (type IN ('like', 'comment')),

    message TEXT NOT NULL,

    is_read BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_recipient
ON notifications(recipient_id, created_at DESC);

CREATE INDEX idx_notifications_unread
ON notifications(recipient_id, is_read);
-- Notify post owner when someone likes their post
CREATE OR REPLACE FUNCTION notify_post_like()
RETURNS TRIGGER AS $$
DECLARE
    post_owner_id BIGINT;
BEGIN
    SELECT user_id INTO post_owner_id
    FROM posts
    WHERE id = NEW.post_id;

    IF post_owner_id IS NOT NULL
       AND post_owner_id <> NEW.user_id THEN

        INSERT INTO notifications (
            recipient_id,
            actor_id,
            post_id,
            type,
            message
        )
        VALUES (
            post_owner_id,
            NEW.user_id,
            NEW.post_id,
            'like',
            'liked your post'
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER trigger_notify_post_like
AFTER INSERT ON likes
FOR EACH ROW
EXECUTE FUNCTION notify_post_like();


-- Notify post owner when someone comments
CREATE OR REPLACE FUNCTION notify_post_comment()
RETURNS TRIGGER AS $$
DECLARE
    post_owner_id BIGINT;
BEGIN
    SELECT user_id INTO post_owner_id
    FROM posts
    WHERE id = NEW.post_id;

    IF post_owner_id IS NOT NULL
       AND post_owner_id <> NEW.user_id THEN

        INSERT INTO notifications (
            recipient_id,
            actor_id,
            post_id,
            comment_id,
            type,
            message
        )
        VALUES (
            post_owner_id,
            NEW.user_id,
            NEW.post_id,
            NEW.id,
            'comment',
            'commented on your post'
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER trigger_notify_post_comment
AFTER INSERT ON comments
FOR EACH ROW
EXECUTE FUNCTION notify_post_comment();