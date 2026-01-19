package models

type Task struct {
	ID          uint   `json:"id"`
	NAME        string `json:"name"`
	DESCRIPTION string `json:"description"`
	STATUS      string `json:"status"`
}
