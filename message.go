package main

// Common types

type Signal struct {
	Type string `json:"type"`
}

type LeaderboardEntry struct {
	PlayerIdentity
	Score  int  `json:"score"`
	Online bool `json:"online"`
}

// Client -> Server (Admin)

type StartGameMessage struct {
	Signal     // "start_game"
	QuizID int `json:"quiz_id"`
}

type ShowLeaderboardMessage Signal // "show_leaderboard"
type NextMessage Signal            // "next"
type ResetGameMessage Signal       // "reset_game"
type EndGameMessage Signal         // "end_game"

// Client -> Server (Player)

type AnswerMessage struct {
	Signal          // "answer"
	QuestionID int  `json:"question_id"`
	Option     *int `json:"option"`
}

// Server -> Client (All)

type LobbyPlayersMessage struct {
	Signal                   // "lobby_players"
	Players []PlayerIdentity `json:"players"`
}

type ReadyMessage struct {
	Signal           // "ready"
	ServerTime int64 `json:"server_time"`
	Deadline   int64 `json:"deadline"`
}

type QuestionMessage struct {
	Signal                  // "question"
	ID             int      `json:"id"`
	Text           string   `json:"text"`
	Options        []string `json:"options"`
	ServerTime     int64    `json:"server_time"`
	Deadline       int64    `json:"deadline"`
	SelectedOption *int     `json:"selected_option,omitempty"`
}

type LeaderboardMessage struct {
	Signal                     // "leaderboard"
	Players []LeaderboardEntry `json:"players"`
}

type GameFinishedMessage LeaderboardMessage // "game_finished"

// Server -> Client (Admin)

type QuestionResultMessage struct {
	Signal                 // "question_result"
	QuestionID    int      `json:"question_id"`
	Text          string   `json:"text"`
	Options       []string `json:"options"`
	CorrectOption int      `json:"correct_option"`
	Distribution  []int    `json:"distribution"`
}

// Server -> Client (Player)

type AnswerAckMessage struct {
	Signal          // "answer_ack"
	QuestionID int  `json:"question_id"`
	Accepted   bool `json:"accepted"`
}

type PlayerResultMessage struct {
	QuestionResultMessage      // "question_result"
	SelectedOption        *int `json:"selected_option"`
	Correct               bool `json:"correct"`
	GainedScore           int  `json:"gained_score"`
	TotalScore            int  `json:"total_score"`
}
