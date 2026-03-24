package metrics

import (
	"fmt"
	"math"
	"sort"
)

// TradeLog описывает запись сделки
type TradeLog struct {
	EntryTime  int64
	ExitTime   int64
	Side       string
	EntryPrice float64
	ExitPrice  float64
	Pnl        float64
	Commission float64
	ExitReason string
}

// MetricsReporter содержит все показатели и историю
type MetricsReporter struct {
	TradeHistory    []TradeLog
	TotalTrades     int
	WinningTrades   int
	TotalProfit     float64
	TotalLoss       float64
	TotalCommission float64
	MaxDrawdown     float64
	PeakCapital     float64
	DailyReturns    map[int64]float64
	PrevDayCapital  float64
}

// NewReporter инициализирует reporter с исходным капиталом
func NewReporter(initialCapital float64) *MetricsReporter {
	return &MetricsReporter{
		TradeHistory:   make([]TradeLog, 0),
		DailyReturns:   make(map[int64]float64),
		PeakCapital:    initialCapital,
		PrevDayCapital: initialCapital,
	}
}

// RecordEntry добавляет запись о входе
func (r *MetricsReporter) RecordEntry(entry TradeLog) {
	r.TradeHistory = append(r.TradeHistory, entry)
	r.TotalTrades++
	r.TotalCommission += entry.Commission
}

// RecordExit обновляет последнюю запись сделки и метрики
func (r *MetricsReporter) RecordExit(exitPrice float64, pnl float64, commission float64, exitTime int64, exitReason string) {
	idx := len(r.TradeHistory) - 1
	if idx >= 0 {
		r.TradeHistory[idx].ExitTime = exitTime
		r.TradeHistory[idx].ExitPrice = exitPrice
		r.TradeHistory[idx].Pnl = pnl
		r.TradeHistory[idx].Commission += commission
		r.TradeHistory[idx].ExitReason = exitReason
	}
	r.TotalCommission += commission
	if pnl > 0 {
		r.TotalProfit += pnl
		r.WinningTrades++
	} else {
		r.TotalLoss += math.Abs(pnl)
	}
}

// UpdatePeakAndDrawdown обновляет пик и просадку
func (r *MetricsReporter) UpdatePeakAndDrawdown(currentCapital float64) {
	if currentCapital > r.PeakCapital {
		r.PeakCapital = currentCapital
	}
	if r.PeakCapital > 0 {
		drawdown := (r.PeakCapital - currentCapital) / r.PeakCapital
		if drawdown > r.MaxDrawdown {
			r.MaxDrawdown = drawdown
		}
	}
}

// RecordDailyReturn вычисляет и сохраняет ежедневную доходность
func (r *MetricsReporter) RecordDailyReturn(day int64, currentCapital float64) {
	if r.PrevDayCapital <= 0 {
		r.PrevDayCapital = currentCapital
		return
	}
	r.DailyReturns[day] = (currentCapital - r.PrevDayCapital) / r.PrevDayCapital
	r.PrevDayCapital = currentCapital
}

// CalculateSharpeAndSortino считает коэффициенты
func (r *MetricsReporter) CalculateSharpeAndSortino() (float64, float64) {
	const riskFreeRate = 0.0
	keys := make([]int64, 0, len(r.DailyReturns))
	for k := range r.DailyReturns {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	returnValues := make([]float64, 0, len(keys))
	for _, k := range keys {
		returnValues = append(returnValues, r.DailyReturns[k])
	}

	if len(returnValues) == 0 {
		return 0, 0
	}

	sumReturns := 0.0
	for _, v := range returnValues {
		sumReturns += v
	}
	avgReturn := sumReturns / float64(len(returnValues))

	variance := 0.0
	for _, v := range returnValues {
		variance += math.Pow(v-avgReturn, 2)
	}
	stdDev := math.Sqrt(variance / float64(len(returnValues)))

	downsideVar := 0.0
	for _, v := range returnValues {
		if v < riskFreeRate {
			downsideVar += math.Pow(v-riskFreeRate, 2)
		}
	}
	downsideDev := math.Sqrt(downsideVar / float64(len(returnValues)))

	sharp := 0.0
	if stdDev > 0 {
		sharp = (avgReturn - riskFreeRate) / stdDev * math.Sqrt(252.0)
	}

	sortino := 0.0
	if downsideDev > 0 {
		sortino = (avgReturn - riskFreeRate) / downsideDev * math.Sqrt(252.0)
	}

	return sharp, sortino
}

// PrintFinalMetrics выводит итоговую сводку
func (r *MetricsReporter) PrintFinalMetrics(start, end string, initialCapital, finalCapital float64) {
	netProfit := finalCapital - initialCapital
	profitFactor := 0.0
	if r.TotalLoss > 0 {
		profitFactor = r.TotalProfit / r.TotalLoss
	} else if r.TotalProfit > 0 {
		profitFactor = 999.0
	}
	winningRate := 0.0
	if r.TotalTrades > 0 {
		winningRate = float64(r.WinningTrades) / float64(r.TotalTrades) * 100
	}
	sharp, sortino := r.CalculateSharpeAndSortino()

	fmt.Println("\n============================================")
	fmt.Println("🏆 ФИНАЛЬНЫЙ ОТЧЕТ")
	fmt.Println("============================================")
	fmt.Printf("Период:\t\t\t%s - %s\n", start, end)
	fmt.Printf("Начальный капитал:\t%.2f USDT\n", initialCapital)
	fmt.Printf("Конечный капитал:\t%.2f USDT\n", finalCapital)
	fmt.Printf("Чистая прибыль:\t\t%.2f USDT (%.2f%%)\n", netProfit, netProfit/initialCapital*100)
	fmt.Printf("Всего сделок:\t\t%d\n", r.TotalTrades)
	fmt.Printf("Прибыльных:\t\t%.2f%% (%d/%d)\n", winningRate, r.WinningTrades, r.TotalTrades)
	fmt.Printf("Фактор прибыли:\t\t%.3f\n", profitFactor)
	fmt.Printf("Коэффициент Шарпа:\t%.3f\n", sharp)
	fmt.Printf("Коэффициент Сортино:\t%.3f\n", sortino)
	fmt.Printf("Макс. просадка:\t\t%.2f%%\n", r.MaxDrawdown*100)
	fmt.Println("============================================")
}

// PrintTradeHistory выводит историю сделок
func (r *MetricsReporter) PrintTradeHistory() {
	fmt.Println("\n--- ИСТОРИЯ СДЕЛОК ---")
	fmt.Printf("Всего: %d, Прибыльных: %d, Убыточных: %d\n",
		r.TotalTrades, r.WinningTrades, r.TotalTrades-r.WinningTrades)
}
