
### Pruebas de alta e ingesta

Ejecuta `go test ./...` con Go 1.24. Los handlers se prueban con `httptest`, un UUID de taller válido, el middleware real de clave de dispositivo y dependencias en memoria o simuladas. No requieren servicios externos.
## Optional preventive sensor readings

Direct telemetry readings can send brake_wear_percent and transmission_temp_c inside obd. Legacy snapshot batches can send brakeWearPercent and transmissionTempC in each snapshot. Both fields are optional. Brake wear must be between 0 and 100 percent and the temperature must be finite in degrees Celsius. Ingestion forwards measured values unchanged, including zero, and leaves absent sensors out of Kafka events.
