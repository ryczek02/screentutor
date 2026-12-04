// Package hub keeps the list of captures and fans out live updates to
// every connected browser.
package hub

import (
	"strconv"
	"sync"
	"time"
)

// Status of a single capture.
type Status string

const (
	StatusThinking Status = "thinking"
	StatusDone     Status = "done"
	StatusError    Status = "error"
)

// Item is one screenshot and the explanation Claude wrote for it.
type Item struct {
	ID      int       `json:"id"`
	Mode    string    `json:"mode"`
	Created time.Time `json:"created"`
	Status  Status    `json:"status"`
	Text    string    `json:"text"`
	Error   string    `json:"error,omitempty"`
	Image   string    `json:"image"`
}

// Event is sent to subscribers. Kind is "item" (full snapshot of an item)
// or "delta" (a piece of text appended to an item).
type Event struct {
	Kind  string `json:"kind"`
	Item  *Item  `json:"item,omitempty"`
	ID    int    `json:"id,omitempty"`
	Delta string `json:"delta,omitempty"`
}

// Hub stores items in memory and broadcasts changes.
type Hub struct {
	mu     sync.Mutex
	items  []*Item
	images map[int][]byte
	subs   map[chan Event]struct{}
	nextID int
	limit  int
}

// New returns a hub that keeps at most limit items (0 means 50).
func New(limit int) *Hub {
	if limit <= 0 {
		limit = 50
	}
	return &Hub{images: map[int][]byte{}, subs: map[chan Event]struct{}{}, nextID: 1, limit: limit}
}

// Add stores a new capture in the "thinking" state and returns its id.
func (h *Hub) Add(mode string, png []byte) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextID
	h.nextID++
	it := &Item{ID: id, Mode: mode, Created: time.Now(), Status: StatusThinking, Image: imageURL(id)}
	h.items = append(h.items, it)
	h.images[id] = png
	for len(h.items) > h.limit {
		delete(h.images, h.items[0].ID)
		h.items = h.items[1:]
	}
	h.broadcast(Event{Kind: "item", Item: copyItem(it)})
	return id
}

// Append adds streamed text to an item.
func (h *Hub) Append(id int, delta string) {
	if delta == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	it := h.find(id)
	if it == nil {
		return
	}
	it.Text += delta
	h.broadcast(Event{Kind: "delta", ID: id, Delta: delta})
}

// Finish marks an item as done, or as failed when err is not nil.
// A non-empty final text replaces the streamed text.
func (h *Hub) Finish(id int, final string, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	it := h.find(id)
	if it == nil {
		return
	}
	if final != "" {
		it.Text = final
	}
	if err != nil {
		it.Status = StatusError
		it.Error = err.Error()
	} else {
		it.Status = StatusDone
	}
	h.broadcast(Event{Kind: "item", Item: copyItem(it)})
}

// Items returns a copy of all items, oldest first.
func (h *Hub) Items() []Item {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]Item, len(h.items))
	for i, it := range h.items {
		out[i] = *it
	}
	return out
}

// Image returns the PNG for an item.
func (h *Hub) Image(id int) ([]byte, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	b, ok := h.images[id]
	return b, ok
}

// Subscribe returns a channel of events and a function that closes it.
// Slow subscribers miss events instead of blocking the hub; the page
// reloads the full list when it reconnects.
func (h *Hub) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 256)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, ch)
			h.mu.Unlock()
			close(ch)
		})
	}
}

func (h *Hub) broadcast(e Event) {
	for ch := range h.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

func (h *Hub) find(id int) *Item {
	for _, it := range h.items {
		if it.ID == id {
			return it
		}
	}
	return nil
}

func copyItem(it *Item) *Item {
	c := *it
	return &c
}

func imageURL(id int) string {
	return "/api/image/" + strconv.Itoa(id)
}
