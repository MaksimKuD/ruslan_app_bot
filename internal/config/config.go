package config

// Config содержит все параметры стратегии
type Config struct {
	InitialCapital    float64
	RiskPerTrade      float64
	CommissionRate    float64
	CommissionPerSide float64
	ATRMultSL         float64
	RRRatio           float64

	EMALength int
	RSILength int
	ATRLength int

	LevelTouchThreshold float64
	MaxLevelAgeBars     int

	ZoneMinBars         int
	ZoneVolumeThreshold float64
	ZoneExitMultiplier  float64

	MaxApproachCandles   int
	SecondApproachBonus  float64
	ThirdApproachPenalty float64

	MinBreakTouches   int
	ConsolidationBars int

	MaxDailyLoss   float64
	MaxDailyProfit float64

	UseBTCCorrelation       bool
	BTCCorrelationThreshold float64

	// Новые параметры
	MinConfidenceThreshold float64
	MaxSpreadPercent       float64
	CooldownPeriodMs       int64
	MaxConsecutiveLosses   int
	MaxSignalsPerDay       int
	MaxTradesPerDay        int
	MinATRPercent          float64 // Минимальный ATR в процентах от цены
	MaxATRPercent          float64 // Максимальный ATR в процентах от цены
}

// DefaultConfig - Оптимизированная версия "Снайпер v2"
func DefaultConfig() *Config {
	c := &Config{
		InitialCapital: 1000.0,

		// 1. Немного увеличиваем риск для лучшей доходности
		// Просадка 18.96% позволяет увеличить риск до 1.8%
		RiskPerTrade: 0.018,

		CommissionRate: 0.00055,

		// 2. ATRMultSL оставляем 3.5 - он хорошо работает
		ATRMultSL: 3.5,

		// 3. Увеличиваем RRRatio до 4.0 для лучшей компенсации убытков
		RRRatio: 4.0,

		// 4. Индикаторы:
		EMALength: 200,
		RSILength: 30,
		ATRLength: 24,

		// 5. Уровни - ужесточаем требования
		LevelTouchThreshold: 0.0020, // Уменьшаем с 0.0025 до 0.0020 для более точных уровней
		MaxLevelAgeBars:     120,    // Уменьшаем до 120, чтобы уровни были свежее

		ZoneMinBars:         25,
		ZoneVolumeThreshold: 5.0,
		ZoneExitMultiplier:  4.5,

		// 6. Увеличиваем требования к пробою
		MinBreakTouches:   10, // С 8 до 10 касаний
		ConsolidationBars: 35, // С 30 до 35 свечей

		// 7. Управление уверенностью
		MaxApproachCandles:   20,
		SecondApproachBonus:  1.3, // С 1.2 до 1.3
		ThirdApproachPenalty: 0.6, // С 0.7 до 0.6 (сильнее штрафуем третье касание)

		// 8. Риск-менеджмент
		MaxDailyLoss:   0.03,
		MaxDailyProfit: 0.10,

		// 9. BTC Корреляция
		UseBTCCorrelation:       true,
		BTCCorrelationThreshold: 0.92,

		// 10. Новые параметры
		MinConfidenceThreshold: 0.70,           // Минимальная уверенность для входа
		MaxSpreadPercent:       0.0015,         // Максимальный спред (0.15%)
		CooldownPeriodMs:       45 * 60 * 1000, // 45 минут кд после сигнала
		MaxConsecutiveLosses:   3,              // Максимум убытков подряд
		MaxSignalsPerDay:       5,              // Максимум сигналов в день
		MaxTradesPerDay:        3,              // Максимум сделок в день
		MinATRPercent:          0.001,          // Минимальный ATR 0.1% от цены
		MaxATRPercent:          0.05,           // Максимальный ATR 5% от цены
	}

	c.CommissionPerSide = c.CommissionRate / 2.0
	return c
}
