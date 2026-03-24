package bybit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"rus_backtest/internal/app/trading"
	"rus_backtest/pkg/data"
	"rus_backtest/pkg/indicators"

	"github.com/gorilla/websocket"
)

type DataProvider struct {
	engine   *trading.TradingEngine
	symbol   string
	interval string
	mu       sync.Mutex
	history  []data.Candle
}

func NewDataProvider(engine *trading.TradingEngine, symbol, interval string) *DataProvider {
	return &DataProvider{
		engine:   engine,
		symbol:   symbol,
		interval: interval,
		history:  make([]data.Candle, 0),
	}
}

func (p *DataProvider) Start() {
	// 1. Прогрев (загружаем 300 свечей для индикаторов)
	p.warmup(300)
	// 2. Запуск WebSocket
	p.runLiveStream()
}

func (p *DataProvider) warmup(limit int) {
	fmt.Printf("⏳ Загрузка истории %s (%s ТФ)...\n", p.symbol, p.interval)
	url := fmt.Sprintf("https://api.bybit.com/v5/market/kline?category=linear&symbol=%s&interval=%s&limit=%d", p.symbol, p.interval, limit)

	resp, _ := http.Get(url)
	defer resp.Body.Close()
	var res struct{ Result struct{ List [][]string } }
	json.NewDecoder(resp.Body).Decode(&res)

	for i := len(res.Result.List) - 1; i >= 0; i-- {
		p.history = append(p.history, parseCandle(res.Result.List[i]))
	}
	fmt.Println("✅ Прогрев завершен.")
}

func (p *DataProvider) runLiveStream() {
	conn, _, _ := websocket.DefaultDialer.Dial("wss://stream.bybit.com/v5/public/linear", nil)
	subMsg := map[string]interface{}{"op": "subscribe", "args": []string{"kline." + p.interval + "." + p.symbol}}
	conn.WriteJSON(subMsg)

	for {
		_, msg, _ := conn.ReadMessage()
		var raw map[string]interface{}
		json.Unmarshal(msg, &raw)

		if d, ok := raw["data"].([]interface{}); ok {
			k := d[0].(map[string]interface{})
			if k["confirm"].(bool) {
				newCandle := data.Candle{
					Open: atof(k["open"]), High: atof(k["high"]),
					Low: atof(k["low"]), Close: atof(k["close"]),
				}
				ts := int64(k["end"].(float64))
				p.processLive(newCandle, ts)
			}
		}
	}
}

func (p *DataProvider) processLive(c data.Candle, ts int64) {
	p.mu.Lock()
	p.history = append(p.history, c)
	if len(p.history) > 400 {
		p.history = p.history[1:]
	}

	// 1. Создаем слайс только для цен закрытия
	closes := make([]float64, len(p.history))
	for i, candle := range p.history {
		closes[i] = candle.Close
	}

	hist := make([]data.Candle, len(p.history))
	copy(hist, p.history)
	p.mu.Unlock()

	// 2. Передаем 'closes' (слайс float64) в EMA и RSI
	// А в ATR передаем 'hist' (слайс Candle), так как ATR нужны High, Low и Close
	ema := indicators.CalculateEMA(closes, p.engine.Cfg.EMALength)
	rsi := indicators.CalculateRSI(closes, p.engine.Cfg.RSILength)
	atr := indicators.CalculateATR(hist, p.engine.Cfg.ATRLength)

	if len(ema) > 0 && len(rsi) > 1 && len(atr) > 0 {
		p.engine.ProcessCandle(c, ema[len(ema)-1], rsi[len(rsi)-1], atr[len(atr)-1], rsi[len(rsi)-2], ts)
	}
}

func parseCandle(s []string) data.Candle {
	o, _ := strconv.ParseFloat(s[1], 64)
	h, _ := strconv.ParseFloat(s[2], 64)
	l, _ := strconv.ParseFloat(s[3], 64)
	c, _ := strconv.ParseFloat(s[4], 64)
	return data.Candle{Open: o, High: h, Low: l, Close: c}
}

func atof(v interface{}) float64 {
	f, _ := strconv.ParseFloat(v.(string), 64)
	return f
}
