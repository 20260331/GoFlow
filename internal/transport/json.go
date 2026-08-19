package transport

import (
	"encoding/json"
	"net/http"
)

func Decode(r *http.Request, target any) error { return json.NewDecoder(r.Body).Decode(target) }

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, status int, code string, err error) {
	JSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": err.Error()}})
}
