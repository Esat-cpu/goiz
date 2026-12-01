package main

type Signal struct {
	Type string `json:"type"`
}

type LobbyPlayersMessage struct {
	Signal                   // "lobby_players"
	Players []PlayerIdentity `json:"players"`
}

type StartGameMessage struct {
	Signal     // "start_game"
	QuizID int `json:"quiz_id"`
}

type ReadyMessage struct {
	Signal         // "ready"
	Deadline int64 `json:"deadline"`
}

type QuestionMessage struct {
	Signal            // "question"
	ID       int      `json:"id"`
	Text     string   `json:"text"`
	Options  []string `json:"options"`
	Deadline int64    `json:"deadline"`
}

type AnswerMessage struct {
	Signal          // "answer"
	QuestionID int  `json:"question_id"`
	Option     *int `json:"option"`
}

type AnswerAckMessage struct {
	Signal          // "answer_ack"
	QuestionID int  `json:"question_id"`
	Accepted   bool `json:"accepted"`
}

type QuestionResultMessage struct {
	Signal              // "question_result"
	QuestionID    int   `json:"question_id"`
	CorrectOption int   `json:"correct_option"`
	Distribution  []int `json:"distribution"`
}

type PlayerResultMessage struct {
	QuestionResultMessage
	SelectedOption *int `json:"selected_option"`
	Correct        bool `json:"correct"`
	GainedScore    int  `json:"gained_score"`
	TotalScore     int  `json:"total_score"`
}

type LeaderboardEntry struct {
	PlayerIdentity
	Score  int  `json:"score"`
	Online bool `json:"online"`
}

type LeaderboardMessage struct {
	Signal                     // "leaderboard"
	Players []LeaderboardEntry `json:"players"`
}

type ShowLeaderboardMessage Signal // "show_leaderboard"
type NextMessage Signal            // "next"

type GameFinishedMessage LeaderboardMessage // "game_finished"

type ResetGameMessage Signal // "reset_game"
