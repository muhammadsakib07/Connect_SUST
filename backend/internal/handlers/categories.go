package handlers

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func GetCategories(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(r.Context(), `
			SELECT id, name, slug
			FROM categories
			ORDER BY id ASC
		`)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve categories")
			return
		}
		defer rows.Close()

		categories := make([]Category, 0)

		for rows.Next() {
			var category Category

			if err := rows.Scan(
				&category.ID,
				&category.Name,
				&category.Slug,
			); err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read categories")
				return
			}

			categories = append(categories, category)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read categories")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"categories": categories,
		})
	}
}
