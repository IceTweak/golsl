// Package web exposes metrics with bounded WebSocket fan-out.
package web

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type Config struct {
	MaxClients, Queue int
	WriteTimeout      time.Duration
}
type Server struct {
	mu      sync.Mutex
	clients map[*client]struct{}
	closed  bool
	config  Config
	workers sync.WaitGroup
}
type client struct {
	conn  *websocket.Conn
	queue chan []byte
	done  chan struct{}
	once  sync.Once
}

func (c *client) stop() { c.once.Do(func() { close(c.done); c.conn.Close() }) }

func New(cfg Config) (*Server, error) {
	if cfg.MaxClients < 1 || cfg.MaxClients > 128 || cfg.Queue < 1 || cfg.Queue > 16 || cfg.WriteTimeout <= 0 || cfg.WriteTimeout > 10*time.Second {
		return nil, fmt.Errorf("invalid WebSocket limits")
	}
	return &Server{clients: make(map[*client]struct{}), config: cfg}, nil
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("GET /ws", s.upgrade)
	s.addDashboard(mux)
	return mux
}
func (s *Server) upgrade(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		http.Error(w, "shutting down", http.StatusServiceUnavailable)
		return
	}
	if len(s.clients) >= s.config.MaxClients {
		http.Error(w, "client limit", http.StatusServiceUnavailable)
		return
	}
	// Gorilla's default CheckOrigin enforces same Host for browser Origin headers.
	u := websocket.Upgrader{HandshakeTimeout: s.config.WriteTimeout, ReadBufferSize: 1024, WriteBufferSize: 4096}
	conn, err := u.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{conn: conn, queue: make(chan []byte, s.config.Queue), done: make(chan struct{})}
	s.clients[c] = struct{}{}
	s.workers.Add(2)
	go s.read(c)
	go s.write(c)
}
func (s *Server) read(c *client) {
	defer s.workers.Done()
	defer func() { c.stop(); s.mu.Lock(); delete(s.clients, c); s.mu.Unlock() }()
	c.conn.SetReadLimit(1024)
	if err := c.conn.SetReadDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return
	}
	c.conn.SetPongHandler(func(string) error { return c.conn.SetReadDeadline(time.Now().Add(30 * time.Second)) })
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}
func (s *Server) write(c *client) {
	defer s.workers.Done()
	defer c.stop()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case data := <-c.queue:
			if err := c.conn.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout)); err != nil {
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(s.config.WriteTimeout)); err != nil {
				return
			}
		}
	}
}
func (s *Server) Publish(data []byte) error {
	if len(data) > 1<<20 || !json.Valid(data) {
		return fmt.Errorf("invalid or oversized JSON frame")
	}
	frame := append([]byte(nil), data...)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("WebSocket server closed")
	}
	for c := range s.clients {
		select {
		case c.queue <- frame:
		default:
			c.stop()
			delete(s.clients, c)
		}
	}
	return nil
}
func (s *Server) ClientCount() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.clients) }
func (s *Server) Close() {
	s.mu.Lock()
	s.closed = true
	for c := range s.clients {
		c.stop()
	}
	s.mu.Unlock()
	s.workers.Wait()
}
