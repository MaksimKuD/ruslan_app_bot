package trading

import (
	"rus_backtest/internal/config"
	"rus_backtest/pkg/data"
	"testing"
)

// Создаем заглушку, так как оригинальный Reporter — это структура, а не интерфейс
// В твоем коде TradingEngine ожидает поле Reporter с методами RecordEntry/RecordExit
type MockReporter struct{}

func (m *MockReporter) RecordEntry(p, q, c float64, t int64, s string)  {}
func (m *MockReporter) RecordExit(p, pnl, c float64, t int64, r string) {}
func (m *MockReporter) RecordDailyReturn(t int64, c float64)            {}

func TestTradingEngine_ProcessCandle(t *testing.T) {
	cfg := &config.Config{
		InitialCapital:    1000,
		CommissionPerSide: 0.0006,
	}

	// ВНИМАНИЕ: Если NewTradingEngine требует именно *metrics.MetricsReporter,
	// тебе нужно передать реальный объект. Если он принимает интерфейс — MockReporter.
	// Судя по ошибке, он хочет конкретный тип.
	engine := NewTradingEngine(cfg, nil) // Передаем nil для теста, если методы не вызываются сразу

	t.Run("Panic Protection", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Код упал с паникой: %v", r)
			}
		}()

		candle := data.Candle{Close: 70000, High: 70100, Low: 69900}

		// Вызываем с 6 аргументами (Ошибка №21)
		// candle, ema8, ema21, rsi, btcCorr, timestamp
		engine.ProcessCandle(candle, 70000, 70000, 50, 0.95, 1600000000)
	})
}
