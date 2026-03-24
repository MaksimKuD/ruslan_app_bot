package main

import (
	"fmt"
	"rus_backtest/internal/adapters/bybit"
	"rus_backtest/internal/app/trading"
	"rus_backtest/internal/config"
)

func main() {
	fmt.Println("🤖 Запуск ВИРТУАЛЬНОГО ТЕРМИНАЛА (Live-анализ)")

	// 1. Загружаем конфиг
	cfg := config.DefaultConfig()

	// 2. Инициализируем движок
	engine := trading.NewTradingEngine(cfg)

	// 3. Создаем провайдер Bybit
	// Параметры: инструмент (BTCUSDT) и таймфрейм (5)
	provider := bybit.NewDataProvider(engine, "BTCUSDT", "5")

	// 4. Запускаем бесконечный цикл
	fmt.Println("🚀 Мониторинг рынка запущен. Ожидаем сигналы...")
	provider.Start()
}
