package main

type Signal struct {
	Type string `json:"type"`
}

type LobbyPlayersMessage struct {
	Signal
	Players []PlayerIdentity `json:"players"`
}

type StartGameMessage struct {
	Signal
	QuizID int `json:"quiz_id"`
}
