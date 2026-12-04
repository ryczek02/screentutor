package hub

import (
	"errors"
	"testing"
	"time"
)

func TestAddAppendFinish(t *testing.T) {
	h := New(0)
	ch, cancel := h.Subscribe()
	defer cancel()

	id := h.Add("full", []byte("png"))
	h.Append(id, "Answer: ")
	h.Append(id, "B")
	h.Finish(id, "", nil)

	want := []string{"item", "delta", "delta", "item"}
	for i, kind := range want {
		select {
		case e := <-ch:
			if e.Kind != kind {
				t.Fatalf("event %d: kind %q, want %q", i, e.Kind, kind)
			}
		case <-time.After(time.Second):
			t.Fatalf("event %d: timeout", i)
		}
	}

	items := h.Items()
	if len(items) != 1 || items[0].Text != "Answer: B" || items[0].Status != StatusDone {
		t.Fatalf("unexpected items: %+v", items)
	}
	if img, ok := h.Image(id); !ok || string(img) != "png" {
		t.Fatalf("image not stored")
	}
}

func TestFinishWithErrorAndFinalText(t *testing.T) {
	h := New(0)
	id := h.Add("window", nil)
	h.Append(id, "partial")
	h.Finish(id, "final", errors.New("boom"))
	it := h.Items()[0]
	if it.Status != StatusError || it.Error != "boom" || it.Text != "final" {
		t.Fatalf("unexpected item: %+v", it)
	}
}

func TestLimitDropsOldest(t *testing.T) {
	h := New(2)
	a := h.Add("full", []byte("a"))
	h.Add("full", []byte("b"))
	h.Add("full", []byte("c"))
	items := h.Items()
	if len(items) != 2 || items[0].ID != a+1 {
		t.Fatalf("unexpected items: %+v", items)
	}
	if _, ok := h.Image(a); ok {
		t.Fatalf("image of dropped item still stored")
	}
}

func TestUnknownIDIsIgnored(t *testing.T) {
	h := New(0)
	h.Append(42, "x")
	h.Finish(42, "", nil)
	if len(h.Items()) != 0 {
		t.Fatal("unknown id created an item")
	}
}

func TestCancelTwice(t *testing.T) {
	h := New(0)
	_, cancel := h.Subscribe()
	cancel()
	cancel()
	h.Add("full", nil) // must not panic on a closed channel
}
