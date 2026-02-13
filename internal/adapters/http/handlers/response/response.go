package response

import (
	"encoding/json"
	"net/http"

	"github.com/goblog-api/internal/adapters/http/handlers/dtos"
)

func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, code int, message string) {
	JSON(w, code, dtos.ErrorResponse{
		Message: message,
	})
}
