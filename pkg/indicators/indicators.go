package indicators

import (
    "math"
    "rus_backtest/pkg/data"
)

// CalculateEMA рассчитывает экспоненциальную скользящую среднюю
func CalculateEMA(closes []float64, period int) []float64 {
    ema := make([]float64, len(closes))
    if len(closes) < period {
        return ema
    }
    sum := 0.0
    for i := 0; i < period; i++ {
        sum += closes[i]
    }
    ema[period-1] = sum / float64(period)
    multiplier := 2.0 / (float64(period) + 1.0)
    for i := period; i < len(closes); i++ {
        ema[i] = (closes[i]-ema[i-1])*multiplier + ema[i-1]
    }
    return ema
}

// CalculateRSI рассчитывает RSI
func CalculateRSI(closes []float64, period int) []float64 {
    rsi := make([]float64, len(closes))
    if len(closes) < period+1 {
        return rsi
    }
    
    upSum, downSum := 0.0, 0.0
    for i := 1; i <= period; i++ {
        change := closes[i] - closes[i-1]
        if change > 0 {
            upSum += change
        } else {
            downSum += math.Abs(change)
        }
    }
    
    avgUp := upSum / float64(period)
    avgDown := downSum / float64(period)
    rs := 0.0
    if avgDown != 0 {
        rs = avgUp / avgDown
    }
    rsi[period] = 100.0 - (100.0 / (1.0 + rs))
    
    for i := period + 1; i < len(closes); i++ {
        change := closes[i] - closes[i-1]
        currentUp, currentDown := 0.0, 0.0
        if change > 0 {
            currentUp = change
        } else {
            currentDown = math.Abs(change)
        }
        avgUp = (avgUp*(float64(period)-1) + currentUp) / float64(period)
        avgDown = (avgDown*(float64(period)-1) + currentDown) / float64(period)
        if avgDown == 0 {
            rsi[i] = 100.0
        } else {
            rs = avgUp / avgDown
            rsi[i] = 100.0 - (100.0 / (1.0 + rs))
        }
    }
    return rsi
}

// CalculateATR рассчитывает ATR
func CalculateATR(candles []data.Candle, period int) []float64 {
    atr := make([]float64, len(candles))
    if len(candles) < period {
        return atr
    }
    
    trueRange := func(c data.Candle, prevClose float64) float64 {
        hml := c.High - c.Low
        hmPc := math.Abs(c.High - prevClose)
        lmPc := math.Abs(c.Low - prevClose)
        return math.Max(hml, math.Max(hmPc, lmPc))
    }
    
    sumTR := 0.0
    for i := 1; i <= period; i++ {
        sumTR += trueRange(candles[i], candles[i-1].Close)
    }
    atr[period] = sumTR / float64(period)
    
    for i := period + 1; i < len(candles); i++ {
        prevATR := atr[i-1]
        currentTR := trueRange(candles[i], candles[i-1].Close)
        atr[i] = (prevATR*float64(period-1) + currentTR) / float64(period)
    }
    return atr
}

// MaxInt возвращает максимум из двух int
func MaxInt(a, b int) int {
    if a > b {
        return a
    }
    return b
}
