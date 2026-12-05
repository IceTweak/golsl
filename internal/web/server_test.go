package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebSocketPublishesJSON(t *testing.T) {
	// Given a real HTTP/WebSocket server.
	h, err := New(Config{MaxClients: 2, Queue: 2, WriteTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	srv := newTestServer(t, h.Handler())
	defer srv.Close()
	c, _, err := srv.Dialer.DialContext(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// When a JSON frame is published.
	if err := h.Publish([]byte(`{"count":2}`)); err != nil {
		t.Fatal(err)
	}
	if err := c.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	_, data, err := c.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	// Then a real client receives the frame unchanged.
	if string(data) != `{"count":2}` {
		t.Fatal(string(data))
	}
}
func TestHealth(t *testing.T) {
	h, err := New(Config{MaxClients: 1, Queue: 1, WriteTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	w := httptest.NewRecorder()
	h.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestOriginAndClientLimit(t *testing.T) {
	h, err := New(Config{MaxClients: 1, Queue: 1, WriteTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	srv := newTestServer(t, h.Handler())
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	if c, r, err := srv.Dialer.Dial(url, http.Header{"Origin": []string{"https://elsewhere.invalid"}}); err == nil {
		c.Close()
		t.Fatal("cross-origin accepted")
	} else if r.StatusCode != 403 {
		t.Fatal(r.StatusCode)
	}
	c, _, err := srv.Dialer.Dial(url, http.Header{"Origin": []string{srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c, r, err := srv.Dialer.Dial(url, nil); err == nil {
		c.Close()
		t.Fatal("limit ignored")
	} else if r.StatusCode != 503 {
		t.Fatal(r.StatusCode)
	}
}
func TestSlowClientDisconnected(t *testing.T) {
	// Given a real client that never reads and a bounded one-frame queue.
	h, err := New(Config{MaxClients: 1, Queue: 1, WriteTimeout: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	srv := newTestServer(t, h.Handler())
	defer srv.Close()
	c, _, err := srv.Dialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	payload := []byte(`{"data":"` + strings.Repeat("x", 512*1024) + `"}`)
	// When publication exceeds its receive capacity.
	deadline := time.Now().Add(2 * time.Second)
	for h.ClientCount() > 0 && time.Now().Before(deadline) {
		if err := h.Publish(payload); err != nil {
			t.Fatal(err)
		}
	}
	// Then it is removed; shutdown joins both socket workers.
	if h.ClientCount() != 0 {
		t.Fatal("slow client remained connected")
	}
	h.Close()
}
func TestInvalidPublishAndConfiguration(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("accepted zero limits")
	}
	h, err := New(Config{MaxClients: 1, Queue: 1, WriteTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	for _, p := range [][]byte{[]byte(`{"x":NaN}`), make([]byte, (1<<20)+1)} {
		if err := h.Publish(p); err == nil {
			t.Fatal("invalid frame accepted")
		}
	}
}
