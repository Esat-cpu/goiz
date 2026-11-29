package main

import "time"

type Question struct {
	ID            int
	Text          string
	Options       []string
	CorrectOption int
	Duration      time.Duration
}
