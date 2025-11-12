package middleware

import (
	"bytes"
	"io"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
)

// GinLoggingMiddleware logs requests in Gin with colors and optional bodies
func GinLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Capture request body if in dev mode
		var reqBody string
		if c.Request.Body != nil && strings.ToLower(c.GetString("mode")) == "dev" {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			reqBody = strings.TrimSpace(string(bodyBytes))
		}

		// Capture response body using ResponseWriter
		respBody := &bytes.Buffer{}
		writer := &bodyWriter{body: respBody, ResponseWriter: c.Writer}
		c.Writer = writer

		// Process request
		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()
		resBodyStr := ""
		if strings.ToLower(c.GetString("mode")) == "dev" {
			resBodyStr = strings.TrimSpace(respBody.String())
		}

		// Choose color based on status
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

		col.Printf("%s %s %s status:%d duration:%v\n",
			time.Now().Format("2006-01-02 15:04:05"),
			c.Request.Method,
			c.Request.URL.Path,
			status,
			duration,
		)

		if strings.ToLower(c.GetString("mode")) == "dev" {
			if reqBody != "" {
				col.Printf("REQ BODY: %s\n", reqBody)
			}
			if resBodyStr != "" {
				col.Printf("RES BODY: %s\n", resBodyStr)
			}
			col.Println()
		}
	}
}

// bodyWriter is a wrapper to capture response body
type bodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}
