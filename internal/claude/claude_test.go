package claude

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

const sampleStream = `{"type":"system","subtype":"init"}
{"type":"stream_event","event":{"type":"message_start"}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"hmm"}}}
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"B. Paris"}}}
not json at all
{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"\nBecause..."}}}
{"type":"assistant","message":{}}
{"type":"result","subtype":"success","is_error":false,"result":"B. Paris\nBecause..."}
`

func TestParseStream(t *testing.T) {
	var deltas []string
	final, err := ParseStream(strings.NewReader(sampleStream), func(s string) { deltas = append(deltas, s) })
	if err != nil {
		t.Fatal(err)
	}
	if final != "B. Paris\nBecause..." {
		t.Fatalf("final = %q", final)
	}
	if strings.Join(deltas, "|") != "B. Paris|\nBecause..." {
		t.Fatalf("deltas = %q", deltas)
	}
}

func TestParseStreamError(t *testing.T) {
	in := `{"type":"result","subtype":"error_during_execution","is_error":true,"result":"rate limited"}` + "\n"
	_, err := ParseStream(strings.NewReader(in), nil)
	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseStreamNoResult(t *testing.T) {
	in := `{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"half"}}}` + "\n"
	text, err := ParseStream(strings.NewReader(in), nil)
	if err != ErrNoResult || text != "half" {
		t.Fatalf("text=%q err=%v", text, err)
	}
}

func TestBuildInput(t *testing.T) {
	b, err := BuildInput([]byte{1, 2, 3}, "explain")
	if err != nil {
		t.Fatal(err)
	}
	if b[len(b)-1] != '\n' {
		t.Fatal("input must end with a newline")
	}
	var msg struct {
		Type    string
		Message struct {
			Role    string
			Content []struct {
				Type   string
				Text   string
				Source struct {
					MediaType string `json:"media_type"`
					Data      string
				}
			}
		}
	}
	if err := json.Unmarshal(b, &msg); err != nil {
		t.Fatal(err)
	}
	c := msg.Message.Content
	if msg.Type != "user" || len(c) != 2 || c[0].Type != "image" || c[1].Text != "explain" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if c[0].Source.MediaType != "image/png" || c[0].Source.Data != base64.StdEncoding.EncodeToString([]byte{1, 2, 3}) {
		t.Fatalf("bad image block: %+v", c[0])
	}
}

func TestArgs(t *testing.T) {
	c := &Client{Model: "sonnet", Extra: []string{"--foo"}}
	got := strings.Join(c.Args(), " ")
	for _, want := range []string{"-p", "--input-format stream-json", "--output-format stream-json", "--include-partial-messages", "--model sonnet", "--foo"} {
		if !strings.Contains(got, want) {
			t.Fatalf("args %q missing %q", got, want)
		}
	}
}

// TestAskWithFakeCLI runs the test binary itself as a fake `claude`.
func TestAskWithFakeCLI(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCREENTUTOR_FAKE_CLAUDE", "ok")
	c := &Client{Bin: exe}
	var got strings.Builder
	final, err := c.Ask(context.Background(), []byte("img"), func(s string) { got.WriteString(s) })
	if err != nil {
		t.Fatal(err)
	}
	if final != "C. 42" || got.String() != "C. 42" {
		t.Fatalf("final=%q streamed=%q", final, got.String())
	}
}

func TestAskFailingCLI(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCREENTUTOR_FAKE_CLAUDE", "fail")
	c := &Client{Bin: exe}
	_, err = c.Ask(context.Background(), []byte("img"), nil)
	if err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("err = %v, want stderr text", err)
	}
}

func TestAskMissingBinary(t *testing.T) {
	c := &Client{Bin: "/nonexistent/claude-binary"}
	if _, err := c.Ask(context.Background(), []byte("img"), nil); err == nil {
		t.Fatal("expected an error")
	}
}

// TestMain lets the test binary act as the claude CLI when
// SCREENTUTOR_FAKE_CLAUDE is set (see TestAskWithFakeCLI).
func TestMain(m *testing.M) {
	if mode := os.Getenv("SCREENTUTOR_FAKE_CLAUDE"); mode != "" {
		fakeClaude(mode)
	}
	os.Exit(m.Run())
}

func fakeClaude(mode string) {
	in, _ := io.ReadAll(os.Stdin)
	if !strings.Contains(string(in), `"type":"image"`) {
		fmt.Fprintln(os.Stderr, "no image in input")
		os.Exit(3)
	}
	if mode == "fail" {
		fmt.Fprintln(os.Stderr, "not logged in")
		os.Exit(1)
	}
	fmt.Println(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"C. "}}}`)
	fmt.Println(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"42"}}}`)
	fmt.Println(`{"type":"result","subtype":"success","result":"C. 42"}`)
	os.Exit(0)
}
