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
	srv := httptest.NewServer(New(h))
	t.Cleanup(srv.Close)
	return h, srv
}

func TestIndex(t *testing.T) {
	_, srv := newTest(t)
	res, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("status %d, type %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
}

func TestItemsAndImage(t *testing.T) {
	h, srv := newTest(t)
	id := h.Add("full", []byte("\x89PNG fake"))
	h.Append(id, "A")
	h.Finish(id, "", nil)

	res, err := http.Get(srv.URL + "/api/items")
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

	res, err = http.Get(srv.URL + items[0].Image + "")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("image: status %d type %s", res.StatusCode, res.Header.Get("Content-Type"))
	}

	for _, p := range []string{"/api/image/999", "/api/image/abc"} {
		res, err = http.Get(srv.URL + p + "")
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
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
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
