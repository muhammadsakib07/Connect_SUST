
import { useEffect, useState } from "react";
import { api } from "../lib/api";

export default function Notifications({
    open,
    onOpenChange,
    onNotificationClick,
}) {
    const [notifications, setNotifications] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");

    const unreadCount = notifications.filter(
        (notification) => !notification.is_read
    ).length;

    async function loadNotifications() {
        try {
            setLoading(true);
            setError("");

                      const data = await api.getMyNotifications();
            setNotifications(data.notifications || []);
        } catch (err) {
            setError(err.message || "Could not load notifications.");
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        let active = true;

        async function fetchInitialNotifications() {
            try {
                const data = await api.getMyNotifications();
                if (active) {
                    setNotifications(data.notifications || []);
                }
            } catch (err) {
                if (active) {
                    setError(err.message || "Could not load notifications.");
                }
            } finally {
                if (active) {
                    setLoading(false);
                }
            }
        }

        void fetchInitialNotifications();

        return () => {
            active = false;
        };
    }, []);

    async function handleMarkRead(id) {
        try {
            await api.markNotificationRead(id);

            setNotifications((previous) =>
                previous.map((item) =>
                    item.id === id
                        ? { ...item, is_read: true }
                        : item
                )
            );
        } catch (err) {
            setError(err.message || "Could not update notification.");
        }
    }

    async function handleNotificationClick(notification) {
        if (notification.post_id) {
            onNotificationClick?.(notification.post_id);
        }
        await handleMarkRead(notification.id);
    }

    async function handleMarkAllRead() {
        try {
            await api.markAllNotificationsRead();

            setNotifications((previous) =>
                previous.map((item) => ({
                    ...item,
                    is_read: true,
                }))
            );
        } catch (err) {
            setError(err.message || "Could not update notifications.");
        }
    }

    return (
        <div className="notification-container">
            <button
                type="button"
                className="notification-bell"
                onClick={() => {
                    onOpenChange(!open);
                    if (!open) loadNotifications();
                }}
                aria-label="Notifications"
                aria-expanded={open}
            >
                <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    aria-hidden="true"
                >
                    <path d="M18 9a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" />
                    <path d="M10 21h4" />
                </svg>

                {unreadCount > 0 && (
                    <span className="notification-badge">
                        {unreadCount > 99 ? "99+" : unreadCount}
                    </span>
                )}
            </button>

            {open && (
                <div className="notification-dropdown">
                    <div className="notification-header">
    <h3>Notifications</h3>

    {notifications.some((item) => !item.is_read) && (
        <button onClick={handleMarkAllRead}>
            Mark all as read
        </button>
    )}
</div>
                    {error && (
                        <p className="notification-error">{error}</p>
                    )}

                    {loading ? (
                        <p className="notification-empty">Loading...</p>
                    ) : notifications.length === 0 ? (
                        <p className="notification-empty">
                            No notifications yet.
                        </p>
                    ) : (
                        <div className="notification-list">
                            {notifications.map((item) => (
                                <button
                                    key={item.id}
                                    className={`notification-item ${
                                        item.is_read ? "read" : "unread"
                                    }`}
                                    onClick={() => handleNotificationClick(item)}
                                >
                                    <div>
                                        <strong>
                                            {item.actor.full_name}
                                        </strong>

                                        <p>{item.message}</p>

                                        <small>
                                            {new Date(
                                                item.created_at
                                            ).toLocaleString()}
                                        </small>
                                    </div>

                                    {!item.is_read && (
                                        <span className="unread-dot" />
                                    )}
                                </button>
                            ))}
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}
