package util

import (
	"encoding/json"
	"example/url_shortener/types"
	"net/http"
)

func WriteJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	response := types.JsonResponse{
		StatusCode: statusCode,
		Data: data,
	}
	json.NewEncoder(w).Encode(response)
	w.WriteHeader(statusCode)
}

func WriteError(w http.ResponseWriter, statusCode int, err error) {
	w.Header().Set("Content-Type", "application/json")
	response := types.JsonResponse{
		StatusCode: statusCode,
		Error: err.Error(),
	}
	json.NewEncoder(w).Encode(response)
	w.WriteHeader(statusCode)
}