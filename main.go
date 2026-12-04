// Command screentutor sends screenshots of practice questions to Claude Code
// and shows the explained answers live on a web page that any device on the
// local network can open.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"
	"golang.design/x/hotkey/mainthread"

	"github.com/ryczek02/screentutor/internal/capture"
	"github.com/ryczek02/screentutor/internal/claude"
	"github.com/ryczek02/screentutor/internal/hotkeys"
	"github.com/ryczek02/screentutor/internal/hub"
	"github.com/ryczek02/screentutor/internal/netinfo"
	"github.com/ryczek02/screentutor/internal/web"
)

var version = "dev"

type config struct {
	port       int
	model      string
	prompt     string
	promptFile string
	claudeBin  string
	saveDir    string
	image      string
	noToken    bool
	noHotkeys  bool
	open       bool
	qr         bool
	showVer    bool
}

func main() {
	var cfg config
	flag.IntVar(&cfg.port, "port", 8765, "port for the live page")
	flag.StringVar(&cfg.model, "model", "", "Claude model alias or id passed to claude --model (e.g. sonnet, haiku)")
	flag.StringVar(&cfg.prompt, "prompt", "", "instruction sent with each screenshot (default: explain the answer)")
	flag.StringVar(&cfg.promptFile, "prompt-file", "", "read the instruction from this file")
	flag.StringVar(&cfg.claudeBin, "claude", "claude", "path to the Claude Code CLI")
	flag.StringVar(&cfg.saveDir, "save", "", "also save each screenshot and answer to this folder")
	flag.StringVar(&cfg.image, "image", "", "send this PNG once at startup (useful for testing without shortcuts)")
	flag.BoolVar(&cfg.noToken, "no-token", false, "serve the page without an access token")
	flag.BoolVar(&cfg.noHotkeys, "no-hotkeys", false, "do not register global shortcuts")
	flag.BoolVar(&cfg.open, "open", true, "open the live page in the default browser")
	flag.BoolVar(&cfg.qr, "qr", true, "print a QR code of the LAN address")
	flag.BoolVar(&cfg.showVer, "version", false, "print the version and exit")
	flag.Parse()

	if cfg.showVer {
		fmt.Println("screentutor", version)
		return
	}
	// macOS delivers hotkey events only on the main thread.
	mainthread.Init(func() {
		if err := run(cfg); err != nil {
			log.Fatal(err)
		}
	})
}

func run(cfg config) error {
	log.SetFlags(log.Ltime)

	prompt := cfg.prompt
	if cfg.promptFile != "" {
		b, err := os.ReadFile(cfg.promptFile)
		if err != nil {
			return err
		}
		prompt = string(b)
	}
	if _, err := exec.LookPath(cfg.claudeBin); err != nil {
		return fmt.Errorf("Claude Code CLI not found (%q). Install it and log in with `claude` first", cfg.claudeBin)
	}
	workDir, err := os.MkdirTemp("", "screentutor-claude-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workDir)
	if cfg.saveDir != "" {
		if err := os.MkdirAll(cfg.saveDir, 0o755); err != nil {
			return err
		}
	}

	h := hub.New(100)
	token := ""
	if !cfg.noToken {
		token = web.NewToken()
	}
	app := &app{
		hub:     h,
		client:  &claude.Client{Bin: cfg.claudeBin, Model: cfg.model, Prompt: prompt, Dir: workDir},
		saveDir: cfg.saveDir,
	}

	ln, err := net.Listen("tcp", ":"+strconv.Itoa(cfg.port))
	if err != nil {
		return fmt.Errorf("listen on port %d: %w (try -port)", cfg.port, err)
	}
	srv := &http.Server{Handler: web.New(h, token), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	local := netinfo.URL("localhost", cfg.port, token)
	fmt.Printf("\nscreentutor %s\n\n  On this computer: %s\n", version, local)
	ips := netinfo.LANIPs()
	for _, ip := range ips {
		fmt.Printf("  On your phone:    %s\n", netinfo.URL(ip, cfg.port, token))
	}
	if len(ips) > 0 && cfg.qr {
		fmt.Println()
		qrterminal.GenerateHalfBlock(netinfo.URL(ips[0], cfg.port, token), qrterminal.L, os.Stdout)
	}
	if cfg.open {
		openBrowser(local)
	}

	stop := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(stop) }()

	if cfg.image != "" {
		b, err := os.ReadFile(cfg.image)
		if err != nil {
			return err
		}
		go app.ask("file", b)
	}

	if cfg.noHotkeys {
		fmt.Println("\nShortcuts disabled. Press Ctrl+C to quit.")
		<-stop
	} else {
		bindings := hotkeys.Default()
		fmt.Printf("\n  %s  full screen\n  %s  one window", bindings[0].Label, bindings[1].Label)
		if runtime.GOOS == "windows" {
			fmt.Print(" (the window that has focus)")
		} else {
			fmt.Print(" (click the window you want)")
		}
		fmt.Print("\n  Ctrl+C  quit\n\n")
		if err := hotkeys.Listen(bindings, app.onHotkey, stop); err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

type app struct {
	hub       *hub.Hub
	client    *claude.Client
	saveDir   string
	capturing atomic.Bool
}

// onHotkey runs a capture in the background so the hotkey loop stays free.
// Presses during an ongoing capture are ignored.
func (a *app) onHotkey(name string) {
	if !a.capturing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer a.capturing.Store(false)
		mode := capture.Full
		if name == "window" {
			mode = capture.Window
		}
		log.Printf("capturing (%s)…", mode)
		png, err := capture.Take(mode)
		if errors.Is(err, capture.ErrCancelled) {
			log.Print("capture cancelled")
			return
		}
		if err != nil {
			log.Printf("capture failed: %v", err)
			return
		}
		go a.ask(string(mode), png)
	}()
}

// ask sends a screenshot to Claude and streams the answer into the hub.
func (a *app) ask(mode string, png []byte) {
	id := a.hub.Add(mode, png)
	start := time.Now()
	log.Printf("#%d sent to Claude (%d KB)", id, len(png)/1024)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	final, err := a.client.Ask(ctx, png, func(d string) { a.hub.Append(id, d) })
	a.hub.Finish(id, final, err)
	if err != nil {
		log.Printf("#%d error: %v", id, err)
	} else {
		log.Printf("#%d answered in %.1fs", id, time.Since(start).Seconds())
	}
	if a.saveDir != "" {
		base := filepath.Join(a.saveDir, time.Now().Format("20060102-150405")+"-"+strconv.Itoa(id))
		_ = os.WriteFile(base+".png", png, 0o644)
		_ = os.WriteFile(base+".md", []byte(final+"\n"), 0o644)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
