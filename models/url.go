package models

type URL struct {
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
}

type ShortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}
