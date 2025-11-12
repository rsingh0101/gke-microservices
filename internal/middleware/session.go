package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type ctxKey string

const sessionCtxKey ctxKey = "userID"

// Session represents a user session
type Session struct {
	mu       sync.RWMutex
	sessions map[string]int64 // map session token to user ID
}

func NewSession() *Session {
	return &Session{
		sessions: make(map[string]int64),
	}
}

func (s *Session) Set(token string, userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = userID
}

func (s *Session) Get(token string) (int64, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, exists := s.sessions[token]
	return userID, exists
}

func (s *Session) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func NewSid() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// func Middleware(session *Session, next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		c, _ := r.Cookie("sid")
// 		if c != nil {
// 			if uid, ok := session.Get(c.Value); ok {
// 				ctx := context.WithValue(r.Context(), userIDKey, uid)
// 				r = r.WithContext(ctx)
// 			}
// 		}
// 		next.ServeHTTP(w, r)
// 	})
// }
