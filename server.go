package main

import (
	"embed"
	"flag"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

//go:embed web
var webFS embed.FS

type App struct {
	Room *Room

	Sessions  map[string]Session
	sessionMu sync.Mutex

	templates *template.Template

	adminCode    string
	adminSession string

	quizzes []Quiz

	port         int
	configuredIP string
}

func (a *App) GetQuiz(id int) (*Quiz, bool) {
	for i := range a.quizzes {
		if a.quizzes[i].ID == id {
			return &a.quizzes[i], true
		}
	}

	return nil, false
}

func parseServerConfig(args []string) (addr string, port int, configuredIP string) {
	defaultAddr := ":8080"
	if envPort := strings.TrimSpace(os.Getenv("PORT")); envPort != "" {
		if _, err := strconv.Atoi(envPort); err == nil {
			defaultAddr = ":" + envPort
		} else {
			defaultAddr = envPort
		}
	}

	defaultIP := strings.TrimSpace(os.Getenv("QUIZ_IP"))

	fs := flag.NewFlagSet("ready-go", flag.ContinueOnError)
	addrFlag := fs.String("addr", defaultAddr, "HTTP listen address (e.g. :8080)")
	ipFlag := fs.String("ip", defaultIP, "Local IPv4 address to advertise in the join QR code")
	_ = fs.Parse(args)

	addr = strings.TrimSpace(*addrFlag)
	if addr == "" {
		addr = ":8080"
	}

	port = 8080
	if _, portStr, err := net.SplitHostPort(addr); err == nil {
		if p, err := strconv.Atoi(portStr); err == nil && p > 0 {
			port = p
		}
	}

	configuredIP = strings.TrimSpace(*ipFlag)
	if configuredIP != "" {
		if ip4, ok := parseValidLocalIPv4(configuredIP); ok {
			configuredIP = ip4.String()
		} else {
			log.Printf("Warning: ignoring invalid or non-local IP override %q", configuredIP)
			configuredIP = ""
		}
	}

	return addr, port, configuredIP
}

func HTTPServer() {
	addr, port, configuredIP := parseServerConfig(os.Args[1:])

	frontendFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}

	fileServer := http.FileServerFS(frontendFS)

	app := &App{
		Room:         NewRoom("1"),
		Sessions:     make(map[string]Session),
		adminCode:    randHex(adminCodeBytes),
		adminSession: randHex(sessionIDBytes),
		quizzes:      defaultQuizzes(),
		port:         port,
		configuredIP: configuredIP,
	}

	tmpl, err := template.ParseFS(webFS, "web/player.html")
	if err != nil {
		log.Fatal(err)
	}
	app.templates = tmpl

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", app.handleIndex)
	mux.HandleFunc("POST /join", app.handleJoin)
	mux.HandleFunc("GET /play", app.handlePlay)

	mux.HandleFunc("GET /ws", app.handleWebSocket)

	mux.Handle("/css/", fileServer)
	mux.Handle("/js/", fileServer)

	mux.HandleFunc("POST /admin/login", app.handleAdminLogin)
	mux.HandleFunc("GET /admin", app.handleAdmin)
	mux.HandleFunc("GET /admin/quizzes", app.handleQuizzes)
	mux.HandleFunc("GET /admin/network", app.handleAdminNetwork)
	mux.HandleFunc("GET /admin/qr", app.handleAdminQR)

	mux.HandleFunc("GET /admin/ws", app.handleAdminWebSocket)

	netInfo := app.NetworkInfo()
	log.Printf("Server is listening on %s", addr)
	if netInfo.Selected != nil {
		log.Printf("Player join URL: %s (%s)", netInfo.Selected.URL, netInfo.Selected.Interface)
	}
	log.Printf("Admin login code: %s", app.adminCode)
	log.Fatal(http.ListenAndServe(addr, mux))
}
