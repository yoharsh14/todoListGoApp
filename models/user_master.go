package models

type UserMaster struct { // size=40 (0x28), class=48 (0x30)
	ID       uint   `json:"id"`
	NAME     string `json:"name"`
	Password string `json:"Password"`
}
