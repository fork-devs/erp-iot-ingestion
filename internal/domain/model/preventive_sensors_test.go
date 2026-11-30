package model_test

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/fork-devs/erp-iot-ingestion/internal/domain"
	"github.com/fork-devs/erp-iot-ingestion/internal/domain/model"
)

func TestPreventiveSensorsRemainOptionalAndPreserveMeasuredZero(t *testing.T) {
	var reading model.OBDData
	if err := json.Unmarshal([]byte(`{"brake_wear_percent":0,"transmission_temp_c":115}`), &reading); err != nil {
		t.Fatal(err)
	}
	if err := reading.Validate(); err != nil {
		t.Fatal(err)
	}
	if reading.BrakeWearPercent == nil || *reading.BrakeWearPercent != 0 ||
		reading.TransmissionTempC == nil || *reading.TransmissionTempC != 115 {
		t.Fatalf("sensor values did not survive JSON decoding: %#v", reading)
	}
	payload, err := json.Marshal(reading)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"brake_wear_percent":0`) {
		t.Fatalf("measured zero was omitted: %s", payload)
	}
	legacy, err := json.Marshal(model.OBDData{})
	if err != nil || strings.Contains(string(legacy), "brake_wear_percent") || strings.Contains(string(legacy), "transmission_temp_c") {
		t.Fatalf("legacy payload changed: %s (%v)", legacy, err)
	}
}

func TestBothIngestionFormatsRejectInvalidPreventiveSensors(t *testing.T) {
	outOfRange := 100.1
	notFinite := math.Inf(1)
	for _, reading := range []model.OBDData{
		{BrakeWearPercent: &outOfRange},
		{TransmissionTempC: &notFinite},
	} {
		if err := reading.Validate(); !errors.Is(err, domain.ErrInvalidTelemetry) {
			t.Errorf("single reading accepted an invalid measurement: %v", err)
		}
		snapshot := model.TelemetrySnapshot{
			Temperature: 90, CreatedAt: time.Now(),
			BrakeWearPercent: reading.BrakeWearPercent, TransmissionTempC: reading.TransmissionTempC,
		}
		if err := snapshot.Validate(); !errors.Is(err, domain.ErrInvalidTelemetry) {
			t.Errorf("snapshot accepted an invalid measurement: %v", err)
		}
	}
}
