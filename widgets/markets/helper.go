package markets

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"strings"
)

var currencyToSymbol = map[string]string{
	"USD": "$",
	"EUR": "€",
	"JPY": "¥",
	"CAD": "C$",
	"AUD": "A$",
	"GBP": "£",
	"CHF": "Fr",
	"NZD": "N$",
	"INR": "₹",
	"BRL": "R$",
	"RUB": "₽",
	"TRY": "₺",
	"ZAR": "R",
	"CNY": "¥",
	"KRW": "₩",
	"HKD": "HK$",
	"SGD": "S$",
	"SEK": "kr",
	"NOK": "kr",
	"DKK": "kr",
	"PLN": "zł",
	"PHP": "₱",
}

type marketResponseJson struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Currency           string  `json:"currency"`
				Symbol             string  `json:"symbol"`
				RegularMarketPrice float64 `json:"regularMarketPrice"`
				ShortName          string  `json:"shortName"`
				PriceHint          int     `json:"priceHint"`
			} `json:"meta"`
			Indicators struct {
				Quote []struct {
					Close []float64 `json:"close"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error json.RawMessage `json:"error"`
	} `json:"chart"`
}

func fetchMarketsDataFromYahoo(ctx context.Context, symbols []string, chartDataPoints int) ([]MarketInfo, error) {
	urls := make([]string, 0, len(symbols))
	cleanSymbols := make([]string, 0, len(symbols))
	for _, symbol := range symbols {
		if symbol != "" {
			trimmed := strings.TrimSpace(symbol)
			urls = append(urls, fmt.Sprintf("https://query1.finance.yahoo.com/v8/finance/chart/%s?range=1mo&interval=1d", trimmed))
			cleanSymbols = append(cleanSymbols, trimmed)
		}
	}

	jsonDecoder := func(index int, resp *http.Response) (marketResponseJson, error) {
		var marketResp marketResponseJson
		err := json.NewDecoder(resp.Body).Decode(&marketResp)
		if err != nil {
			return marketResp, fmt.Errorf("failed decoding JSON for %s: %w", cleanSymbols[index], err)
		}
		return marketResp, nil
	}

	marketChartPoints := chartDataPoints
	if marketChartPoints <= 1 {
		marketChartPoints = 21 // Default fallback
	}

	transformer := func(index int, marketResp marketResponseJson) (MarketInfo, error) {
		if (marketResp.Chart.Error != nil && string(marketResp.Chart.Error) != "null") || len(marketResp.Chart.Result) == 0 {
			errMsg := "no data in JSON response"
			if marketResp.Chart.Error != nil && string(marketResp.Chart.Error) != "null" {
				errMsg = fmt.Sprintf("API error: %s", string(marketResp.Chart.Error))
			}
			return MarketInfo{}, fmt.Errorf("no data for symbol %s (%s)", cleanSymbols[index], errMsg)
		}
		result := &marketResp.Chart.Result[0]
		prices := result.Indicators.Quote[0].Close
		if len(prices) > marketChartPoints {
			prices = prices[len(prices)-marketChartPoints:]
		}

		previousPrice := result.Meta.RegularMarketPrice
		if len(prices) >= 2 && prices[len(prices)-2] != 0 {
			previousPrice = prices[len(prices)-2]
		}

		currency, exists := currencyToSymbol[strings.ToUpper(result.Meta.Currency)]
		if !exists {
			currency = result.Meta.Currency
		}

		mi := MarketInfo{
			Symbol:         result.Meta.Symbol,
			Name:           result.Meta.ShortName,
			Currency:       currency,
			Price:          result.Meta.RegularMarketPrice,
			PriceHint:      result.Meta.PriceHint,
			PercentChange:  percentChange(result.Meta.RegularMarketPrice, previousPrice),
			SvgChartPoints: utils.GenerateSparklineSVG(prices, 100, 50),
			SymbolLink:     fmt.Sprintf("https://finance.yahoo.com/quote/%s", cleanSymbols[index]),
			ChartLink:      fmt.Sprintf("https://finance.yahoo.com/quote/%s", cleanSymbols[index]),
		}
		return mi, nil
	}

	responses, errs := utils.NewParallelRequestManager[marketResponseJson, MarketInfo]().
		WithURLs(urls).
		SetDefaultHeaders().
		WithDecoder(jsonDecoder).
		WithTransformer(transformer).
		Execute(ctx)

	var markets []MarketInfo
	var allErrors []string

	for i, err := range errs {
		if err != nil {
			allErrors = append(allErrors, fmt.Sprintf("symbol %s: %v", cleanSymbols[i], err))
		} else {
			markets = append(markets, responses[i])
		}
	}

	if len(allErrors) > 0 {
		fmt.Println("Errors fetching market data:", strings.Join(allErrors, "; "))
		if len(markets) == 0 {
			return nil, errors.New("all market data fetches failed")
		}
	}

	return markets, nil
}

func percentChange(current, previous float64) float64 {
	if previous == 0 {
		return 0
	}
	return ((current - previous) / previous) * 100
}
