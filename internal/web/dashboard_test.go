package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDashboardAssets(t *testing.T) {
	server, err := New(Config{MaxClients: 2, Queue: 2, WriteTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	for path, content := range map[string]string{
		"/": "EEG Monitor", "/dashboard.js": "new WebSocket", "/dashboard.css": "canvas",
	} {
		recorder := httptest.NewRecorder()
		server.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), content) {
			t.Errorf("%s: status %d, response %q", path, recorder.Code, recorder.Body.String())
		}
	}
}
