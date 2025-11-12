package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fatih/color"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func newResponseRecorder(w http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
		body:           &bytes.Buffer{},
	}
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// LoggingMiddleware logs HTTP requests & responses with colors and optional bodies
func LoggingMiddleware(next http.Handler, mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		start := time.Now()

		// Capture request body (if dev mode)
		var reqBody string
		if r.Body != nil && strings.ToLower(mode) == "dev" {
			bodyBytes, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			reqBody = strings.TrimSpace(string(bodyBytes))
		}

		// Capture response
		rec := newResponseRecorder(w)

		// Process the request
		next.ServeHTTP(rec, r)

		duration := time.Since(start)
		status := rec.statusCode

		// Choose color by status
		var col *color.Color
		switch {
		case status >= 200 && status < 300:
			col = color.New(color.FgGreen)
		case status >= 300 && status < 400:
			col = color.New(color.FgCyan)
		case status >= 400 && status < 500:
			col = color.New(color.FgYellow)
		case status >= 500:
			col = color.New(color.FgRed)
		default:
			col = color.New(color.FgWhite)
		}

		// Log core request info
		col.Printf("%s %s %s status:%d duration:%v\n",
			time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			status,
			duration,
		)

		// Print request & response bodies (only in dev)
		if strings.ToLower(mode) == "dev" {
			if reqBody != "" {
				col.Printf("REQ BODY: %s\n", reqBody)
			}
			if rec.body.Len() > 0 {
				col.Printf("RES BODY: %s\n", strings.TrimSpace(rec.body.String()))
			}
			col.Println()
		}
	})
}
