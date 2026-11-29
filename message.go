package main

type LobbyPlayersMessage struct {
	Type    string           `json:"type"`
	Players []PlayerIdentity `json:"players"`
}

type Signal struct {
	Type string `json:"type"`
}
