package models

import "time"

type User struct {
	ID        string    `json:"id"` // atau string jika Anda menggunakan UUID
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
}
