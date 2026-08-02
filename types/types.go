package types

type CreateShortenedURLRequest struct {
	OriginalURL string
}

type JsonResponse struct {
	StatusCode int `json:"code"`
	Data any `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}
