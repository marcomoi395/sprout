package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/justinas/alice"
	"github.com/justinas/nosurf"
)

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	auth := alice.New(a.requireAuth)

	mux.HandleFunc("GET /api/csrf", a.csrfToken)
	mux.HandleFunc("POST /api/register", a.register)
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)

	mux.Handle("GET /api/entries", auth.ThenFunc(a.listEntries))
	mux.Handle("POST /api/entries", auth.ThenFunc(a.createEntry))
	mux.Handle("DELETE /api/entries/{id}", auth.ThenFunc(a.deleteEntry))

	mux.Handle("GET /api/review", auth.ThenFunc(a.nextReview))
	mux.Handle("POST /api/review/{id}", auth.ThenFunc(a.answerReview))

	return alice.New(logRequest, a.sessions.LoadAndSave, a.noSurf).Then(mux)
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	})
}

func (a *app) noSurf(next http.Handler) http.Handler {
	secure := strings.HasPrefix(a.origin, "https://")
	h := nosurf.New(next)
	h.SetBaseCookie(http.Cookie{
		Path:     "/",
		MaxAge:   nosurf.MaxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	h.SetIsTLSFunc(func(*http.Request) bool { return secure })
	// The Next.js proxy rewrites Host, so the public origin has to be allowed explicitly.
	h.SetIsAllowedOriginFunc(func(u *url.URL) bool { return u.Scheme+"://"+u.Host == a.origin })
	h.SetFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Warn("csrf check failed", "reason", nosurf.Reason(r))
		writeError(w, http.StatusForbidden, "Phiên làm việc không hợp lệ, hãy thử lại")
	}))
	return h
}

func (a *app) csrfToken(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"token": nosurf.Token(r)})
}

func (a *app) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.userID(r) == 0 {
			writeError(w, http.StatusUnauthorized, "Bạn cần đăng nhập")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *app) userID(r *http.Request) int64 {
	return a.sessions.GetInt64(r.Context(), "userID")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeFieldErrors(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "Dữ liệu không hợp lệ", "fields": fields})
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "Máy chủ gặp lỗi, hãy thử lại sau")
}

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report fields under the names the client sent.
	v.RegisterTagNameFunc(func(f reflect.StructField) string { return f.Tag.Get("json") })
	return v
}

// readInput decodes the JSON body into dst, calls its normalize method if it has
// one, and validates it. On false it has already responded.
func readInput(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu gửi lên không đọc được")
		return false
	}
	if n, ok := dst.(interface{ normalize() }); ok {
		n.normalize()
	}

	var invalid validator.ValidationErrors
	if err := validate.Struct(dst); errors.As(err, &invalid) {
		fields := map[string]string{}
		for _, e := range invalid {
			fields[e.Field()] = validationMessage(e)
		}
		writeFieldErrors(w, fields)
		return false
	} else if err != nil {
		serverError(w, r, err)
		return false
	}
	return true
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "Không được để trống"
	case "email":
		return "Email không hợp lệ"
	case "min":
		return "Cần ít nhất " + e.Param() + " ký tự"
	case "max":
		return "Tối đa " + e.Param() + " ký tự"
	default:
		return "Giá trị không hợp lệ"
	}
}
