package hotkeys

import "testing"

func TestDefaultBindings(t *testing.T) {
	b := Default()
	if len(b) != 2 {
		t.Fatalf("got %d bindings", len(b))
	}
	if b[0].Name != "full" || b[1].Name != "window" {
		t.Fatalf("names %q %q", b[0].Name, b[1].Name)
	}
	if b[0].Key == b[1].Key {
		t.Fatal("both shortcuts use the same key")
	}
	if b[0].Label != modLabel+"+[" || b[1].Label != modLabel+"+]" {
		t.Fatalf("labels %q %q", b[0].Label, b[1].Label)
	}
}
