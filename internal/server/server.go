package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type Server struct {
	mu       sync.Mutex
	http     *http.Server
	listener net.Listener
	running  bool
	addr     string
}

func New() *Server {
	return &Server{}
}

func (s *Server) Start(addr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("server is already running")
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.home)
	mux.HandleFunc("/api/status", s.status)
	mux.HandleFunc("/api/health", s.health)

	s.http = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	s.listener = listener
	s.addr = listener.Addr().String()
	s.running = true

	go func() {
		err := s.http.Serve(listener)

		s.mu.Lock()
		s.running = false
		s.http = nil
		s.listener = nil
		s.mu.Unlock()

		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("[ERROR] HTTP server: %v\n", err)
		}
	}()

	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	if !s.running || s.http == nil {
		s.mu.Unlock()
		return fmt.Errorf("server is not running")
	}
	httpServer := s.http
	s.mu.Unlock()

	return httpServer.Shutdown(ctx)
}

func (s *Server) Status() (bool, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running, s.addr
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Nova Server</title>
<style>
body {
	background: #0b0b0b;
	color: #00ff88;
	font-family: monospace;
	display: grid;
	place-items: center;
	min-height: 90vh;
}
main {
	border: 1px solid #00ff88;
	padding: 35px;
	max-width: 500px;
	width: 80%;
}
h1 { letter-spacing: 8px; }
p { color: #aaa; }
a { color: #00ff88; }
</style>
</head>
<body>
<main>
<h1>NOVA</h1>
<p>Minimal Go HTTP Server</p>
<p>[ ONLINE ]</p>
<hr>
<p>System: Operational</p>
<p>Runtime: Go</p>
<p>Port: HTTP</p>
<a href="/api/status">View API Status</a>
</main>
</body>
</html>`)
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	running, addr := s.Status()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"application": "Nova",
		"version":     "1.0.0",
		"status":      "online",
		"running":     running,
		"address":     addr,
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}
