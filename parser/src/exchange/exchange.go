package exchange

import (
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "strconv"
    "time"
)

// TickerData - структура с ценой
type TickerData struct {
    Symbol string  `json:"symbol"`
    Price  float64 `json:"price"`
    Bid    float64 `json:"bid"`
    Ask    float64 `json:"ask"`
    Volume float64 `json:"volume_24h"`
}

// BinanceTicker - ответ от Binance
type BinanceTicker struct {
    Symbol      string `json:"symbol"`
    LastPrice   string `json:"lastPrice"`
    BidPrice    string `json:"bidPrice"`
    AskPrice    string `json:"askPrice"`
    QuoteVolume string `json:"quoteVolume"`
}

// FetchPrices - получает цены с Binance
func FetchPrices(symbols []string) ([]TickerData, error) {
    log.Printf("📊 Запрос цен для: %v", symbols)

    // Запрос к Binance API
    url := "https://api.binance.com/api/v3/ticker/24hr"
    
    client := &http.Client{
        Timeout: 10 * time.Second,
    }
    
    resp, err := client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %w", err)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("ошибка чтения: %w", err)
    }

    var allTickers []BinanceTicker
    if err := json.Unmarshal(body, &allTickers); err != nil {
        return nil, fmt.Errorf("ошибка парсинга: %w", err)
    }

    // Создаем map для быстрого поиска
    tickerMap := make(map[string]BinanceTicker)
    for _, t := range allTickers {
        tickerMap[t.Symbol] = t
    }

    var result []TickerData
    for _, symbol := range symbols {
        ticker, exists := tickerMap[symbol]
        if !exists {
            log.Printf("⚠️ Символ %s не найден", symbol)
            continue
        }

        price, _ := strconv.ParseFloat(ticker.LastPrice, 64)
        bid, _ := strconv.ParseFloat(ticker.BidPrice, 64)
        ask, _ := strconv.ParseFloat(ticker.AskPrice, 64)
        volume, _ := strconv.ParseFloat(ticker.QuoteVolume, 64)

        result = append(result, TickerData{
            Symbol: symbol,
            Price:  price,
            Bid:    bid,
            Ask:    ask,
            Volume: volume,
        })
    }

    log.Printf("✅ Получено цен: %d", len(result))
    return result, nil
}