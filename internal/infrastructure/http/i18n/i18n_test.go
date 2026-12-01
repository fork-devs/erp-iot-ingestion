package i18n

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveLocaleAndTranslateDetail(t *testing.T) {
	if got := ResolveLocale(""); got != "en" {
		t.Fatalf("expected en default, got %s", got)
	}
	if got := ResolveLocale("es-PE,es;q=0.9,en;q=0.8"); got != "es" {
		t.Fatalf("expected es, got %s", got)
	}
	if got := ResolveLocale("en-US;q=0.9,es;q=0.5"); got != "en" {
		t.Fatalf("expected en, got %s", got)
	}
	if got := TranslateDetail("Tenant context missing", "es"); got != "Contexto de taller ausente" {
		t.Fatalf("unexpected translation: %s", got)
	}
	if got := TranslateTitle("VALIDATION_ERROR", "es"); got != "Error de Validacion" {
		t.Fatalf("unexpected title translation: %s", got)
	}
	if got := TranslateDetail("device not registered: device dev-1", "es"); got != "dispositivo no registrado: device dev-1" {
		t.Fatalf("unexpected prefix translation: %s", got)
	}
}

func TestMiddlewareSetsContentLanguage(t *testing.T) {
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if loc := LocaleFromContext(r.Context()); loc != "es" {
			t.Fatalf("expected es in context, got %s", loc)
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Accept-Language", "es-PE")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Content-Language"); got != "es" {
		t.Fatalf("expected Content-Language=es, got %s", got)
	}
}
