package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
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
}

func (a *App) GetQuiz(id int) (*Quiz, bool) {
	for i := range a.quizzes {
		if a.quizzes[i].ID == id {
			return &a.quizzes[i], true
		}
	}

	return nil, false
}

func HTTPServer() {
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

	mux.HandleFunc("GET /admin/ws", app.handleAdminWebSocket)

	log.Println("Server is listening on port 8080")
	log.Printf("Admin login code: %s", app.adminCode)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
