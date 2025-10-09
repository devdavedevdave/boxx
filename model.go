package main

import "time"

// ==========================
// SESSION
// ==========================

type session struct {
	date            string
	interval_length int
	intended_time   float32
	actual_time     float32
	completion_rate float32
}

const INTERVAL_LENGTH = 10

func NewSession(intended_time float32) *session {
	current_time := time.Now()

	s := session{date: current_time.Format(time.DateTime), interval_length: INTERVAL_LENGTH, intended_time: intended_time}
	return &s
}
