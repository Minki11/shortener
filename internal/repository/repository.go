package repository

import (
	"database/sql"
	"errors"
	"shortener/internal/models"
	"time"

	"github.com/lib/pq"
)

type LinkRepo struct {
	db *sql.DB
}

func NewRepository(dbConn *sql.DB) *LinkRepo {
	return &LinkRepo{db: dbConn}
}

func (u *LinkRepo) CreateLink(userID int, originalURL, shortCode string) (models.Link, error) {
	query := `
	INSERT INTO links (user_id, original_url, short_code)
	VALUES($1, $2, $3)
	RETURNING id, user_id, original_url, short_code, created_at
	`

	var result models.Link
	err := u.db.QueryRow(query, userID, originalURL, shortCode).Scan(&result.ID, &result.UserID, &result.OriginalURL, &result.ShortCode, &result.Created_at)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return models.Link{}, errors.New("link already exists")
			}
		}
		return models.Link{}, err
	}
	return result, nil
}

func (u *LinkRepo) GetByCode(code string) (models.Link, error) {
	query := `
		SELECT id, user_id, original_url, short_code, created_at, clicks
		FROM links
		WHERE short_code = $1
	`

	var result models.Link
	err := u.db.QueryRow(query, code).Scan(&result.ID, &result.UserID, &result.OriginalURL, &result.ShortCode, &result.Created_at, &result.Clicks)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Link{}, errors.New("row not found")
		}
		return models.Link{}, err
	}
	return result, nil
}

func (u *LinkRepo) IncrementClicks(code string) error {
	query := `UPDATE links SET clicks = clicks + 1 WHERE short_code = $1`
	_, err := u.db.Exec(query, code)
	return err
}

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (u *UserRepo) Register(email string, password string) (models.User, error) {
	query := `
	INSERT INTO users (email, password_hash) VALUES ($1, $2)
	RETURNING id, email, password_hash, created_at
	`
	var user models.User
	err := u.db.QueryRow(query, email, password).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return models.User{}, errors.New("user already exists")
			}
		}
		return models.User{}, err
	}

	return user, nil
}

func (u *LinkRepo) LinksGetByIDUser(id int) ([]models.Link, error) {
	query := `
	SELECT id, user_id, original_url, short_code, created_at, clicks
	FROM links
	WHERE user_id = $1
	`

	rows, err := u.db.Query(query, id)
	if err != nil {
		return []models.Link{}, err
	}

	list := make([]models.Link, 0)
	for rows.Next() {
		var link models.Link
		err := rows.Scan(&link.ID, &link.UserID, &link.OriginalURL, &link.ShortCode, &link.Created_at, &link.Clicks)
		if err != nil {
			return []models.Link{}, err
		}
		list = append(list, link)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return list, nil
}

func (u *UserRepo) GetUserByEmail(email string) (models.User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`
	var user models.User
	err := u.db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, errors.New("user not found")
		}
		return models.User{}, err
	}
	return user, nil
}

func (u *UserRepo) SaveRefreshToken(userID int, tokenHash string, expiresAt time.Time) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)
	`
	_, err := u.db.Exec(query, userID, tokenHash, expiresAt)
	return err
}

func (u *UserRepo) GetUserIDByRefreshToken(tokenHash string) (int, error) {
	query := `SELECT user_id FROM refresh_tokens WHERE token_hash = $1 AND expires_at > NOW()`

	var userID int
	err := u.db.QueryRow(query, tokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return -1, errors.New("invalid or expired refresh token")
		}
		return -1, err
	}
	return userID, nil
}

func (u *UserRepo) DeleteRefreshToken(tokenHash string) error {
	query := `DELETE FROM refresh_tokens WHERE token_hash = $1`
	_, err := u.db.Exec(query, tokenHash)
	return err
}
