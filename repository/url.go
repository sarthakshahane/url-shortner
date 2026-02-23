package repository

import (
	"database/sql"
	"url-shortner/models"
)

type URLRepository struct {
	DB *sql.DB
}

func NewURLRepository(db *sql.DB) *URLRepository {
	return &URLRepository{DB: db}
}

func (r *URLRepository) Save(shortCode, originalURL string) error {
	query := `INSERT INTO urls (short_code, original_url) VALUES ($1, $2)`
	_, err := r.DB.Exec(query, shortCode, originalURL)
	return err
}

func (r *URLRepository) FindByCode(shortCode string) (*models.URL, error) {
	url := &models.URL{}
	query := `SELECT short_code, original_url FROM urls WHERE short_code = $1`
	err := r.DB.QueryRow(query, shortCode).Scan(&url.ShortCode, &url.OriginalURL)
	if err != nil {
		return nil, err
	}
	return url, nil
}
