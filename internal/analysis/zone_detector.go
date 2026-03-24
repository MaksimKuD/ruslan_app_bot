package analysis

import (
	"math"
	"rus_backtest/internal/config"
	"rus_backtest/internal/models"
	"rus_backtest/pkg/data"
)

type ZoneDetector struct {
	cfg     *config.Config
	zones   []*models.Zone
	candles []data.Candle
}

func NewZoneDetector(cfg *config.Config) *ZoneDetector {
	return &ZoneDetector{
		cfg:   cfg,
		zones: make([]*models.Zone, 0),
	}
}

func (zd *ZoneDetector) FindZones(candles []data.Candle) []*models.Zone {
	zones := make([]*models.Zone, 0)
	if len(candles) < zd.cfg.ZoneMinBars+2 {
		return zones
	}

	for i := zd.cfg.ZoneMinBars; i < len(candles); i++ {
		zone := zd.detectConsolidation(candles, i-zd.cfg.ZoneMinBars, i)
		if zone != nil {
			if zd.checkZoneBreakout(zone, candles, i) {
				zones = append(zones, zone)
			}
		}
	}
	return zones
}

func (zd *ZoneDetector) CheckZoneBounce(zone *models.Zone, candles []data.Candle, currentIdx int) bool {
	if currentIdx >= len(candles) {
		return false
	}
	currentCandle := candles[currentIdx]
	if currentCandle.TimestampMs <= zone.FormedAt {
		return false
	}
	inZone := currentCandle.Low <= zone.TopPrice && currentCandle.High >= zone.BottomPrice
	avgVolume := zd.calculateAvgVolume(candles, currentIdx-10, currentIdx-1)
	hasVolume := currentCandle.Volume > avgVolume*1.5
	return inZone && hasVolume
}

func (zd *ZoneDetector) CheckConsolidationNearZone(zone *models.Zone, candles []data.Candle, currentIdx int) bool {
	if currentIdx < 6 {
		return false
	}
	consolidationBars := 0
	for i := currentIdx - 6; i < currentIdx; i++ {
		if i < 0 {
			continue
		}
		candle := candles[i]
		if candle.High >= zone.BottomPrice-zone.BottomPrice*0.005 &&
			candle.Low <= zone.TopPrice+zone.TopPrice*0.005 {
			consolidationBars++
		}
	}
	return consolidationBars >= 4
}

func (zd *ZoneDetector) detectConsolidation(candles []data.Candle, start, end int) *models.Zone {
	if start < 0 || end >= len(candles) {
		return nil
	}
	maxPrice := 0.0
	minPrice := math.MaxFloat64

	for i := start; i <= end; i++ {
		candle := candles[i]
		if candle.High > maxPrice {
			maxPrice = candle.High
		}
		if candle.Low < minPrice {
			minPrice = candle.Low
		}
	}

	zoneRange := maxPrice - minPrice
	avgPrice := (maxPrice + minPrice) / 2

	if zoneRange/avgPrice > 0.005 {
		return nil
	}

	return &models.Zone{
		TopPrice:    maxPrice,
		BottomPrice: minPrice,
		BarsInZone:  end - start + 1,
		FormedAt:    candles[end].TimestampMs,
	}
}

func (zd *ZoneDetector) checkZoneBreakout(zone *models.Zone, candles []data.Candle, breakoutIdx int) bool {
	if breakoutIdx+1 >= len(candles) {
		return false
	}
	breakoutCandle := candles[breakoutIdx+1]
	avgVolume := zd.calculateAvgVolume(candles, breakoutIdx-10, breakoutIdx-1)
	volumeRatio := breakoutCandle.Volume / avgVolume

	if volumeRatio < zd.cfg.ZoneVolumeThreshold {
		return false
	}
	zone.ExitVolume = volumeRatio

	zoneSize := zone.TopPrice - zone.BottomPrice
	if breakoutCandle.Close > zone.TopPrice+zoneSize*zd.cfg.ZoneExitMultiplier {
		zone.IsBuyerZone = true
		return true
	} else if breakoutCandle.Close < zone.BottomPrice-zoneSize*zd.cfg.ZoneExitMultiplier {
		zone.IsSellerZone = true
		return true
	}
	return false
}

func (zd *ZoneDetector) calculateAvgVolume(candles []data.Candle, start, end int) float64 {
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
		sum += candles[i].Volume
		count++
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}
