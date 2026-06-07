package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"campuslost/internal/domain"
	"campuslost/internal/service"
	"campuslost/internal/telegram"
)

type contextKey string

const userContextKey contextKey = "user"

func AuthMiddleware(userSvc *service.UserService, debugMode bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var user *domain.User
			var err error

			if debugMode {
				// Dev mode: X-Debug-Telegram-Id header
				idStr := r.Header.Get("X-Debug-Telegram-Id")
				if idStr == "" {
					writeError(w, http.StatusUnauthorized, "missing X-Debug-Telegram-Id header")
					return
				}
				telegramID, parseErr := strconv.ParseInt(idStr, 10, 64)
				if parseErr != nil {
					writeError(w, http.StatusUnauthorized, "invalid telegram id")
					return
				}
				user, err = userSvc.GetOrCreate(r.Context(), telegramID, "", "", "")
			} else {
				// Production: validate Telegram initData
				initData := r.Header.Get("X-Telegram-Init-Data")
				if initData == "" {
					writeError(w, http.StatusUnauthorized, "missing init data")
					return
				}
				tgUser, validateErr := telegram.ValidateInitData(initData, r.Header.Get("X-Bot-Token"))
				if validateErr != nil {
					writeError(w, http.StatusUnauthorized, "invalid init data")
					return
				}
				user, err = userSvc.GetOrCreate(r.Context(), tgUser.ID, tgUser.Username, tgUser.FirstName, tgUser.LastName)
			}

			if err != nil {
				writeError(w, http.StatusInternalServerError, "auth error")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func currentUser(r *http.Request) *domain.User {
	user, _ := r.Context().Value(userContextKey).(*domain.User)
	return user
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
