package main

import "time"

type Game struct {
	quiz             *Quiz
	started          bool
	currQuestion     int
	questionOpen     bool
	questionDeadline time.Time
	readyDeadline    time.Time
	answers          map[string]Answer // keyed by player id
}

type Answer struct {
	Option     int
	ReceivedAt time.Time
}
