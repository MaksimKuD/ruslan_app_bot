package analysis

import (
    "math"
    "rus_backtest/internal/models"
    "rus_backtest/pkg/data"
)

type TrendDetector struct {
    globalTrend *models.TrendLine
    localTrend  *models.TrendLine
    candles     []data.Candle
}

func NewTrendDetector() *TrendDetector {
    return &TrendDetector{}
}

func (td *TrendDetector) FindTrendLines(candles []data.Candle, isGlobal bool) []*models.TrendLine {
    lines := make([]*models.TrendLine, 0)
    if len(candles) < 10 {
        return lines
    }
    uptrends := td.findUptrends(candles)
    downtrends := td.findDowntrends(candles)
    lines = append(lines, uptrends...)
    lines = append(lines, downtrends...)
    
    for _, line := range lines {
        line.IsGlobal = isGlobal
        line.IsLocal = !isGlobal
    }
    return lines
}

func (td *TrendDetector) CheckBreakout(line *models.TrendLine, candles []data.Candle, currentIdx int) bool {
    if currentIdx >= len(candles) || line.Touches < 3 {
        return false
    }
    currentCandle := candles[currentIdx]
    expectedPrice := td.calculateLinePrice(line, currentIdx)

    if line.EndPrice > line.StartPrice {
        if currentCandle.Close < expectedPrice && currentCandle.Low < expectedPrice {
            return true
        }
    } else {
        if currentCandle.Close > expectedPrice && currentCandle.High > expectedPrice {
            return true
        }
    }
    return false
}

func (td *TrendDetector) findUptrends(candles []data.Candle) []*models.TrendLine {
    lines := make([]*models.TrendLine, 0)
    lows := td.findLocalMins(candles)

    for i := 0; i < len(lows)-1; i++ {
        for j := i + 1; j < len(lows); j++ {
            line := &models.TrendLine{
                StartIndex: lows[i].Index,
                StartPrice: lows[i].Price,
                EndIndex:   lows[j].Index,
                EndPrice:   lows[j].Price,
            }
            slope := (line.EndPrice - line.StartPrice) / float64(line.EndIndex-line.StartIndex)
            if slope < 0 || slope > 10 {
                continue
            }
            touches := td.countTouches(line, candles)
            if touches >= 2 {
                line.Touches = touches
                lines = append(lines, line)
            }
        }
    }
    return lines
}

func (td *TrendDetector) findDowntrends(candles []data.Candle) []*models.TrendLine {
    lines := make([]*models.TrendLine, 0)
    highs := td.findLocalMaxs(candles)

    for i := 0; i < len(highs)-1; i++ {
        for j := i + 1; j < len(highs); j++ {
            line := &models.TrendLine{
                StartIndex: highs[i].Index,
                StartPrice: highs[i].Price,
                EndIndex:   highs[j].Index,
                EndPrice:   highs[j].Price,
            }
            slope := (line.EndPrice - line.StartPrice) / float64(line.EndIndex-line.StartIndex)
            if slope > 0 || slope < -10 {
                continue
            }
            touches := td.countTouches(line, candles)
            if touches >= 2 {
                line.Touches = touches
                lines = append(lines, line)
            }
        }
    }
    return lines
}

type extremum struct {
    Index int
    Price float64
}

func (td *TrendDetector) findLocalMins(candles []data.Candle) []extremum {
    mins := make([]extremum, 0)
    for i := 1; i < len(candles)-1; i++ {
        if candles[i].Low < candles[i-1].Low && candles[i].Low < candles[i+1].Low {
            mins = append(mins, extremum{Index: i, Price: candles[i].Low})
        }
    }
    return mins
}

func (td *TrendDetector) findLocalMaxs(candles []data.Candle) []extremum {
    maxs := make([]extremum, 0)
    for i := 1; i < len(candles)-1; i++ {
        if candles[i].High > candles[i-1].High && candles[i].High > candles[i+1].High {
            maxs = append(maxs, extremum{Index: i, Price: candles[i].High})
        }
    }
    return maxs
}

func (td *TrendDetector) countTouches(line *models.TrendLine, candles []data.Candle) int {
    touches := 0
    threshold := line.StartPrice * 0.001

    for i := line.StartIndex; i <= line.EndIndex && i < len(candles); i++ {
        expectedPrice := td.calculateLinePrice(line, i)
        candle := candles[i]
        if math.Abs(candle.High-expectedPrice) <= threshold ||
            math.Abs(candle.Low-expectedPrice) <= threshold ||
            math.Abs(candle.Close-expectedPrice) <= threshold {
            touches++
        }
    }
    return touches
}

func (td *TrendDetector) calculateLinePrice(line *models.TrendLine, index int) float64 {
    if index < line.StartIndex {
        return line.StartPrice
    }
    if index > line.EndIndex {
        return line.EndPrice
    }
    ratio := float64(index-line.StartIndex) / float64(line.EndIndex-line.StartIndex)
    return line.StartPrice + (line.EndPrice-line.StartPrice)*ratio
}
