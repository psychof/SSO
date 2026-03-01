package models

import "time"

type User struct {
	ID           int64
	Email        string
	Login        string
	UserName     string
	PasswordHash string
}

type Session struct {
	UserId        int64
	AppId         int64
	Created_at    time.Time
	Eexpires_at   time.Time
	Refresh_Token string
	//ip
	// fingerpring
	//userAgent
}
