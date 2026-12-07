package routes

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"project250/backend/internal/email"
	"project250/backend/internal/handlers"
	"project250/backend/internal/images"
	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(db *pgxpool.Pool, jwtSecret, adminEmail string, imageStorage images.Storage) http.Handler {
	handler, _ := NewWithShutdown(db, jwtSecret, adminEmail, imageStorage)
	return handler
}

func NewWithShutdown(db *pgxpool.Pool, jwtSecret, adminEmail string, imageStorage images.Storage) (http.Handler, func()) {
	mux := http.NewServeMux()
	chatHub := handlers.NewChatHub()

	// Authentication endpoints share a limit of 10 attempts per minute per IP.
	authLimit := middleware.NewRateLimiter(10, time.Minute).Limit
	chatTicketLimit := middleware.NewRateLimiter(10, time.Minute).Limit
	requireAuth := middleware.RequireAuth(jwtSecret, db, adminEmail)
	mailer := email.NewSMTPMailerFromEnv()
	postOptions := handlers.CreatePostOptions{
		ImageStorage: imageStorage,
		BeginTransaction: func(ctx context.Context) (handlers.PostTransaction, error) {
			return db.Begin(ctx)
		},
	}

	// Public routes
	mux.HandleFunc("GET /api/v1/health", handlers.Health(db))
	mux.Handle("POST /api/v1/auth/register", authLimit(handlers.Register(db, mailer)))
	mux.Handle("POST /api/v1/auth/login", authLimit(handlers.Login(db, jwtSecret, adminEmail)))
	mux.Handle("POST /api/v1/auth/verify-email", authLimit(handlers.VerifyEmail(db)))
	mux.Handle("POST /api/v1/auth/resend-otp", authLimit(handlers.ResendOTP(db, mailer)))
	mux.Handle("POST /api/v1/auth/migrate-email", authLimit(handlers.MigrateEmail(db, mailer)))

	// Protected routes
	mux.Handle("POST /api/v1/chat/conversations", requireAuth(http.HandlerFunc(handlers.CreateChatConversation(db))))
	mux.Handle("GET /api/v1/chat/conversations", requireAuth(http.HandlerFunc(handlers.ListChatConversations(db))))
	mux.Handle("GET /api/v1/chat/conversations/{id}/messages", requireAuth(http.HandlerFunc(handlers.GetChatHistory(db))))
	mux.Handle("POST /api/v1/chat/conversations/{id}/messages", requireAuth(http.HandlerFunc(handlers.SendChatMessage(db, chatHub))))
	mux.Handle("PATCH /api/v1/chat/conversations/{id}/read", requireAuth(http.HandlerFunc(handlers.MarkChatRead(db))))
	mux.Handle("POST /api/v1/chat/ws-ticket", requireAuth(chatTicketLimit(handlers.IssueChatWebSocketTicket(db))))
	mux.Handle("GET /api/v1/chat/ws", handlers.ChatWebSocket(db, chatHub, allowedOrigins()))

	mux.Handle(
		"GET /api/v1/me",
		requireAuth(
			http.HandlerFunc(handlers.Me),
		),
	)
	mux.Handle(
		"GET /api/v1/admin/check",
		requireAuth(
			middleware.RequireRole("admin")(
				http.HandlerFunc(handlers.AdminCheck),
			),
		),
	)
	mux.Handle(
		"GET /api/v1/me/profile",
		requireAuth(
			http.HandlerFunc(handlers.GetProfile(db)),
		),
	)

	mux.Handle(
		"PUT /api/v1/me/profile",
		requireAuth(
			http.HandlerFunc(handlers.UpdateProfile(db)),
		),
	)
	mux.Handle(
		"POST /api/v1/me/profile/avatar",
		requireAuth(handlers.UploadProfileAvatar(db, imageStorage)),
	)
	mux.Handle(
		"DELETE /api/v1/me/profile/avatar",
		requireAuth(handlers.DeleteProfileAvatar(db, imageStorage)),
	)
	mux.HandleFunc(
		"GET /api/v1/users/{username}",
		handlers.GetPublicProfile(db),
	)
	mux.Handle(
		"POST /api/v1/posts",
		requireAuth(
			http.HandlerFunc(handlers.CreatePost(db, postOptions)),
		),
	)
	mux.HandleFunc(
		"GET /api/v1/posts",
		handlers.GetFeed(db),
	)
	mux.HandleFunc(
		"GET /api/v1/posts/{id}",
		handlers.GetSinglePost(db),
	)
	mux.Handle(
		"PUT /api/v1/posts/{id}",
		requireAuth(
			handlers.UpdatePost(db),
		),
	)
	mux.Handle(
		"DELETE /api/v1/posts/{id}",
		requireAuth(
			handlers.DeletePost(db),
		),
	)
	mux.Handle(
		"GET /api/v1/me/posts",
		requireAuth(
			handlers.GetMyPosts(db),
		),
	)
	mux.Handle(
		"PATCH /api/v1/posts/{id}/status",
		requireAuth(
			handlers.UpdatePostStatus(db),
		),
	)
	mux.HandleFunc(
		"GET /api/v1/categories/{id}/posts",
		handlers.GetCategoryPosts(db),
	)
	mux.HandleFunc(
		"GET /api/v1/categories",
		handlers.GetCategories(db),
	)
	mux.HandleFunc(
		"GET /api/v1/posts/search",
		handlers.SearchPosts(db),
	)
	mux.HandleFunc(
		"GET /api/v1/posts/filter",
		handlers.FilterPosts(db),
	)
	// Public: view comments
	mux.HandleFunc(
		"GET /api/v1/posts/{id}/comments",
		handlers.GetComments(db),
	)

	// Protected: create comment
	mux.Handle(
		"POST /api/v1/posts/{id}/comments",
		requireAuth(
			handlers.CreateComment(db),
		),
	)
	mux.HandleFunc(
		"GET /api/v1/posts/{id}/likes",
		handlers.GetLikes(db),
	)

	mux.Handle(
		"POST /api/v1/posts/{id}/likes",
		requireAuth(
			handlers.LikePost(db),
		),
	)

	mux.Handle(
		"DELETE /api/v1/posts/{id}/likes",
		requireAuth(
			handlers.UnlikePost(db),
		),
	)
	// Protected: check current user's like status
	mux.Handle(
		"GET /api/v1/posts/{id}/likes/me",
		requireAuth(
			handlers.GetMyLikeStatus(db),
		),
	)
	// Notifications
	mux.Handle(
		"GET /api/v1/notifications",
		requireAuth(
			handlers.GetNotifications(db),
		),
	)

	mux.Handle(
		"GET /api/v1/notifications/unread-count",
		requireAuth(
			handlers.GetUnreadNotificationCount(db),
		),
	)
	mux.Handle(
		"PATCH /api/v1/notifications/read-all",
		requireAuth(
			handlers.MarkAllNotificationsRead(db),
		),
	)

	mux.Handle(
		"PATCH /api/v1/notifications/{id}/read",
		requireAuth(
			handlers.MarkNotificationRead(db),
		),
	)
	return middleware.Logger(cors(limitBody(mux))), chatHub.Shutdown
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		maxBodySize := int64(1 << 20)
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/posts" {
			maxBodySize = images.MaxPostImageRequestSize
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/me/profile/avatar" {
			maxBodySize = images.MaxSingleImageRequestSize
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
		next.ServeHTTP(w, r)
	})
}

func cors(next http.Handler) http.Handler {
	allowed := allowedOrigins()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		origin := r.Header.Get("Origin")

		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// allowedOrigins reads CORS_ORIGIN (comma-separated). Without it, the two
// local Vite dev ports are allowed.
func allowedOrigins() map[string]bool {
	list := os.Getenv("CORS_ORIGIN")
	if list == "" {
		list = "http://localhost:5173,http://localhost:5174"
	}

	allowed := make(map[string]bool)
	for _, origin := range strings.Split(list, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed[origin] = true
		}
	}

	return allowed
}
