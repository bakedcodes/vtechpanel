package middleware

import (
	"net/http"
	"time"

	"github.com/kgretzky/evilginx2/backend/internal/db"
)

type auditResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *auditResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func Audit(store *db.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			aw := &auditResponseWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(aw, r)

			customerID, hasCustomer := CustomerIDFromContext(r.Context())
			var cid *string
			if hasCustomer {
				cid = &customerID
			}

			_ = store.CreateAuditLog(
				cid,
				r.Method+" "+r.URL.Path,
				"http_request",
				"",
				"",
				r.RemoteAddr,
			)
			_ = start
		})
	}
}
