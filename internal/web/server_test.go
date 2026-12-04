package web

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ryczek02/screentutor/internal/hub"
)

func newTest(t *testing.T) (*hub.Hub, *httptest.Server) {
	t.Helper()
	h := hub.New(0)
	srv := httptest.NewServer(New(h, "secret"))
	t.Cleanup(srv.Close)
	return h, srv
}

func TestTokenRequired(t *testing.T) {
	_, srv := newTest(t)
	for _, path := range []string{"/", "/api/items", "/api/events", "/api/image/1", "/?t=wrong"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", path, res.StatusCode)
		}
	}
}

func TestIndexSetsCookie(t *testing.T) {
	_, srv := newTest(t)
	res, err := http.Get(srv.URL + "/?t=secret")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("status %d, type %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	var found bool
	for _, c := range res.Cookies() {
		if c.Name == cookieName && c.Value == "secret" {
			found = true
		}
	}
	if !found {
		t.Fatal("token cookie not set")
	}

	req, _ := http.NewRequest("GET", srv.URL+"/api/items", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("cookie auth: status %d", res2.StatusCode)
	}
}

func TestItemsAndImage(t *testing.T) {
	h, srv := newTest(t)
	id := h.Add("full", []byte("\x89PNG fake"))
	h.Append(id, "A")
	h.Finish(id, "", nil)

	res, err := http.Get(srv.URL + "/api/items?t=secret")
	if err != nil {
		t.Fatal(err)
	}
	var items []hub.Item
	if err := json.NewDecoder(res.Body).Decode(&items); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(items) != 1 || items[0].Text != "A" || items[0].Status != hub.StatusDone {
		t.Fatalf("items = %+v", items)
	}

	res, err = http.Get(srv.URL + items[0].Image + "?t=secret")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("image: status %d type %s", res.StatusCode, res.Header.Get("Content-Type"))
	}

	for _, p := range []string{"/api/image/999", "/api/image/abc"} {
		res, err = http.Get(srv.URL + p + "?t=secret")
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatalf("%s: status %d, want 404", p, res.StatusCode)
		}
	}
}

func TestEventsStreamLive(t *testing.T) {
	h, srv := newTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events?t=secret", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}

	r := bufio.NewReader(res.Body)
	// The handler writes "retry:" right after subscribing, so events
	// published after reading it reach this client.
	if line, _ := r.ReadString('\n'); !strings.HasPrefix(line, "retry:") {
		t.Fatalf("first line %q", line)
	}

	id := h.Add("window", nil)
	h.Append(id, "Hello")

	var events []hub.Event
	for len(events) < 2 {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if data, ok := strings.CutPrefix(strings.TrimSpace(line), "data: "); ok {
			var e hub.Event
			if err := json.Unmarshal([]byte(data), &e); err != nil {
				t.Fatal(err)
			}
			events = append(events, e)
		}
	}
	if events[0].Kind != "item" || events[0].Item.Mode != "window" {
		t.Fatalf("first event %+v", events[0])
	}
	if events[1].Kind != "delta" || events[1].Delta != "Hello" || events[1].ID != id {
		t.Fatalf("second event %+v", events[1])
	}
}

func TestNewToken(t *testing.T) {
	a, b := NewToken(), NewToken()
	if len(a) != 16 || a == b {
		t.Fatalf("tokens %q %q", a, b)
	}
}
