// === STAGE 8: middleware.go — модуль учёта личных расходов ===
// [AUTO] Файл middleware.go: учёт расходов, Stage 8
// package handlers
package handlers

// import (
import (
	"context"
	"net/http"
)

// type contextKey string
type contextKey string

// const userIDKey contextKey = "userID"
const userIDKey contextKey = "userID"

// func (h *Handler) AuthRequired(next http.HandlerFunc) http.H...
func (h *Handler) AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, ok := h.sessions.Get(cookie.Value)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// func getUserID(r *http.Request) int64 {
func getUserID(r *http.Request) int64 {
	return r.Context().Value(userIDKey).(int64)
}
