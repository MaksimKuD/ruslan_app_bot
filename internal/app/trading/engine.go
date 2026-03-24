package trading

import (
	"fmt"
	"rus_backtest/internal/config"
	"rus_backtest/pkg/data"
	"time"
)

type TradingEngine struct {
	Cfg            *config.Config
	InPosition     bool
	PositionSide   string
	EntryPrice     float64
	PositionQty    float64
	StopLoss       float64
	TakeProfit     float64
	CurrentCapital float64
	IsBE           bool
}

func NewTradingEngine(cfg *config.Config) *TradingEngine {
	return &TradingEngine{
		Cfg:            cfg,
		CurrentCapital: cfg.InitialCapital,
	}
}

func (e *TradingEngine) ProcessCandle(c data.Candle, currentEMA, currentRSI, currentATR, prevRSI float64, timestamp int64) {
	if !e.InPosition {
		// Твои условия входа (пример упрощен для краткости, используй свои из 5.txt)
		if c.Close > currentEMA && currentRSI > 50 && prevRSI <= 50 {
			e.executeEntry(c.Close, "LONG", currentATR, timestamp)
		} else if c.Close < currentEMA && currentRSI < 50 && prevRSI >= 50 {
			e.executeEntry(c.Close, "SHORT", currentATR, timestamp)
		}
	} else {
		e.manageOpenPosition(c, timestamp)
	}
}

func (e *TradingEngine) executeEntry(price float64, side string, atr float64, ts int64) {
	e.InPosition = true
	e.PositionSide = side
	e.EntryPrice = price
	e.IsBE = false

	// Расчет параметров сделки
	slDist := atr * e.Cfg.ATRMultSL
	if side == "LONG" {
		e.StopLoss = price - slDist
		e.TakeProfit = price + (slDist * e.Cfg.RRRatio)
	} else {
		e.StopLoss = price + slDist
		e.TakeProfit = price - (slDist * e.Cfg.RRRatio)
	}

	// Расчет объема (линейный риск от текущего капитала)
	riskAmount := e.CurrentCapital * e.Cfg.RiskPerTrade
	e.PositionQty = riskAmount / slDist

	// ВЫВОД В КОНСОЛЬ
	fmt.Printf("\n🚀 [ВХОД] %s\n", time.Unix(ts/1000, 0).Format("15:04:05"))
	fmt.Printf("│ Сторона:   %s\n", e.PositionSide)
	fmt.Printf("│ Цена:      %.2f\n", e.EntryPrice)
	fmt.Printf("│ SL / TP:   %.2f / %.2f\n", e.StopLoss, e.TakeProfit)
	fmt.Printf("│ Объем:     %.4f\n", e.PositionQty)
	fmt.Println("└──────────────────────────────────────────")
}

func (e *TradingEngine) manageOpenPosition(c data.Candle, ts int64) {
	// 1. Проверка Stop Loss
	if (e.PositionSide == "LONG" && c.Low <= e.StopLoss) || (e.PositionSide == "SHORT" && c.High >= e.StopLoss) {
		e.closePosition(e.StopLoss, ts, "STOP LOSS")
		return
	}

	// 2. Проверка Take Profit
	if (e.PositionSide == "LONG" && c.High >= e.TakeProfit) || (e.PositionSide == "SHORT" && c.Low <= e.TakeProfit) {
		e.closePosition(e.TakeProfit, ts, "TAKE PROFIT")
		return
	}

	// 3. Логика безубытка (BE)
	progress := 0.0
	if e.PositionSide == "LONG" {
		progress = (c.Close - e.EntryPrice) / (e.TakeProfit - e.EntryPrice)
	} else {
		progress = (e.EntryPrice - c.Close) / (e.EntryPrice - e.TakeProfit)
	}

	if progress >= 0.5 && !e.IsBE {
		e.IsBE = true
		e.StopLoss = e.EntryPrice // Перенос в БУ
		fmt.Printf("🛡️ [BE] Стоп перенесен в безубыток по цене %.2f\n", e.StopLoss)
	}
}

func (e *TradingEngine) closePosition(exitPrice float64, ts int64, reason string) {
	// Расчет результатов
	pips := 0.0
	if e.PositionSide == "LONG" {
		pips = exitPrice - e.EntryPrice
	} else {
		pips = e.EntryPrice - exitPrice
	}

	percent := (pips / e.EntryPrice) * 100
	rawPnl := pips * e.PositionQty

	// Комиссия (вход + выход)
	comm := (e.EntryPrice * e.PositionQty * e.Cfg.CommissionPerSide) + (exitPrice * e.PositionQty * e.Cfg.CommissionPerSide)
	netPnl := rawPnl - comm

	e.CurrentCapital += netPnl

	// ВЫВОД В КОНСОЛЬ
	color := "🟢"
	if netPnl < 0 {
		color = "🔴"
	}
	fmt.Printf("\n🏁 [ВЫХОД] %s %s\n", color, time.Unix(ts/1000, 0).Format("15:04:05"))
	fmt.Printf("│ Причина:   %s\n", reason)
	fmt.Printf("│ Цена вых:  %.2f\n", exitPrice)
	fmt.Printf("│ Изменение: %.2f пт. (%.2f%%)\n", pips, percent)
	fmt.Printf("│ Профит:    %.2f USDT (с учетом комис.)\n", netPnl)
	fmt.Printf("│ Капитал:   %.2f USDT\n", e.CurrentCapital)
	fmt.Println("└──────────────────────────────────────────")

	e.InPosition = false
}
