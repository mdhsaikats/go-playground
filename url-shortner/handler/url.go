package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"url-shortner/database"
	"url-shortner/model"
	"url-shortner/utils"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func GetUrl(w http.ResponseWriter, r *http.Request) {
	var url model.URLPayload
	var geturl model.GetURLData

	err := json.NewDecoder(r.Body).Decode(&url)
	if err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	query := `SELECT id, short_code FROM url WHERE original_url = $1;`
	query1 := `INSERT INTO url (short_code,original_url) VALUES($1,$2);`

	err = database.DB.QueryRow(r.Context(), query, url.OriginalURL).Scan(&geturl.ID, &geturl.ShortCode)
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":    true,
			"short_url": geturl.ShortCode,
		})
		return
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Error checking the URL", http.StatusInternalServerError)
		fmt.Print(err)
		return
	}

	code, err := utils.GenerateRandomString(10)
	if err != nil {
		http.Error(w, "Error generating code", http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec(r.Context(), query1, code, url.OriginalURL)
	if err != nil {
		http.Error(w, "Error saving short URL", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"status":    true,
		"short_url": code,
	})
}

func ShortCodeRedirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	var OriginalURL string
	query := `UPDATE url SET clicks = clicks + 1 WHERE short_code = $1 RETURNING original_url`

	err := database.DB.QueryRow(r.Context(), query, code).Scan(&OriginalURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		fmt.Print(err)
		return
	}

	http.Redirect(w, r, OriginalURL, http.StatusFound)
}
