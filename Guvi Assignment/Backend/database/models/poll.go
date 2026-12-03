package models

import "time"

type Poll struct {
	ID        string       `json:"id" bson:"id,omitempty"`
	Question  string       `json:"question" bson:"question"`
	Options   []PollOption `json:"options" bson:"options"`
	CreatedAt time.Time    `json:"created_at" bson:"created_at"`
}

type PollOption struct {
	ID    string `json:"id" bson:"id"`
	Text  string `json:"text" bson:"text"`
	Votes int    `json:"votes" bson:"votes"`
}
