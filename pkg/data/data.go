package data
import (
    "encoding/json"
    "os"
)

// Candle соответствует данным свечи
type Candle struct {
    TimestampMs int64   `json:"timestamp_ms"`
    Open        float64 `json:"open"`
    High        float64 `json:"high"`
    Low         float64 `json:"low"`
    Close       float64 `json:"close"`
    Volume      float64 `json:"volume"`
}

// LoadCandles загружает свечи из JSON-файла
func LoadCandles(filename string) ([]Candle, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }
    var candles []Candle
    if err := json.Unmarshal(data, &candles); err != nil {
        return nil, err
    }
    return candles, nil
}
