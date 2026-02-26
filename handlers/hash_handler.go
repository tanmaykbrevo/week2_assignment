package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"hash-generation/service"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

var alphanumericRe = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

type generateRequest struct {
	Input string `json:"input"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// POST /generate
// Body: {"input": "hello123"}
// Returns the newly generated hash record.
func GenerateHandler(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"invalid JSON body"})
		return
	}

	if req.Input == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{"input is required"})
		return
	}

	if !alphanumericRe.MatchString(req.Input) {
		writeJSON(w, http.StatusBadRequest, errorResponse{"input must be alphanumeric (A-Z, a-z, 0-9)"})
		return
	}

	record, err := service.GenerateHash(req.Input)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, record)
}

// GET /hash/{hash}
// Returns the record associated with the given hash.
func GetHashHandler(w http.ResponseWriter, r *http.Request) {
	hash := mux.Vars(r)["hash"]

	record, err := service.GetByHash(hash)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			writeJSON(w, http.StatusNotFound, errorResponse{"hash not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errorResponse{err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, record)
}

// GET /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
