package handler

import (
	"encoding/json"
	"net/http"

	"github.com/fork-devs/erp-iot-ingestion/internal/infrastructure/http/i18n"
)

// ProblemDetail represents an RFC 9457 error payload.
type ProblemDetail struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance,omitempty"`
}

// WriteProblem writes an RFC 9457 ProblemDetail JSON response.
func WriteProblem(w http.ResponseWriter, status int, title, detail, instance string) {
	locale := w.Header().Get("Content-Language")
	if locale == "" {
		locale = i18n.DefaultLocale
	}
	localizedTitle := i18n.TranslateTitle(title, locale)
	localizedDetail := i18n.TranslateDetail(detail, locale)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ProblemDetail{
		Type:     "https://erp-automotive.pe/errors/" + title,
		Title:    localizedTitle,
		Status:   status,
		Detail:   localizedDetail,
		Instance: instance,
	})
}

// WriteJSON serializes arbitrary data to JSON with specified status code.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
