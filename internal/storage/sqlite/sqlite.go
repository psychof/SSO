package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/psychof/SSO/internal/domain/models"
	"github.com/psychof/SSO/internal/storage"

	"github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

func New(storagePatch string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePatch)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveUser(ctx context.Context, email string, login string, user_name string, passHash []byte) (uid int64, err error) {
	const op = "storage.sqlite.SaveUser"

	stmt, err := s.db.Prepare("INSERT INTO users(email, login, userName, pass_hash) VALUES (?, ?, ?, ?)")
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	res, err := stmt.ExecContext(ctx, email, login, user_name, passHash)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, fmt.Errorf("%s: %w", op, storage.ErrUserExists)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	id, err := res.LastInsertId()

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) User(ctx context.Context, email string) (models.User, error) {
	const op = "storage.sqlite.User"

	var User models.User

	stmt, err := s.db.Prepare("SELECT id, email, login, userName, pass_hash FROM users WHERE email = ?")
	if err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}
	row := stmt.QueryRowContext(ctx, email)

	err = row.Scan(&User.ID, &User.Email, &User.Login, &User.UserName, &User.PasswordHash)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}
	return User, nil
}

func (s *Storage) App(ctx context.Context, appID int64) (models.App, error) {
	const op = "Storage.sqlite.App"

	var App models.App

	stmt, err := s.db.Prepare("SELECT id,Name, Secret FROM apps WHERE id = ?")
	if err != nil {
		return models.App{}, fmt.Errorf("%s: %w", op, err)
	}

	row := stmt.QueryRowContext(ctx, appID)

	err = row.Scan(&App.ID, &App.Name, &App.Secret)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.App{}, fmt.Errorf("%s: %w", op, storage.ErrAppNotFound)
		}
		return models.App{}, fmt.Errorf("%s: %w", op, err)
	}
	return App, nil
}

func (s *Storage) SaveSession(ctx context.Context, userId int64, app_id int64, refresh_token string) error {

	const op = "Storage.sqlite.SaveSession"

	stmt, err := s.db.Prepare("INSERT INTO sessions(user_id, app_id, refresh_token, expires_at) VALUES (?, ?, ?, datetime('now', '+60 days'))")

	if err != nil {
		return fmt.Errorf("%s:%w", op, err)
	}
	_, err = stmt.ExecContext(ctx, userId, app_id, refresh_token)
	if err != nil {
		return fmt.Errorf("%s:%w", op, err)
	}

	return nil

}

func (s *Storage) CheckSesion(ctx context.Context, token string, user_id int64, app_id int64) (models.Session, error) {

	//TODO добавить больше данных для проверки и сделать нормальну проверку

	var ss models.Session

	const op = "Storage.sqlite.CheckSesion"

	stmt, err := s.db.Prepare("DELETE FROM sessions WHERE refresh_token = ? AND user_id = ? AND app_id = ? RETURNING user_id, refresh_token, created_at, expires_at, app_id")

	if err != nil {
		return models.Session{}, fmt.Errorf("%s:%w", op, err)
	}
	row := stmt.QueryRowContext(ctx, token, user_id, app_id)

	err = row.Scan(&ss.UserId, &ss.Refresh_Token, &ss.Created_at, &ss.Eexpires_at, &ss.AppId)

	if err != nil {
		return models.Session{}, fmt.Errorf("%s:%w", op, err)
	}

	return ss, nil

}

func (s *Storage) SaveApp(ctx context.Context, app_name string, app_secret []byte) (int64, error) {
	const op = "Storage.Sqlite.SaveApp"

	stmt, err := s.db.Prepare("INSERT INTO apps(name, secret) VALUES (?, ?)")

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	res, err := stmt.ExecContext(ctx, app_name, app_secret)

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	id, err := res.LastInsertId()

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) LogOutUser(ctx context.Context, refresh_token string) (bool, error) {
	const op = "Storage.Sqlite.LogOutUser"

	stmt, err := s.db.Exec("DELETE FROM sessions WHERE refresh_token = ?", refresh_token)

	if err != nil {
		return false, fmt.Errorf("%s:%w", op, err)
	}

	rows, err := stmt.RowsAffected()
	if err != nil {
		return false, err
	}
	if rows == 0 {
		return false, nil
	}

	return true, nil
}
