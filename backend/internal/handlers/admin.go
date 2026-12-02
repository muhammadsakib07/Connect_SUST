package handlers

import (
    "net/http"

    "project250/backend/internal/middleware"
)

func AdminCheck(w http.ResponseWriter, r *http.Request) {
    user, _ := middleware.UserFromContext(r.Context())

    writeJSON(w, http.StatusOK, map[string]interface{}{
        "message": "Welcome to the ConnectSUST admin area",
        "user_id": user.ID,
        "role":    user.Role,
    })
}