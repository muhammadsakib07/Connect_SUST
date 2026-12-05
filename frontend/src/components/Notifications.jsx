
import { useEffect, useState } from "react";
import { api } from "../lib/api";

export default function Notifications() {
    const [notifications, setNotifications] = useState([]);
    const [open, setOpen] = useState(false);
    const [loading, setLoading] = useState(false);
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
        loadNotifications();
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
                className="notification-bell"
                onClick={() => {
                    setOpen(!open);
                    if (!open) loadNotifications();
                }}
                aria-label="Notifications"
            >
                🔔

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
                                    onClick={() => handleMarkRead(item.id)}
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
