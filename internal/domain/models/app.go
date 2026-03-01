package models

type App struct {
	ID     int64
	Name   string
	Secret []byte // для валидации токена и для подписи
}
