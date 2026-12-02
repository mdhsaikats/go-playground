package model

type URLPayload struct {
	OriginalURL string `json:"original_url"`
}

type GetURLData struct {
	ID        int64  `json:"id"`
	ShortCode string `json:"short_code"`
}
