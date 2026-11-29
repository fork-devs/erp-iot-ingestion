
### Pruebas de alta e ingesta

Ejecuta `go test ./...` con Go 1.24. Los handlers se prueban con `httptest`, un UUID de taller válido, el middleware real de clave de dispositivo y dependencias en memoria o simuladas. No requieren servicios externos.
