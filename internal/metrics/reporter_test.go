package metrics

import (
	"math"
	"testing"
)

func TestMetricsReporter_Integrity(t *testing.T) {
	initialCap := 1000.0
	// Используем корректное имя конструктора из вашего кода
	r := NewReporter(initialCap)

	t.Run("Initialization", func(t *testing.T) {
		if r.PeakCapital != initialCap {
			t.Errorf("Ожидался PeakCapital %.2f, получили %.2f", initialCap, r.PeakCapital)
		}
		if r.PrevDayCapital != initialCap {
			t.Errorf("Ожидался PrevDayCapital %.2f, получили %.2f", initialCap, r.PrevDayCapital)
		}
	})

	t.Run("Drawdown Calculation", func(t *testing.T) {
		// Имитируем падение капитала до 800 (просадка 20%)
		r.UpdatePeakAndDrawdown(800.0)
		expectedDrawdown := 0.20
		if math.Abs(r.MaxDrawdown-expectedDrawdown) > 0.001 {
			t.Errorf("Неверная просадка: ожидалось %.2f, получено %.2f", expectedDrawdown, r.MaxDrawdown)
		}

		// Имитируем новый пик 1200
		r.UpdatePeakAndDrawdown(1200.0)
		if r.PeakCapital != 1200.0 {
			t.Errorf("Пик не обновился: ожидалось 1200, получено %.2f", r.PeakCapital)
		}
	})

	t.Run("Daily Returns & Sharpe Safety", func(t *testing.T) {
		// Проверка на деление на ноль (Ошибка №1 из вашего списка)
		// Если данных нет, коэффициенты должны быть 0, а не паника
		sharp, sortino := r.CalculateSharpeAndSortino()
		if sharp != 0 || sortino != 0 {
			t.Errorf("При отсутствии сделок коэффициенты должны быть 0. Получено: Sharpe=%.2f, Sortino=%.2f", sharp, sortino)
		}

		// Добавляем один день доходности
		r.RecordDailyReturn(1600000000, 1100.0) // Капитал вырос с 1000 до 1100 (+10%)
		if r.DailyReturns[1600000000] != 0.10 {
			t.Errorf("Неверный расчет дневной доходности: ожидалось 0.10, получено %.2f", r.DailyReturns[1600000000])
		}
	})

	t.Run("Commission Double Counting Check", func(t *testing.T) {
		// Проверка Ошибки №13 (Двойная комиссия)
		initialComm := r.TotalCommission
		trade := TradeLog{
			EntryPrice: 50000,
			Commission: 1.5,
			Side:       "LONG",
		}
		r.RecordEntry(trade)
		r.RecordExit(51000, 100, 1.5, 1600000001, "TP")

		expectedTotalComm := initialComm + 3.0 // 1.5 вход + 1.5 выход
		if r.TotalCommission != expectedTotalComm {
			t.Errorf("Ошибка №13: Комиссия считается неверно. Ожидалось %.2f, получено %.2f", expectedTotalComm, r.TotalCommission)
		}
	})
}
