package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go-otp-auth/internal/middleware"
	"go-otp-auth/internal/user"
)

// UserHandler struct and NewUserHandler remain the same...
type UserHandler struct {
	repo *user.Repository
}

func NewUserHandler(repo *user.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

// GetMe and GetUserByID remain the same...
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.ContextUserKey).(string)
	if !ok {
		writeError(w, http.StatusUnauthorized, "User ID not found in context")
		return
	}

	currentUser, err := h.repo.FindByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "User not found")
		} else {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve user")
		}
		return
	}
	writeJSON(w, http.StatusOK, currentUser)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	foundUser, err := h.repo.FindByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "User not found")
		} else {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve user")
		}
		return
	}
	writeJSON(w, http.StatusOK, foundUser)
}

// --- MODIFIED ListUsers METHOD ---
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Get pagination and search parameters from query string
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	searchQuery := r.URL.Query().Get("q") // <-- Read the new search query param

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	// Call the repository's List method with the new search query
	users, total, err := h.repo.List(r.Context(), limit, offset, searchQuery)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}

	response := map[string]interface{}{
		"items":  users,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}
	writeJSON(w, http.StatusOK, response)
}
