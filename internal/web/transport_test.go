package web

import (
	"context"
	"github.com/gorilla/websocket"
	"net"
	"net/http"
	"sync"
	"testing"
)

// A real HTTP/WebSocket exchange over net.Pipe needs no OS listen permission.
// The slow-reader case deterministically blocks at the transport write boundary.
type pipeListener struct {
	incoming chan net.Conn
	done     chan struct{}
	once     sync.Once
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.incoming:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *pipeListener) Close() error   { l.once.Do(func() { close(l.done) }); return nil }
func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 80} }

type testServer struct {
	URL    string
	Dialer *websocket.Dialer
	Close  func()
}

func newTestServer(t *testing.T, h http.Handler) *testServer {
	t.Helper()
	l := &pipeListener{incoming: make(chan net.Conn), done: make(chan struct{})}
	server := &http.Server{Handler: h}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := server.Serve(l); err != nil && err != http.ErrServerClosed {
			t.Error(err)
		}
	}()
	d := &websocket.Dialer{NetDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		client, peer := net.Pipe()
		select {
		case l.incoming <- peer:
			return client, nil
		case <-ctx.Done():
			client.Close()
			peer.Close()
			return nil, ctx.Err()
		case <-l.done:
			client.Close()
			peer.Close()
			return nil, net.ErrClosed
		}
	}}
	return &testServer{URL: "http://127.0.0.1", Dialer: d, Close: func() {
		if err := server.Close(); err != nil {
			t.Error(err)
		}
		<-done
	}}
}
