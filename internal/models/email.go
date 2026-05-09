package models

import "time"

type Email struct {
	ID       string    `json:"id"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Subject  string    `json:"subject"`
	Body     string    `json:"body"`
	BodyType string    `json:"body_type"`
	Date     time.Time `json:"date"`
}