package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const helpText = `
  mdv — pretty Markdown viewer

  Usage:
    mdv <file.md>            open file in the browser (live-reloads on save)
    mdv <file.md> --no-open  start the server without opening the browser
    mdv <file.md> --port N   use a specific port (default: first free from 5173)

  The page auto-refreshes whenever you save the file. Ctrl+C to stop.
`

// --- SSE clients for live reload ---

type sseHub struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func newSSEHub() *sseHub {
	return &sseHub{clients: make(map[chan struct{}]struct{})}
}

func (h *sseHub) add() chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *sseHub) remove(ch chan struct{}) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *sseHub) notify() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- struct{}{}:
		default: // client already has a pending reload
		}
	}
}

func main() {
	args := os.Args[1:]

	var fileArg string
	noOpen := false
	port := 5173
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--help" || a == "-h":
			fmt.Print(helpText)
			os.Exit(0)
		case a == "--no-open":
			noOpen = true
		case a == "--port":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil {
					port = n
				}
				i++
			}
		case !strings.HasPrefix(a, "-") && fileArg == "":
			fileArg = a
		}
	}

	if fileArg == "" {
		fmt.Print(helpText)
		os.Exit(1)
	}

	filePath, err := filepath.Abs(fileArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mdv: %v\n", err)
		os.Exit(1)
	}
	if info, err := os.Stat(filePath); err != nil || info.IsDir() {
		fmt.Fprintf(os.Stderr, "mdv: file not found: %s\n", filePath)
		os.Exit(1)
	}

	fileDir := filepath.Dir(filePath)
	fileName := filepath.Base(filePath)

	hub := newSSEHub()

	// Watch the file for changes (polling is simple and editor-agnostic —
	// it survives the rename/replace dance most editors do on save).
	go func() {
		var lastMod time.Time
		var lastSize int64
		if info, err := os.Stat(filePath); err == nil {
			lastMod, lastSize = info.ModTime(), info.Size()
		}
		for range time.Tick(150 * time.Millisecond) {
			info, err := os.Stat(filePath)
			if err != nil {
				continue
			}
			if !info.ModTime().Equal(lastMod) || info.Size() != lastSize {
				lastMod, lastSize = info.ModTime(), info.Size()
				hub.notify()
			}
		}
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			markdown, err := os.ReadFile(filePath)
			if err != nil {
				http.Error(w, fmt.Sprintf("Could not read %s: %v", filePath, err), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(renderPage(markdown, fileName)))
			return
		}

		// Serve relative assets (images referenced from the markdown), safely
		// confined to the markdown file's directory.
		assetPath := filepath.Clean(filepath.Join(fileDir, r.URL.Path))
		if strings.HasPrefix(assetPath, fileDir+string(os.PathSeparator)) {
			if info, err := os.Stat(assetPath); err == nil && info.Mode().IsRegular() {
				http.ServeFile(w, r, assetPath)
				return
			}
		}

		http.NotFound(w, r)
	})

	mux.HandleFunc("/__events", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		fmt.Fprint(w, ": connected\n\n")
		flusher.Flush()

		ch := hub.add()
		defer hub.remove(ch)
		for {
			select {
			case <-r.Context().Done():
				return
			case <-ch:
				fmt.Fprint(w, "data: reload\n\n")
				flusher.Flush()
			}
		}
	})

	// Find a free port starting from the preferred one.
	var ln net.Listener
	for i := 0; i < 50; i++ {
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			break
		}
		port++
	}
	if ln == nil {
		fmt.Fprintf(os.Stderr, "mdv: could not start server: %v\n", err)
		os.Exit(1)
	}

	addr := fmt.Sprintf("http://localhost:%d", port)
	fmt.Printf("\n  mdv  %s\n", fileName)
	fmt.Printf("  →    %s\n", addr)
	fmt.Printf("  live-reload on save · Ctrl+C to stop\n\n")

	if !noOpen {
		openBrowser(addr)
	}

	if err := http.Serve(ln, mux); err != nil {
		fmt.Fprintf(os.Stderr, "mdv: server error: %v\n", err)
		os.Exit(1)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
