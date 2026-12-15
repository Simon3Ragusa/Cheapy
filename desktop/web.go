//go:build web

// Server version: the same app, opened in the browser at http://localhost:<port>.
// It uses neither Wails nor cgo, so it can be built for Mac from Windows too:
//
//	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags web -o Cheapy-server .
//
// It listens only on 127.0.0.1: the other computers of the network cannot reach it.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"reflect"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"Cheapy/app"
	"Cheapy/i18n"
)

//go:embed all:frontend/dist
var assets embed.FS

// header required on the calls: a page of another site cannot add it without the CORS permission
// (which we never give), so it cannot use the app on your behalf.
const header = "X-Cheapy"

func main() {
	var port int
	var noOpen, restart bool
	flag.IntVar(&port, "port", 34560, "port of the server (only on this computer)")
	flag.BoolVar(&noOpen, "no-open", false, "do not open the browser at start")
	flag.BoolVar(&restart, "restart", false, "restart after an update: wait for the old copy to release the port")
	// the names used by the first (Italian) releases, which also pass them when they update themselves
	flag.IntVar(&port, "porta", 34560, "same as -port")
	flag.BoolVar(&noOpen, "non-aprire", false, "same as -no-open")
	flag.BoolVar(&restart, "riavvio", false, "same as -restart")
	flag.Parse()
	app.Mode = "browser"
	address := fmt.Sprintf("http://localhost:%d", port)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	for i := 0; err != nil && restart && i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	}
	if restart {
		noOpen = true // the page is already open and reloads by itself
	}
	if err != nil {
		// already running (e.g. double click on the shortcut): just open the browser
		if alreadyRunning(address) {
			fmt.Println(i18n.T("web.already_open"), address)
			openBrowser(address)
			return
		}
		fmt.Fprintln(os.Stderr, i18n.T("web.cannot_start"), err)
		os.Exit(1)
	}

	ev := &events{subscribers: map[chan []byte]bool{}}
	a := app.New(ev)
	app.Start(a)
	if err := app.StartError(a); errors.Is(err, app.ErrAlreadyOpen) {
		ln.Close()
		fmt.Fprintf(os.Stderr, "\n%s.\n", err)
		os.Exit(1)
	}

	pages, _ := fs.Sub(assets, "frontend/dist")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(pages))
	mux.HandleFunc("GET /api/events", ev.serve)
	mux.HandleFunc("POST /api/{method}", call(a))
	srv := &http.Server{Handler: protected(mux, port), ReadHeaderTimeout: 10 * time.Second}

	// closing the Terminal window (SIGHUP) or with Ctrl+C Telegram is closed properly too
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-stop
		app.Close(a)
		os.Exit(0)
	}()

	fmt.Printf("\n%s %s\n", i18n.T("web.open_at"), address)
	fmt.Println(i18n.T("web.keep_open"))
	if !noOpen {
		go openBrowser(address)
	}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// protected accepts only requests addressed to localhost (against DNS rebinding) and, for the calls,
// only from the page of the app itself.
func protected(h http.Handler, port int) http.Handler {
	host := map[string]bool{fmt.Sprintf("localhost:%d", port): true, fmt.Sprintf("127.0.0.1:%d", port): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !host[r.Host] {
			http.Error(w, "host not allowed", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && !host[strings.TrimPrefix(o, "http://")] {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get(header) != "1" {
			http.Error(w, "request not allowed", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		h.ServeHTTP(w, r)
	})
}

// call runs an exported method of app.App: body = JSON array of the arguments,
// answer = {"result": ...} or {"error": "..."}.
func call(a *app.App) http.HandlerFunc {
	v := reflect.ValueOf(a)
	errorType := reflect.TypeFor[error]()
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		reply := func(status int, body any) {
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(body)
		}
		name := r.PathValue("method")
		m := v.MethodByName(name)
		if !m.IsValid() {
			reply(http.StatusNotFound, map[string]string{"error": i18n.T("web.unknown_action")})
			return
		}
		var raw []json.RawMessage
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err == nil && len(body) > 0 {
			err = json.Unmarshal(body, &raw)
		}
		t := m.Type()
		if err != nil || len(raw) != t.NumIn() {
			reply(http.StatusBadRequest, map[string]string{"error": i18n.T("web.bad_arguments")})
			return
		}
		args := make([]reflect.Value, t.NumIn())
		for i := range args {
			p := reflect.New(t.In(i))
			if err := json.Unmarshal(raw[i], p.Interface()); err != nil {
				reply(http.StatusBadRequest, map[string]string{"error": i18n.T("web.bad_argument", err.Error())})
				return
			}
			args[i] = p.Elem()
		}
		defer func() {
			if p := recover(); p != nil {
				reply(http.StatusInternalServerError, map[string]string{"error": i18n.T("web.internal", fmt.Sprint(p))})
			}
		}()
		out := m.Call(args)
		if n := len(out); n > 0 && t.Out(n-1) == errorType {
			if e := out[n-1]; !e.IsNil() {
				reply(http.StatusOK, map[string]string{"error": e.Interface().(error).Error()})
				return
			}
			out = out[:n-1]
		}
		var res any
		if len(out) > 0 {
			res = out[0].Interface()
		}
		answer := map[string]any{"result": res}
		if name == "Info" {
			// a page of the first (Italian) releases still open during an update waits for this
			// to see the new version and reload itself
			answer["risultato"] = map[string]string{"versione": app.Version}
		}
		reply(http.StatusOK, answer)
	}
}

// events implements app.UI for the browser: the events reach the page with Server-Sent Events.
type events struct {
	mu          sync.Mutex
	subscribers map[chan []byte]bool
}

func (e *events) ChooseFolder(string, string) (string, error) { return "", app.ErrNotAvailable }

func (e *events) Quit() { os.Exit(0) }

func (e *events) Emit(event string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	msg := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, b))
	e.mu.Lock()
	defer e.mu.Unlock()
	for c := range e.subscribers {
		select {
		case c <- msg:
		default: // slow or closed page: skipped
		}
	}
}

func (e *events) serve(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	c := make(chan []byte, 8)
	e.mu.Lock()
	e.subscribers[c] = true
	e.mu.Unlock()
	defer func() { e.mu.Lock(); delete(e.subscribers, c); e.mu.Unlock() }()
	fmt.Fprint(w, ": connected\n\n")
	fl.Flush()
	beat := time.NewTicker(30 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-c:
			w.Write(msg)
			fl.Flush()
		case <-beat.C:
			fmt.Fprint(w, ": .\n\n")
			fl.Flush()
		}
	}
}

func alreadyRunning(address string) bool {
	cl := http.Client{Timeout: 2 * time.Second}
	r, err := cl.Get(address + "/")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == http.StatusOK
}

func openBrowser(url string) {
	time.Sleep(300 * time.Millisecond)
	switch goruntime.GOOS {
	case "darwin":
		exec.Command("open", url).Start()
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}
