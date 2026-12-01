package i18n

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type contextKey string

const localeContextKey contextKey = "locale"

// DefaultLocale is the fallback language when Accept-Language is absent or unsupported.
const DefaultLocale = "en"

var detailTranslationsES = map[string]string{
	"Tenant context missing":                                         "Contexto de taller ausente",
	"Invalid request payload format":                                 "Formato de solicitud invalido",
	"Invalid request body format":                                    "Formato de cuerpo de solicitud invalido",
	"Request body cannot be empty":                                   "El cuerpo de la solicitud no puede estar vacio",
	"Request body exceeds maximum size limit":                        "El cuerpo de la solicitud excede el tamano maximo permitido",
	"Payload must be a JSON object or array":                         "El payload debe ser un objeto o arreglo JSON",
	"Batch reading array cannot be empty":                            "El arreglo de lecturas por lote no puede estar vacio",
	"branchId is required":                                           "branchId es obligatorio",
	"obd2DeviceId is required":                                       "obd2DeviceId es obligatorio",
	"vehicleId is required":                                          "vehicleId es obligatorio",
	"at least one of serialNumber, macAddress, or imei is required":  "Se requiere al menos serialNumber, macAddress o imei",
	"Device ID is required in URL":                                   "El ID del dispositivo es obligatorio en la URL",
	"Device not found":                                               "Dispositivo no encontrado",
	"Device is currently linked to a vehicle":                        "El dispositivo esta vinculado actualmente a un vehiculo",
	"Registration ID required in URL":                                "El ID de registro es obligatorio en la URL",
	"Registration not found":                                         "Registro no encontrado",
	"status must be ACTIVE or INACTIVE":                              "status debe ser ACTIVE o INACTIVE",
	"Failed to enqueue telemetry":                                    "Error al encolar la telemetria",
	"Failed to enqueue batch telemetry":                              "Error al encolar el lote de telemetria",
	"Invalid X-Device-Key":                                           "X-Device-Key invalido",
	"Invalid tenant configuration for device key":                    "Configuracion de taller invalida para la clave del dispositivo",
	"Missing Bearer token value":                                     "Falta el valor del token Bearer",
	"Invalid or expired Bearer token":                                "Token Bearer invalido o expirado",
	"X-Tenant-ID header does not match authenticated token tenant":   "El encabezado X-Tenant-ID no coincide con el taller del token",
	"Missing X-Device-Key or Bearer token header":                    "Falta el encabezado X-Device-Key o el token Bearer",
}

var titleTranslationsES = map[string]string{
	"Unauthorized":    "No Autorizado",
	"UNAUTHORIZED":    "No Autorizado",
	"Forbidden":       "Acceso Denegado",
	"ACCESS_DENIED":   "Acceso Denegado",
	"VALIDATION_ERROR": "Error de Validacion",
	"ValidationError": "Error de Validacion",
	"InvalidPayload":  "Carga Invalida",
	"MalformedPayload": "Carga Malformada",
	"MalformedJSON":   "JSON Malformado",
	"PayloadTooLarge": "Carga Demasiado Grande",
	"NOT_FOUND":       "Recurso No Encontrado",
	"CONFLICT":        "Conflicto",
	"InternalError":   "Error Interno",
}

var prefixReplacementsES = []struct {
	en string
	es string
}{
	{"invalid telemetry data:", "datos de telemetria invalidos:"},
	{"unauthorized device:", "dispositivo no autorizado:"},
	{"device not registered:", "dispositivo no registrado:"},
	{"device with MAC address already registered:", "dispositivo con direccion MAC ya registrado:"},
	{"device is not available for linking:", "el dispositivo no esta disponible para vinculacion:"},
	{"device already has an active registration:", "el dispositivo ya tiene un registro activo:"},
	{"vehicle already has an active registration:", "el vehiculo ya tiene un registro activo:"},
	{"device registration not found:", "registro de dispositivo no encontrado:"},
	{"invalid MAC address format:", "formato de direccion MAC invalido:"},
	{"invalid device identifier:", "identificador de dispositivo invalido:"},
	{"odometer cannot decrease:", "el odometro no puede disminuir:"},
	{"failed to publish telemetry event:", "error al publicar evento de telemetria:"},
	{"failed to enqueue telemetry packet:", "error al encolar paquete de telemetria:"},
	{"failed to enqueue telemetry batch:", "error al encolar lote de telemetria:"},
	{"Invalid JSON syntax:", "Sintaxis JSON invalida:"},
	{"reading at index ", "lectura en indice "},
}

// ResolveLocale parses Accept-Language and returns "en" or "es".
func ResolveLocale(acceptLanguage string) string {
	if strings.TrimSpace(acceptLanguage) == "" {
		return DefaultLocale
	}
	type candidate struct {
		q     float64
		order int
		lang  string
	}
	var candidates []candidate
	for idx, raw := range strings.Split(acceptLanguage, ",") {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}
		segments := strings.Split(part, ";")
		lang := strings.ToLower(strings.TrimSpace(segments[0]))
		base := strings.Split(lang, "-")[0]
		if base != "en" && base != "es" {
			continue
		}
		q := 1.0
		for _, param := range segments[1:] {
			param = strings.ToLower(strings.TrimSpace(param))
			if strings.HasPrefix(param, "q=") {
				if parsed, err := strconv.ParseFloat(strings.TrimPrefix(param, "q="), 64); err == nil {
					q = parsed
				} else {
					q = 0
				}
			}
		}
		candidates = append(candidates, candidate{q: q, order: idx, lang: base})
	}
	if len(candidates) == 0 {
		return DefaultLocale
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].q != candidates[j].q {
			return candidates[i].q > candidates[j].q
		}
		return candidates[i].order < candidates[j].order
	})
	return candidates[0].lang
}

// Middleware resolves Accept-Language, stores locale in context, and sets Content-Language.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := ResolveLocale(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Language", locale)
		ctx := context.WithValue(r.Context(), localeContextKey, locale)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// LocaleFromContext returns the resolved locale from context or DefaultLocale.
func LocaleFromContext(ctx context.Context) string {
	if ctx == nil {
		return DefaultLocale
	}
	if loc, ok := ctx.Value(localeContextKey).(string); ok && (loc == "en" || loc == "es") {
		return loc
	}
	return DefaultLocale
}

// TranslateTitle returns a localized ProblemDetail title while preserving the original slug for type URIs.
func TranslateTitle(title, locale string) string {
	if locale != "es" {
		return title
	}
	if translated, ok := titleTranslationsES[title]; ok {
		return translated
	}
	return title
}

// TranslateDetail returns the localized error detail for supported locales.
func TranslateDetail(detail, locale string) string {
	if locale != "es" {
		return detail
	}
	if translated, ok := detailTranslationsES[detail]; ok {
		return translated
	}
	for _, p := range prefixReplacementsES {
		if strings.Contains(detail, p.en) {
			return strings.ReplaceAll(detail, p.en, p.es)
		}
	}
	return detail
}
