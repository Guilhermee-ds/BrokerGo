package models

type Job struct {
	ID       string `json:"id"`
	Task     string `json:"task"`
	Data     string `json:"data"`
	Priority string `json:"priority,omitempty"`
}
