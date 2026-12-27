package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/coder/websocket"
)

//go:embed ui/dist
var assets embed.FS

func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if typ != "application/json" {
		return errors.New("expected application/json")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid request")
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("unexpected extra data")
	}
	return nil
}
func (h *Hub) routes(password string) http.Handler {
	return h.routesForLogin(password, "")
}

func (h *Hub) routesForLogin(password, login string) http.Handler {
	mux := http.NewServeMux()
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	files, _ := fs.Sub(assets, "ui/dist")
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	status := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(h.snapshot())
	}
	mux.HandleFunc("GET /api/state", status)
	h.studioRoutes(mux)
	mux.HandleFunc("GET /api/natural", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(append([]naturalScene{}, naturalScenes...))
	})
	mux.HandleFunc("GET /api/ws", func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := c.CloseRead(r.Context())
		ticker := time.NewTicker(350 * time.Millisecond)
		defer ticker.Stop()
		prev := ""
		for {
			data, _ := json.Marshal(h.snapshot())
			if string(data) != prev {
				send, cancel := context.WithTimeout(ctx, 3*time.Second)
				err = c.Write(send, websocket.MessageText, data)
				cancel()
				if err != nil {
					return
				}
				prev = string(data)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})
	mux.HandleFunc("GET /api/live", h.serveLive)
	mux.HandleFunc("POST /api/{op}", func(w http.ResponseWriter, r *http.Request) {
		var err error
		switch r.PathValue("op") {
		case "control":
			var c Command
			if err = decode(w, r, &c); err == nil {
				err = h.apply(c)
			}
		case "play":
			var req struct {
				ID         string   `json:"id"`
				IDs        []string `json:"ids"`
				Transition *float64 `json:"transition"`
			}
			if err = decode(w, r, &req); err == nil {
				h.mu.Lock()
				s := h.items[req.ID]
				h.mu.Unlock()
				if s.Kind != "scene" {
					err = errors.New("unknown scene")
				} else {
					if req.Transition != nil {
						s.Transition = *req.Transition
					}
					err = h.apply(Command{req.IDs, s.Look})
				}
			}
		case "batch":
			var batch struct {
				Commands []Command `json:"commands"`
			}
			if err = decode(w, r, &batch); err == nil {
				err = h.batch(batch.Commands)
			}
		case "paint":
			var p Paint
			if err = decode(w, r, &p); err == nil {
				err = h.paint(p)
			}
		case "save", "create", "remove":
			var i Item
			if err = decode(w, r, &i); err == nil {
				err = h.store(i, r.PathValue("op") == "remove", r.PathValue("op") == "create")
			}
		case "undo":
			if err = decode(w, r, &struct{}{}); err == nil {
				err = h.undo()
			}
		case "scan":
			if err = decode(w, r, &struct{}{}); err == nil {
				h.scan()
			}
		case "identify":
			var req struct {
				ID string `json:"id"`
			}
			if err = decode(w, r, &req); err == nil {
				err = h.identify(req.ID)
			}
		case "wled":
			var req struct {
				IP   string `json:"ip"`
				Name string `json:"name"`
				Room string `json:"room"`
			}
			if err = decode(w, r, &req); err == nil {
				err = h.registerWLED(req.IP, req.Name, req.Room)
			}
		case "onboarding":
			var req struct {
				Complete bool `json:"complete"`
			}
			if err = decode(w, r, &req); err == nil {
				err = h.setOnboarding(req.Complete)
			}
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		status(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		w.Header().Set("Cache-Control", "no-store")
		if login != "" {
			// Serve strips incoming identity headers and supplies its own.
			// Only trust this proxy on an explicitly configured loopback listener.
			peer, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil || !net.ParseIP(peer).IsLoopback() ||
				len(r.Header.Values("Tailscale-User-Login")) != 1 ||
				r.Header.Get("Tailscale-User-Login") != login {
				http.Error(w, "Tailscale identity required", http.StatusForbidden)
				return
			}
		} else if password == "" {
			host, _, _ := net.SplitHostPort(r.Host)
			if host == "" {
				host = r.Host
			}
			if host != "localhost" && !net.ParseIP(host).IsLoopback() {
				http.Error(w, "local only", 403)
				return
			}
		} else {
			user, pass, ok := r.BasicAuth()
			if !ok || user != "dlight" || subtle.ConstantTimeCompare([]byte(pass), []byte(password)) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="DLight"`)
				http.Error(w, "sign in required", 401)
				return
			}
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, r.Host) || (u.Scheme != "http" && u.Scheme != "https") {
				http.Error(w, "invalid origin", 403)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		if err := runClient(context.Background(), os.Args[1:], os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Run dlight help for CLI and MCP commands. Server options:")
		flag.PrintDefaults()
	}
	demo := flag.Bool("demo", false, "simulate two lamps and disable all device and MQTT traffic")
	listen := flag.String("listen", "127.0.0.1:8738", "HTTP listen address (LAN requires DLIGHT_PASSWORD)")
	only := flag.String("only", "", "restrict discovery and commands to this Govee device ID")
	path := flag.String("db", "", "SQLite file (default is the user config directory)")
	wled := flag.String("wled", "", "comma-separated private WLED IPv4 addresses")
	catalog := flag.String("natural", "", "local H1630 catalog JSON for the six Natural scenes")
	keyFile := flag.String("scene-key-file", "", "opt in to Govee dynamic scenes for the H1630 specified by -only")
	sceneAction := flag.String("scene-action", "", "with -scene-key-file, list or play a named Natural mode and exit without starting a server")
	flag.Parse()
	if *sceneAction != "" && *keyFile == "" {
		log.Fatal("-scene-action needs -scene-key-file")
	}
	var cloud *sceneBridge
	if *keyFile != "" {
		if *demo || *catalog != "" || *only == "" {
			log.Fatal("use -scene-key-file only with -only, without -demo or -natural")
		}
		var err error
		cloud, err = newSceneBridge(*only, *keyFile)
		if err != nil {
			log.Fatal(err)
		}
		if *sceneAction == "" {
			naturalScenes = cloud.startup()
		} else {
			naturalScenes, err = cloud.lookup(naturalChoices())
			if err != nil {
				log.Fatal(err)
			}
			if *sceneAction == "list" {
				json.NewEncoder(os.Stdout).Encode(naturalScenes)
				return
			}
			if err = cloud.play(Light{ID: *only, Model: "H1630"}, *sceneAction); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	if *catalog != "" {
		loaded, err := loadNatural(*catalog)
		if err != nil {
			log.Fatal(err)
		}
		naturalScenes = loaded
	}
	password := os.Getenv("DLIGHT_PASSWORD")
	login, serve := os.LookupEnv("DLIGHT_TAILSCALE_LOGIN")
	host, _, err := net.SplitHostPort(*listen)
	if err != nil {
		log.Fatal(err)
	}
	if serve && (strings.TrimSpace(login) == "" || password != "" || !net.ParseIP(host).IsLoopback()) {
		log.Fatal("Tailscale Serve requires a login, a loopback listener and no DLIGHT_PASSWORD")
	}
	if !net.ParseIP(host).IsLoopback() && len(password) < 12 {
		log.Fatal("Set DLIGHT_PASSWORD (at least 12 characters) before enabling LAN access. Use TLS on shared networks.")
	}
	if *path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(dir, "DLight")
		if err = os.MkdirAll(dir, 0700); err != nil {
			log.Fatal(err)
		}
		db := "lights.db"
		if *demo {
			db = "demo.db"
		}
		*path = filepath.Join(dir, db)
	}
	h, err := openHub(*path, *demo, *only)
	if err != nil {
		log.Fatal(err)
	}
	if !*demo {
		h.sceneAPI = cloud
		h.names = localNames()
		if *only == "" {
			h.loadWLED()
			if *wled != "" {
				for _, ip := range strings.Split(*wled, ",") {
					if err = h.addWLED(strings.TrimSpace(ip)); err != nil {
						log.Fatal(err)
					}
				}
			}
		}
		h.conn, err = net.ListenUDP("udp4", &net.UDPAddr{Port: 4002})
		if err != nil {
			log.Fatalf("Govee UDP 4002 unavailable. Close other lamp controllers or use -demo. %v", err)
		}
	}
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go h.run(ctx.Done())
	mqttDone := make(chan struct{})
	if broker := os.Getenv("DLIGHT_MQTT"); broker != "" && !*demo {
		go func() { defer close(mqttDone); h.connectMQTT(broker, ctx.Done()) }()
	} else {
		close(mqttDone)
	}
	srv := &http.Server{Handler: h.routesForLogin(password, login), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	log.Printf("DLight at http://%s   simulator=%v   database=%s", listener.Addr(), *demo, *path)
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Print(err)
			cancel()
		}
	}()
	<-ctx.Done()
	stop, finish := context.WithTimeout(context.Background(), 8*time.Second)
	defer finish()
	srv.Shutdown(stop)
	h.shutdown()
	<-mqttDone
}
