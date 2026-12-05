package routes

import (
	"net/http"
	"os"
	"strings"
	"time"

	"project250/backend/internal/handlers"
	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(db *pgxpool.Pool, jwtSecret string) http.Handler {
	mux := http.NewServeMux()

	// 10 attempts per minute per IP, shared by login and register.
	authLimit := middleware.NewRateLimiter(10, time.Minute).Limit

	// Public routes
	mux.HandleFunc("GET /api/v1/health", handlers.Health(db))
	mux.Handle("POST /api/v1/auth/register", authLimit(handlers.Register(db)))
	mux.Handle("POST /api/v1/auth/login", authLimit(handlers.Login(db, jwtSecret)))

	// Protected routes

	mux.Handle(
		"GET /api/v1/me",
		middleware.RequireAuth(jwtSecret)(
			http.HandlerFunc(handlers.Me),
		),
	)
	mux.Handle(
		"GET /api/v1/admin/check",
		middleware.RequireAuth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(handlers.AdminCheck),
			),
		),
	)
	mux.Handle(
		"GET /api/v1/me/profile",
		middleware.RequireAuth(jwtSecret)(
			http.HandlerFunc(handlers.GetProfile(db)),
		),
	)

	mux.Handle(
		"PUT /api/v1/me/profile",
		middleware.RequireAuth(jwtSecret)(
			http.HandlerFunc(handlers.UpdateProfile(db)),
		),
	)
	mux.HandleFunc(
		"GET /api/v1/users/{username}",
		handlers.GetPublicProfile(db),
	)
	mux.Handle(
		"POST /api/v1/posts",
		middleware.RequireAuth(jwtSecret)(
			http.HandlerFunc(handlers.CreatePost(db)),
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
		middleware.RequireAuth(jwtSecret)(
			handlers.UpdatePost(db),
		),
	)
	mux.Handle(
		"DELETE /api/v1/posts/{id}",
		middleware.RequireAuth(jwtSecret)(
			handlers.DeletePost(db),
		),
	)
	mux.Handle(
		"GET /api/v1/me/posts",
		middleware.RequireAuth(jwtSecret)(
			handlers.GetMyPosts(db),
		),
	)
	mux.Handle(
		"PATCH /api/v1/posts/{id}/status",
		middleware.RequireAuth(jwtSecret)(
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
		middleware.RequireAuth(jwtSecret)(
			handlers.CreateComment(db),
		),
	)
	mux.HandleFunc(
		"GET /api/v1/posts/{id}/likes",
		handlers.GetLikes(db),
	)

	mux.Handle(
		"POST /api/v1/posts/{id}/likes",
		middleware.RequireAuth(jwtSecret)(
			handlers.LikePost(db),
		),
	)

	mux.Handle(
		"DELETE /api/v1/posts/{id}/likes",
		middleware.RequireAuth(jwtSecret)(
			handlers.UnlikePost(db),
		),
	)
	// Protected: check current user's like status
	mux.Handle(
		"GET /api/v1/posts/{id}/likes/me",
		middleware.RequireAuth(jwtSecret)(
			handlers.GetMyLikeStatus(db),
		),
	)
	// Notifications
	mux.Handle(
		"GET /api/v1/notifications",
		middleware.RequireAuth(jwtSecret)(
			handlers.GetNotifications(db),
		),
	)

	mux.Handle(
		"GET /api/v1/notifications/unread-count",
		middleware.RequireAuth(jwtSecret)(
			handlers.GetUnreadNotificationCount(db),
		),
	)
	mux.Handle(
		"PATCH /api/v1/notifications/read-all",
		middleware.RequireAuth(jwtSecret)(
			handlers.MarkAllNotificationsRead(db),
		),
	)

	mux.Handle(
		"PATCH /api/v1/notifications/{id}/read",
		middleware.RequireAuth(jwtSecret)(
			handlers.MarkNotificationRead(db),
		),
	)
	return middleware.Logger(cors(limitBody(mux)))
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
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
