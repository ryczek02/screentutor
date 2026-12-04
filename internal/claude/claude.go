// Package claude sends a screenshot to Claude Code running in headless mode
// (`claude -p`) and streams the answer back as it is written.
package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// DefaultPrompt asks for an explained answer, which is what the tool is for:
// checking practice questions and learning why an answer is right.
const DefaultPrompt = `The screenshot shows a practice question I am studying.
1. Give the correct answer on the first line (for multiple choice, the letter and the option text).
2. Explain in 2-4 sentences why it is correct.
3. Say in one sentence each why the other options are wrong.
Answer in the language of the question. Be concise.`

// Client runs the claude CLI.
type Client struct {
	Bin    string   // path to the claude executable
	Model  string   // optional --model value
	Prompt string   // instruction sent with every screenshot
	Dir    string   // working directory for the claude process
	Extra  []string // extra CLI arguments
}

// Args returns the command-line arguments passed to the claude CLI.
func (c *Client) Args() []string {
	args := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--include-partial-messages",
		"--strict-mcp-config",
	}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	return append(args, c.Extra...)
}

// BuildInput returns the stream-json user message carrying the image and prompt.
func BuildInput(png []byte, prompt string) ([]byte, error) {
	msg := map[string]any{
		"type": "user",
		"message": map[string]any{
			"role": "user",
			"content": []any{
				map[string]any{
					"type": "image",
					"source": map[string]any{
						"type":       "base64",
						"media_type": "image/png",
						"data":       base64.StdEncoding.EncodeToString(png),
					},
				},
				map[string]any{"type": "text", "text": prompt},
			},
		},
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Ask sends png to Claude. onDelta receives text as it streams in.
// It returns the final answer text.
func (c *Client) Ask(ctx context.Context, png []byte, onDelta func(string)) (string, error) {
	prompt := c.Prompt
	if prompt == "" {
		prompt = DefaultPrompt
	}
	input, err := BuildInput(png, prompt)
	if err != nil {
		return "", err
	}
	bin := c.Bin
	if bin == "" {
		bin = "claude"
	}
	cmd := exec.CommandContext(ctx, bin, c.Args()...)
	cmd.Dir = c.Dir
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start %s: %w", bin, err)
	}
	final, parseErr := ParseStream(stdout, onDelta)
	_, _ = io.Copy(io.Discard, stdout)
	waitErr := cmd.Wait()
	if waitErr != nil && (parseErr == nil || errors.Is(parseErr, ErrNoResult)) {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return final, fmt.Errorf("claude exited: %s", msg)
	}
	return final, parseErr
}

// streamLine covers the parts of Claude Code's stream-json output we use.
type streamLine struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
	Event   struct {
		Type  string `json:"type"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
}

// ErrNoResult is returned when the stream ends without a result line.
var ErrNoResult = errors.New("claude: stream ended without a result")

// ParseStream reads stream-json lines, calls onDelta for every text delta and
// returns the text of the final result line.
func ParseStream(r io.Reader, onDelta func(string)) (string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	var streamed strings.Builder
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var l streamLine
		if err := json.Unmarshal(line, &l); err != nil {
			continue
		}
		switch l.Type {
		case "stream_event":
			if l.Event.Type == "content_block_delta" && l.Event.Delta.Type == "text_delta" && l.Event.Delta.Text != "" {
				streamed.WriteString(l.Event.Delta.Text)
				if onDelta != nil {
					onDelta(l.Event.Delta.Text)
				}
			}
		case "result":
			if l.IsError || (l.Subtype != "" && l.Subtype != "success") {
				msg := l.Result
				if msg == "" {
					msg = l.Subtype
				}
				return streamed.String(), fmt.Errorf("claude: %s", msg)
			}
			if l.Result == "" {
				return streamed.String(), nil
			}
			return l.Result, nil
		}
	}
	if err := sc.Err(); err != nil {
		return streamed.String(), err
	}
	return streamed.String(), ErrNoResult
}
