package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
)

const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type Store struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewStore() *Store { return &Store{urls: map[string]string{}} }

func newCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		k, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		b[i] = alphabet[k.Int64()]
	}
	return string(b)
}

func (s *Store) Add(target string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		c := newCode(6)
		if _, taken := s.urls[c]; !taken {
			s.urls[c] = target
			return c
		}
	}
}

func (s *Store) Get(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.urls[code]
	return u, ok
}

func (s *Store) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var body struct{ URL string `json:"url"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
			!(strings.HasPrefix(body.URL, "http://") || strings.HasPrefix(body.URL, "https://")) {
			http.Error(w, "need a JSON body with an http(s) url", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"code": s.Add(body.URL)})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if u, ok := s.Get(strings.TrimPrefix(r.URL.Path, "/")); ok {
			http.Redirect(w, r, u, http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})
	return mux
}

func main() {
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", NewStore().Handler()))
}
