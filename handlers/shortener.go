package handlers

import (
	"database/sql"
	"encoding/json"
	"example/url_shortener/types"
	"example/url_shortener/util"
	"net/http"
)

type ShortenerHandler struct {
	db *sql.DB
}

func NewShortenerHandler(db *sql.DB) ShortenerHandler {
	return ShortenerHandler{db: db}
}

func (h *ShortenerHandler) CreateShortenedURLHandler(w http.ResponseWriter, r *http.Request) {
	var req types.CreateShortenedURLRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, types.ErrDecodeReqBody)
		return
	}
}