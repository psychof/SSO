package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/psychof/SSO/internal/domain/models"
	jwt "github.com/psychof/SSO/internal/lib/JWT"
	"github.com/psychof/SSO/internal/lib/logger/sl"

	"github.com/psychof/SSO/internal/storage"

	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
	log              *slog.Logger
	UserSaver        UserSaver
	UserProvider     UserProvider
	AppSaver         AppSaver
	AppProvider      AppProvider
	SassionSaver     SassionSaver
	AccesToken_Ttl   time.Duration
	RefreshToken_ttl time.Duration
}

type UserSaver interface {
	SaveUser(ctx context.Context, email string, login string, userName string, passHash []byte) (uid int64, err error)
}

type UserProvider interface {
	User(ctx context.Context, email string) (models.User, error)
	CheckSesion(ctx context.Context, refreshToken string, userId int64, app_id int64) (models.Session, error)
	LogOutUser(ctx context.Context, refreshToken string) (bool, error)
}

type AppSaver interface {
	SaveApp(ctx context.Context, app_name string, app_secret []byte) (int64, error)
}

type AppProvider interface {
	App(ctx context.Context, appID int64) (models.App, error)
}

type SassionSaver interface {
	SaveSession(ctx context.Context, userId int64, app_id int64, token_hash string) error
}

var (
	ErrInvalidCredentials = errors.New("Invalid credentinals")
)

// New Вщзврощает новыое определение Autch service
func New(log *slog.Logger, UserSaver UserSaver, UserProvider UserProvider, AppSaver AppSaver, AppProvider AppProvider, SassionSave SassionSaver, AccesToken_Ttl time.Duration, RefreshToken_ttl time.Duration) *Auth {
	return &Auth{
		log:              log,
		UserSaver:        UserSaver,
		UserProvider:     UserProvider,
		AppSaver:         AppSaver,
		AppProvider:      AppProvider,
		SassionSaver:     SassionSave,
		AccesToken_Ttl:   AccesToken_Ttl,
		RefreshToken_ttl: RefreshToken_ttl,
	}
}

/*
RegisterNewUser Регистрирует нового пользователя генерирует для него токен
если произошла ошибка при генирации токегна возврощает ошибку
если нет сохроняет его даные в баззу данных
*/
func (a *Auth) RegisterNewUser(ctx context.Context, user_email string, user_login string, userName string, user_password string) (int64, error) {

	const op = "Register.Autch"

	log := a.log.With(slog.String("op", op), slog.String("email", user_email))

	log.Info("Register new user")

	passHash, err := bcrypt.GenerateFromPassword([]byte(user_password), bcrypt.DefaultCost)

	if err != nil {
		log.Error("Failed to generate passwordHash:", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	_, err = a.UserProvider.User(ctx, user_email)

	id, err := a.UserSaver.SaveUser(ctx, user_email, user_login, userName, passHash)

	if err != nil {
		log.Error("Failed to save user", sl.Err(err))
		return 0, fmt.Errorf("%s:%w", op, err)
	}

	return id, nil
}

func (a *Auth) LoginUser(ctx context.Context, email string, password string, app_id int64) (string, string, error) {

	const op = "Login.autch"

	log := a.log.With(slog.String("op", op), slog.String("Login", email))
	log.Info("Login new user")

	user, err := a.UserProvider.User(ctx, email)

	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			a.log.Warn("User not found", sl.Err(err))
			return "", "", fmt.Errorf("%s:%w", op, ErrInvalidCredentials)
		}

		a.log.Error("Failde to get user", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))

	if err != nil {
		a.log.Info("InvalidCredentials", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, ErrInvalidCredentials)
	}

	app, err := a.AppProvider.App(ctx, app_id)

	if err != nil {
		a.log.Info("InvalidCredentials", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	log.Info("user logged is seccesful")

	acces_token, err := jwt.NewAccesToken(user.ID, app_id, app.Secret, a.AccesToken_Ttl)

	if err != nil {
		a.log.Error("Failed to generate token", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	refresh_token, err := jwt.NewRefreshToken(app.Secret, a.RefreshToken_ttl)
	if err != nil {
		a.log.Error("Failed to get refresh token", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	err = a.SassionSaver.SaveSession(ctx, user.ID, app.ID, refresh_token)

	if err != nil {
		a.log.Error("Failed to save sassion", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	return acces_token, refresh_token, nil
}

func (a *Auth) RegisterApp(ctx context.Context, app_name string, app_secret []byte) (int64, error) {
	const op = "Services.RegisterApp"

	log := a.log.With(slog.String("op", op), slog.String("AppName", app_name))
	log.Info("Login new user")

	id, err := a.AppSaver.SaveApp(ctx, app_name, app_secret)

	if err != nil {
		log.Error("Error registre app")
		return 0, fmt.Errorf("%s:%w", op, err)
	}

	return id, nil
}

func (a *Auth) RefreshTokens(ctx context.Context, token string, userId int64, appId int64) (string, string, error) {

	op := "RefreshTokens.Autch"

	ss, err := a.UserProvider.CheckSesion(ctx, token, userId, appId)

	if err != nil {
		if errors.Is(err, storage.ErrorTokenExpired) {
			return "", "", fmt.Errorf("%s:%w", op, err)
		}
		a.log.Error("Failed to generate token", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	app, err := a.AppProvider.App(ctx, ss.AppId)

	if err != nil {
		a.log.Error("Failed to get app", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	acces_token, err := jwt.NewAccesToken(ss.UserId, app.ID, app.Secret, a.AccesToken_Ttl)

	if err != nil {
		a.log.Error("Failed to generate token", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	refresh_token, err := jwt.NewRefreshToken(app.Secret, a.RefreshToken_ttl)
	if err != nil {
		a.log.Error("Failed to get refresh token", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	err = a.SassionSaver.SaveSession(ctx, ss.UserId, app.ID, refresh_token)

	if err != nil {
		a.log.Error("Failed to save sassion", sl.Err(err))
		return "", "", fmt.Errorf("%s:%w", op, err)
	}

	return acces_token, refresh_token, nil

}

func (a *Auth) LogoutUser(ctx context.Context, refresh_token string) (bool, error) {
	const op = "Services.Logout"
	log := a.log.With(slog.String("op", op))
	log.Info("User logout")

	ok, err := a.UserProvider.LogOutUser(ctx, refresh_token)
	if err != nil {
		log.Error("Error logout user", sl.Err(err))
		return false, fmt.Errorf("%s:%w", op, err)
	}

	if !ok {
		return false, fmt.Errorf("%s:%w", op, "User not found or already logged out")
	}

	return ok, err

}

// в бд хранится открытый ключ каждого срвиса подключенрного к ссо а на стороне сервиса хранится закрытая версия
