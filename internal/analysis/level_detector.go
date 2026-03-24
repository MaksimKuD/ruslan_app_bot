package analysis

import (
    "fmt"
    "math"
    "rus_backtest/internal/config"
    "rus_backtest/internal/models"
    "rus_backtest/pkg/data"
)

type LevelDetector struct {
    cfg          *config.Config
    levels       []*models.HorizontalLevel
    candles      []data.Candle
    roundNumbers []float64
}

func NewLevelDetector(cfg *config.Config) *LevelDetector {
    roundNumbers := []float64{}
    for i := 1; i <= 100; i++ {
        roundNumbers = append(roundNumbers, float64(i*1000))
        roundNumbers = append(roundNumbers, float64(i*100))
        roundNumbers = append(roundNumbers, float64(i*10))
    }
    return &LevelDetector{
        cfg:          cfg,
        levels:       make([]*models.HorizontalLevel, 0),
        roundNumbers: roundNumbers,
    }
}

func (ld *LevelDetector) UpdateCandles(candles []data.Candle) {
    ld.candles = candles
}

func (ld *LevelDetector) FindHorizontalLevels(startIdx, endIdx int) []*models.HorizontalLevel {
    fmt.Printf("🔍 FindHorizontalLevels: start=%d, end=%d, candles=%d\n", startIdx, endIdx, len(ld.candles))
    
    levels := make([]*models.HorizontalLevel, 0)
    priceHits := make(map[float64]int)

    for i := startIdx; i <= endIdx && i < len(ld.candles); i++ {
        if i%1000 == 0 {
            fmt.Printf("   Поиск уровней: %d/%d\n", i, endIdx)
        }
        candle := ld.candles[i]
        roundedHigh := ld.roundToLevel(candle.High)
        roundedLow := ld.roundToLevel(candle.Low)
        roundedClose := ld.roundToLevel(candle.Close)
        
        priceHits[roundedHigh]++
        priceHits[roundedLow]++
        priceHits[roundedClose]++
    }

    fmt.Printf("   Найдено уникальных цен: %d\n", len(priceHits))
    
    count := 0
    for price, hits := range priceHits {
        if hits >= 2 {
            count++
            level := &models.HorizontalLevel{
                Price:      price,
                Strength:   hits,
                RoundValue: ld.isRoundNumber(price),
                LastTouch:  ld.candles[endIdx].TimestampMs,
            }
            ld.classifyLevel(level, startIdx, endIdx)
            levels = append(levels, level)
        }
    }
    
    fmt.Printf("   Создано уровней: %d\n", len(levels))
    return levels
}

func (ld *LevelDetector) FindImpulsiveLevels(candles []data.Candle, lookback int) []*models.HorizontalLevel {
    impulsiveLevels := make([]*models.HorizontalLevel, 0)
    if len(candles) < lookback+2 {
        return impulsiveLevels
    }

    for i := len(candles) - lookback; i < len(candles); i++ {
        if i < 1 {
            continue
        }
        candle := candles[i]
        prevCandle := candles[i-1]
        bodySize := math.Abs(candle.Close - candle.Open)
        avgBodySize := ld.calculateAvgBodySize(candles, i-10, i-1)

        if bodySize > avgBodySize*2 {
            if math.Abs(candle.Low-prevCandle.Low) < avgBodySize*0.3 {
                level := &models.HorizontalLevel{
                    Price:      ld.roundToLevel(candle.Low),
                    Strength:   1,
                    Impulsive:  true,
                    RoundValue: ld.isRoundNumber(candle.Low),
                    LastTouch:  candle.TimestampMs,
                }
                ld.classifyLevel(level, i-5, i)
                impulsiveLevels = append(impulsiveLevels, level)
            }
            if math.Abs(candle.High-prevCandle.High) < avgBodySize*0.3 {
                level := &models.HorizontalLevel{
                    Price:      ld.roundToLevel(candle.High),
                    Strength:   1,
                    Impulsive:  true,
                    RoundValue: ld.isRoundNumber(candle.High),
                    LastTouch:  candle.TimestampMs,
                }
                ld.classifyLevel(level, i-5, i)
                impulsiveLevels = append(impulsiveLevels, level)
            }
        }
    }
    return impulsiveLevels
}

