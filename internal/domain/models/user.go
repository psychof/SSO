package models

type User struct {
	ID           int
	Email        string
	Login        string
	UserName     string
	PasswordHash string
}
