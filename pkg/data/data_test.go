package data

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLoadCandles(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "candles_test_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	candles := []Candle{
		{TimestampMs: 1000, Open: 100.0, High: 105.0, Low: 95.0, Close: 102.0, Volume: 1000.0},
		{TimestampMs: 2000, Open: 102.0, High: 107.0, Low: 100.0, Close: 105.0, Volume: 1100.0},
		{TimestampMs: 3000, Open: 105.0, High: 108.0, Low: 103.0, Close: 104.0, Volume: 1050.0},
	}

	data, err := json.Marshal(candles)
	if err != nil {
		t.Fatalf("Failed to marshal candles: %v", err)
	}

	if err := os.WriteFile(tmpFile.Name(), data, 0644); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	loaded, err := LoadCandles(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadCandles() error = %v", err)
	}

	if len(loaded) != len(candles) {
		t.Errorf("Expected %d candles, got %d", len(candles), len(loaded))
	}

	for i, expected := range candles {
		if i >= len(loaded) {
			break
		}
		actual := loaded[i]
		if actual.TimestampMs != expected.TimestampMs {
			t.Errorf("Candle %d: TimestampMs = %d, expected %d", i, actual.TimestampMs, expected.TimestampMs)
		}
		if actual.Open != expected.Open {
			t.Errorf("Candle %d: Open = %f, expected %f", i, actual.Open, expected.Open)
		}
		if actual.High != expected.High {
			t.Errorf("Candle %d: High = %f, expected %f", i, actual.High, expected.High)
		}
		if actual.Low != expected.Low {
			t.Errorf("Candle %d: Low = %f, expected %f", i, actual.Low, expected.Low)
		}
		if actual.Close != expected.Close {
			t.Errorf("Candle %d: Close = %f, expected %f", i, actual.Close, expected.Close)
		}
		if actual.Volume != expected.Volume {
			t.Errorf("Candle %d: Volume = %f, expected %f", i, actual.Volume, expected.Volume)
		}
	}
}

func TestLoadCandles_FileNotFound(t *testing.T) {
	_, err := LoadCandles("nonexistent_file.json")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestLoadCandles_InvalidJSON(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "candles_invalid_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString("invalid json content"); err != nil {
		t.Fatalf("Failed to write invalid JSON: %v", err)
	}
	tmpFile.Close()

	_, err = LoadCandles(tmpFile.Name())
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestLoadCandles_EmptyFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "candles_empty_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if err := os.WriteFile(tmpFile.Name(), []byte("[]"), 0644); err != nil {
		t.Fatalf("Failed to write empty array: %v", err)
	}

	loaded, err := LoadCandles(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadCandles() error = %v", err)
	}

	if len(loaded) != 0 {
		t.Errorf("Expected 0 candles, got %d", len(loaded))
	}
}

func TestLoadCandles_SingleCandle(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "candles_single_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	candles := []Candle{
		{TimestampMs: 1000, Open: 100.0, High: 105.0, Low: 95.0, Close: 102.0, Volume: 1000.0},
	}

	data, err := json.Marshal(candles)
	if err != nil {
		t.Fatalf("Failed to marshal candles: %v", err)
	}

	if err := os.WriteFile(tmpFile.Name(), data, 0644); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	loaded, err := LoadCandles(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadCandles() error = %v", err)
	}

	if len(loaded) != 1 {
		t.Errorf("Expected 1 candle, got %d", len(loaded))
	}
}

func TestCandle_JSONMarshaling(t *testing.T) {
	candle := Candle{
		TimestampMs: 1234567890000,
		Open:        50000.0,
		High:        51000.0,
		Low:         49000.0,
		Close:       50500.0,
		Volume:      12345.67,
	}

	data, err := json.Marshal(candle)
	if err != nil {
		t.Fatalf("Failed to marshal candle: %v", err)
	}

	var loaded Candle
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("Failed to unmarshal candle: %v", err)
	}

	if loaded.TimestampMs != candle.TimestampMs {
		t.Errorf("TimestampMs mismatch: got %d, expected %d", loaded.TimestampMs, candle.TimestampMs)
	}
	if loaded.Open != candle.Open {
		t.Errorf("Open mismatch: got %f, expected %f", loaded.Open, candle.Open)
	}
	if loaded.High != candle.High {
		t.Errorf("High mismatch: got %f, expected %f", loaded.High, candle.High)
	}
	if loaded.Low != candle.Low {
		t.Errorf("Low mismatch: got %f, expected %f", loaded.Low, candle.Low)
	}
	if loaded.Close != candle.Close {
		t.Errorf("Close mismatch: got %f, expected %f", loaded.Close, candle.Close)
	}
	if loaded.Volume != candle.Volume {
		t.Errorf("Volume mismatch: got %f, expected %f", loaded.Volume, candle.Volume)
	}
}