func (ld *LevelDetector) CheckApproach(level float64, candles []data.Candle, currentIdx int) (int, bool) {
    if currentIdx < 2 {
        return 0, false
    }
    approachCount := 0
    threshold := level * ld.cfg.LevelTouchThreshold

    startIdx := int(math.Max(0, float64(currentIdx-20)))
    for i := currentIdx - 1; i >= startIdx; i-- {
        candle := candles[i]
        touched := math.Abs(candle.High-level) <= threshold ||
            math.Abs(candle.Low-level) <= threshold ||
            math.Abs(candle.Close-level) <= threshold
        if touched {
            approachCount++
        }
    }
    rapidApproach := ld.isRapidApproach(level, candles, currentIdx)
    return approachCount, rapidApproach
}

func (ld *LevelDetector) CheckConsolidation(level float64, candles []data.Candle, currentIdx int) bool {
    if currentIdx < ld.cfg.ConsolidationBars {
        return false
    }
    threshold := level * ld.cfg.LevelTouchThreshold
    consolidationBars := 0

    startIdx := int(math.Max(0, float64(currentIdx-ld.cfg.ConsolidationBars)))
    for i := startIdx; i < currentIdx; i++ {
        if math.Abs(candles[i].Close-level) < threshold*5 {
            consolidationBars++
        }
    }
    return consolidationBars >= ld.cfg.ConsolidationBars-1
}

func (ld *LevelDetector) IsRoundNumber(price float64) bool {
    return ld.isRoundNumber(price)
}

func (ld *LevelDetector) roundToLevel(price float64) float64 {
    threshold := price * ld.cfg.LevelTouchThreshold
    if threshold == 0 {
        return price
    }
    return math.Round(price/threshold) * threshold
}

func (ld *LevelDetector) isRoundNumber(price float64) bool {
    for _, roundNum := range ld.roundNumbers {
        if math.Abs(price-roundNum) < price*0.001 {
            return true
        }
    }
    return false
}

func (ld *LevelDetector) classifyLevel(level *models.HorizontalLevel, startIdx, endIdx int) {
    if endIdx >= len(ld.candles) || startIdx < 0 {
        return
    }
    wasSupport := false
    wasResistance := false

    for i := startIdx; i <= endIdx; i++ {
        candle := ld.candles[i]
        threshold := level.Price * ld.cfg.LevelTouchThreshold

        if candle.Low > level.Price-threshold && candle.High < level.Price+threshold {
            if candle.Close > candle.Open && candle.Close > level.Price {
                wasResistance = true
            } else if candle.Close < candle.Open && candle.Close < level.Price {
                wasSupport = true
            }
        }
    }

    if wasSupport && wasResistance {
        level.Type = models.MirrorLevel
    } else if level.Impulsive {
        level.Type = models.ReversalLevel
    } else {
        level.Type = models.LimitLevel
    }
    level.IsSupport = wasSupport
    level.IsResistance = wasResistance
}

func (ld *LevelDetector) calculateAvgBodySize(candles []data.Candle, start, end int) float64 {
    if start < 0 {
        start = 0
    }
    if end >= len(candles) {
        end = len(candles) - 1
    }
    if start >= end {
        return 0
    }
    sum := 0.0
    count := 0
    for i := start; i <= end; i++ {
        sum += math.Abs(candles[i].Close - candles[i].Open)
        count++
    }
    if count == 0 {
        return 0
    }
    return sum / float64(count)
}

func (ld *LevelDetector) isRapidApproach(level float64, candles []data.Candle, currentIdx int) bool {
    if currentIdx < ld.cfg.MaxApproachCandles {
        return false
    }
    startIdx := int(math.Max(0, float64(currentIdx-ld.cfg.MaxApproachCandles)))
    startPrice := candles[startIdx].Close
    currentPrice := candles[currentIdx-1].Close
    priceChange := math.Abs(currentPrice - startPrice)
    avgCandleRange := ld.calculateAvgBodySize(candles, startIdx, currentIdx-1)
    
    if avgCandleRange == 0 {
        return false
    }
    return priceChange > avgCandleRange*float64(ld.cfg.MaxApproachCandles)*0.7
}
