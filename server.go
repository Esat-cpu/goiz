package main

import (
	"html/template"
	"log"
	"net/http"
	"sync"
)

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
	app := &App{
		Room:         NewRoom("1"),
		Sessions:     make(map[string]Session),
		adminCode:    randHex(adminCodeBytes),
		adminSession: randHex(sessionIDBytes),
		quizzes:      defaultQuizzes(),
	}

	tmpl, err := template.ParseFiles("web/player.html")
	if err != nil {
		log.Fatal(err)
	}
	app.templates = tmpl

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", app.handleIndex)
	mux.HandleFunc("POST /join", app.handleJoin)
	mux.HandleFunc("GET /play", app.handlePlay)

	mux.HandleFunc("GET /ws", app.handleWebSocket)

	mux.Handle("/css/",
		http.StripPrefix("/css/", http.FileServer(http.Dir("web/css"))))
	mux.Handle("/js/",
		http.StripPrefix("/js/", http.FileServer(http.Dir("web/js"))))

	mux.HandleFunc("POST /admin/login", app.handleAdminLogin)
	mux.HandleFunc("GET /admin", app.handleAdmin)
	mux.HandleFunc("GET /admin/quizzes", app.handleQuizzes)

	mux.HandleFunc("GET /admin/ws", app.handleAdminWebSocket)

	log.Println("Server is listening on port 8080")
	log.Printf("Admin login code: %s", app.adminCode)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
