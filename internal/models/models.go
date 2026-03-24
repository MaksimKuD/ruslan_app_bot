package models

// LevelType тип уровня
type LevelType string

const (
    LimitLevel    LevelType = "LIMIT"    // Лимитный уровень
    ReversalLevel LevelType = "REVERSAL" // Разворотный уровень
    MirrorLevel   LevelType = "MIRROR"   // Зеркальный уровень
    RecoveryLevel LevelType = "RECOVERY" // Уровень попытки восстановления
)

// HorizontalLevel представляет горизонтальный уровень
type HorizontalLevel struct {
    Price        float64
    Type         LevelType
    Strength     int   // Количество касаний
    IsSupport    bool  // Был поддержкой
    IsResistance bool  // Был сопротивлением
    FirstTouch   int64 // Время первого касания
    LastTouch    int64 // Время последнего касания
    RoundValue   bool  // Круглое значение
    Impulsive    bool  // Импульсный характер
}

// TrendLine представляет трендовую линию
type TrendLine struct {
    StartIndex int
    EndIndex   int
    StartPrice float64
    EndPrice   float64
    Touches    int  // Количество касаний
    IsGlobal   bool // Глобальный тренд
    IsLocal    bool // Локальный тренд
}

// Zone представляет зону покупателей/продавцов
type Zone struct {
    TopPrice     float64
    BottomPrice  float64
    EntryVolume  float64 // Объем на входе
    ExitVolume   float64 // Объем на выходе
    BarsInZone   int     // Свечей в зоне
    FormedAt     int64   // Время формирования
    IsBuyerZone  bool    // Зона покупателей
    IsSellerZone bool    // Зона продавцов
}

// TradeSetup представляет торговый сигнал
type TradeSetup struct {
    Type       string     // "BOUNCE", "BREAKOUT", "ZONE_BOUNCE"
    Direction  string     // "LONG", "SHORT"
    Level      float64    // Цена уровня
    EntryZone  [2]float64 // Диапазон входа (низ, верх)
    StopLoss   float64
    TakeProfit float64
    Confidence float64 // Уверенность 0-1
    IsScalp    bool    // Скальперская сделка
    IsSwing    bool    // Свинговая сделка
    Timestamp  int64
}
