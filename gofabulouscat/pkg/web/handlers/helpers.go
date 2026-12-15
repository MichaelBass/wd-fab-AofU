package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
)

func RespondWithError(w http.ResponseWriter, code int, message string) {
	_ = respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) error {
	response, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if _, err := w.Write(response); err != nil {
		return err
	}
	return nil
}

func StringInSlice(str string, list []string) bool {
	return slices.Contains(list, str)
}
