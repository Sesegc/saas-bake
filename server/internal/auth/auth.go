package auth

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type User struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	StoreID  uint   `json:"storeId"`
}

type Service struct {
	mu     sync.RWMutex
	tokens map[string]User
	users  map[string]struct {
		Password string
		User     User
	}
}

func NewService() *Service {
	return &Service{
		tokens: make(map[string]User),
		users: map[string]struct {
			Password string
			User     User
		}{
			"owner":   {Password: "123456", User: User{Username: "owner", Role: "owner", StoreID: 0}},
			"manager": {Password: "123456", User: User{Username: "manager", Role: "manager", StoreID: 1}},
			"cashier": {Password: "123456", User: User{Username: "cashier", Role: "cashier", StoreID: 1}},
		},
	}
}

func (s *Service) Login(username, password string) (string, User, bool) {
	rec, ok := s.users[username]
	if !ok || rec.Password != password {
		return "", User{}, false
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.tokens[token] = rec.User
	s.mu.Unlock()
	return token, rec.User, true
}

func (s *Service) Verify(token string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.tokens[token]
	return u, ok
}
