package repository

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"shrty/internal/model"

	_ "modernc.org/sqlite"
)

var (
	ErrURLNotFound = errors.New("url not found")
	ErrCodeExists  = errors.New("short code already exists")
)

type URLRepository struct {
	db *sql.DB
}

func New(dbPath string) (*URLRepository, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := runMigrations(db); err != nil {
		return nil, err
	}

	return &URLRepository{db: db}, nil
}

func runMigrations(db *sql.DB) error {
	migration := `
	CREATE TABLE IF NOT EXISTS urls (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		short_code  TEXT UNIQUE NOT NULL,
		long_url    TEXT NOT NULL,
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at  DATETIME,
		click_count INTEGER DEFAULT 0
	);
	CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);
	CREATE INDEX IF NOT EXISTS idx_urls_created_at ON urls(created_at);
	`
	_, err := db.Exec(migration)
	return err
}

func (r *URLRepository) Close() error {
	return r.db.Close()
}

func (r *URLRepository) Create(url *model.URL) error {
	query := `INSERT INTO urls (short_code, long_url, expires_at) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, url.ShortCode, url.LongURL, url.ExpiresAt)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrCodeExists
		}
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	url.ID = id

	return r.db.QueryRow("SELECT created_at FROM urls WHERE id = ?", id).Scan(&url.CreatedAt)
}

func (r *URLRepository) GetByShortCode(shortCode string) (*model.URL, error) {
	query := `SELECT id, short_code, long_url, created_at, expires_at, click_count FROM urls WHERE short_code = ?`
	row := r.db.QueryRow(query, shortCode)

	var url model.URL
	err := row.Scan(&url.ID, &url.ShortCode, &url.LongURL, &url.CreatedAt, &url.ExpiresAt, &url.ClickCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	return &url, nil
}

func (r *URLRepository) Exists(shortCode string) bool {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = ?)`
	r.db.QueryRow(query, shortCode).Scan(&exists)
	return exists
}

func (r *URLRepository) Update(url *model.URL) error {
	query := `UPDATE urls SET long_url = ?, expires_at = ? WHERE short_code = ?`
	result, err := r.db.Exec(query, url.LongURL, url.ExpiresAt, url.ShortCode)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrURLNotFound
	}

	return nil
}

func (r *URLRepository) Delete(shortCode string) error {
	query := `DELETE FROM urls WHERE short_code = ?`
	result, err := r.db.Exec(query, shortCode)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrURLNotFound
	}

	return nil
}

func (r *URLRepository) IncrementClickCount(shortCode string) error {
	query := `UPDATE urls SET click_count = click_count + 1 WHERE short_code = ?`
	_, err := r.db.Exec(query, shortCode)
	return err
}

func (r *URLRepository) List(page, pageSize int) ([]model.URL, int64, error) {
	offset := (page - 1) * pageSize

	var total int64
	countQuery := `SELECT COUNT(*) FROM urls`
	if err := r.db.QueryRow(countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, short_code, long_url, created_at, expires_at, click_count 
			  FROM urls ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var urls []model.URL
	for rows.Next() {
		var url model.URL
		if err := rows.Scan(&url.ID, &url.ShortCode, &url.LongURL, &url.CreatedAt, &url.ExpiresAt, &url.ClickCount); err != nil {
			return nil, 0, err
		}
		urls = append(urls, url)
	}

	return urls, total, nil
}

func (r *URLRepository) DeleteExpired() (int64, error) {
	result, err := r.db.Exec(`DELETE FROM urls WHERE expires_at IS NOT NULL AND expires_at < ?`, time.Now())
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func isUniqueConstraintError(err error) bool {
	return err != nil && (contains(err.Error(), "UNIQUE constraint failed") || contains(err.Error(), "unique constraint"))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
