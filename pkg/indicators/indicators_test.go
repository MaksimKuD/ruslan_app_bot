package indicators

import (
	"math"
	"rus_backtest/pkg/data"
	"testing"
)

func TestCalculateATR(t *testing.T) {
	// Создаем тестовые свечи, где High-Low всегда 10, а Close предыдущей равен Low текущей
	// TR всегда будет 10
	candles := make([]data.Candle, 20)
	for i := range candles {
		candles[i] = data.Candle{High: 110, Low: 100, Close: 105}
	}

	period := 14
	atr := CalculateATR(candles, period)

	if len(atr) != len(candles) {
		t.Fatalf("Ожидалась длина % d, получена %d", len(candles), len(atr))
	}

	// Проверяем значение после периода инициализации
	// Для константного TR=10, ATR должен стремиться к 10
	lastATR := atr[len(atr)-1]
	if math.Abs(lastATR-10) > 0.001 {
		t.Errorf("Неверный расчет ATR: ожидалось ~10, получено %f. Проверьте формулу (period-1).", lastATR)
	}
}

func TestCalculateEMA(t *testing.T) {
	closes := []float64{100, 100, 100, 100, 100}
	period := 3
	ema := CalculateEMA(closes, period)

	if ema[period-1] != 100 {
		t.Errorf("Начальное SMA для EMA неверно: ожидалось 100, получено %f", ema[period-1])
	}
}
