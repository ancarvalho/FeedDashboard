package crypto

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const binanceAPIBase = "https://api.binance.com/api/v3"
const coinbaseAPIBase = "https://api.coinbase.com/v2"
const bybitAPIBase = "https://api.bybit.com/v5/market"

type binanceTickerResponse struct {
	Symbol             string `json:"symbol"`
	PriceChangePercent string `json:"priceChangePercent"`
	LastPrice          string `json:"lastPrice"`
	QuoteVolume        string `json:"quoteVolume"`
}

type coinbasePriceResponse struct {
	Data struct {
		Amount string `json:"amount"`
	} `json:"data"`
}

type bybitTickerResponse struct {
	Result struct {
		List []struct {
			Symbol       string `json:"symbol"`
			LastPrice    string `json:"lastPrice"`
			Price24hPcnt string `json:"price24hPcnt"`
			Turnover24h  string `json:"turnover24h"`
		} `json:"list"`
	} `json:"result"`
}

type fetchRequest struct {
	Source     string
	Symbol     string
	BaseAsset  string
	QuoteAsset string
}

func parseSymbolText(text string) ([]fetchRequest, error) {
	lines := strings.Split(text, "\n")
	var requests []fetchRequest
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		parts := strings.SplitN(trimmed, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid format for line: '%s'. Expected 'source:SYMBOL'", trimmed)
		}
		source := strings.ToLower(strings.TrimSpace(parts[0]))
		symbol := strings.ToUpper(strings.TrimSpace(parts[1]))

		var base, quote string

		if source == "coinbase" {
			pair := strings.SplitN(symbol, "-", 2)
			if len(pair) == 2 {
				base, quote = pair[0], pair[1]
			}
		} else {
			if strings.HasSuffix(symbol, "USDT") {
				base = strings.TrimSuffix(symbol, "USDT")
				quote = "USDT"
			} else if strings.HasSuffix(symbol, "BUSD") {
				base = strings.TrimSuffix(symbol, "BUSD")
				quote = "BUSD"
			} else if strings.HasSuffix(symbol, "USD") {
				base = strings.TrimSuffix(symbol, "USD")
				quote = "USD"
			}
		}

		if base == "" {
			base = symbol
		}

		requests = append(requests, fetchRequest{
			Source:     source,
			Symbol:     symbol,
			BaseAsset:  base,
			QuoteAsset: quote,
		})
	}
	return requests, nil
}

func fetchAllCryptoData(ctx context.Context, requests []fetchRequest) ([]CryptoInfo, error) {
	processor := func(ctx context.Context, idx int, req fetchRequest) (CryptoInfo, error) {
		switch req.Source {
		case "binance":
			return fetchBinanceTicker(ctx, req)
		case "coinbase":
			return fetchCoinbaseTicker(ctx, req)
		case "bybit":
			return fetchBybitTicker(ctx, req)
		default:
			return CryptoInfo{}, fmt.Errorf("unsupported source: %s", req.Source)
		}
	}

	results, errs := utils.NewParallelManager[fetchRequest, CryptoInfo]().
		WithInputs(requests).
		WithProcessor(processor).
		WithMaxWorkers(10).
		Execute(ctx)

	var coins []CryptoInfo
	var fetchErrors []string
	for i, err := range errs {
		if err != nil {
			fetchErrors = append(fetchErrors, fmt.Sprintf("%s: %v", requests[i].Symbol, err))
		} else {
			coins = append(coins, results[i])
		}
	}

	if len(fetchErrors) > 0 {
		return coins, fmt.Errorf("partial failure: %s", strings.Join(fetchErrors, "; "))
	}
	return coins, nil
}

func fetchBinanceTicker(ctx context.Context, req fetchRequest) (CryptoInfo, error) {
	url := fmt.Sprintf("%s/ticker/24hr?symbol=%s", binanceAPIBase, req.Symbol)
	decoder := func(i int, r *http.Response) (binanceTickerResponse, error) {
		var data binanceTickerResponse
		return data, json.NewDecoder(r.Body).Decode(&data)
	}
	ticker, err := utils.NewParallelRequestManager[binanceTickerResponse, binanceTickerResponse]().
		WithURL(url).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return CryptoInfo{}, err
	}

	price, _ := strconv.ParseFloat(ticker.LastPrice, 64)
	change, _ := strconv.ParseFloat(ticker.PriceChangePercent, 64)
	volume, _ := strconv.ParseFloat(ticker.QuoteVolume, 64)

	return CryptoInfo{
		Symbol:     req.Symbol,
		BaseAsset:  req.BaseAsset,
		QuoteAsset: req.QuoteAsset,
		Price:      price,
		Change24h:  change,
		Volume24h:  volume,
		Source:     "Binance",
	}, nil
}

func fetchCoinbaseTicker(ctx context.Context, req fetchRequest) (CryptoInfo, error) {
	url := fmt.Sprintf("%s/prices/%s/spot", coinbaseAPIBase, req.Symbol)
	decoder := func(i int, r *http.Response) (coinbasePriceResponse, error) {
		var data coinbasePriceResponse
		return data, json.NewDecoder(r.Body).Decode(&data)
	}
	priceData, err := utils.NewParallelRequestManager[coinbasePriceResponse, coinbasePriceResponse]().
		WithURL(url).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return CryptoInfo{}, err
	}

	price, _ := strconv.ParseFloat(priceData.Data.Amount, 64)
	return CryptoInfo{
		Symbol:     req.Symbol,
		BaseAsset:  req.BaseAsset,
		QuoteAsset: req.QuoteAsset,
		Price:      price,
		Source:     "Coinbase",
	}, nil
}

func fetchBybitTicker(ctx context.Context, req fetchRequest) (CryptoInfo, error) {
	url := fmt.Sprintf("%s/tickers?category=spot&symbol=%s", bybitAPIBase, req.Symbol)
	decoder := func(i int, r *http.Response) (bybitTickerResponse, error) {
		var data bybitTickerResponse
		return data, json.NewDecoder(r.Body).Decode(&data)
	}
	tickerData, err := utils.NewParallelRequestManager[bybitTickerResponse, bybitTickerResponse]().
		WithURL(url).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return CryptoInfo{}, err
	}
	if len(tickerData.Result.List) == 0 {
		return CryptoInfo{}, errors.New("symbol not found on Bybit")
	}
	ticker := tickerData.Result.List[0]

	price, _ := strconv.ParseFloat(ticker.LastPrice, 64)
	changeDecimal, _ := strconv.ParseFloat(ticker.Price24hPcnt, 64)
	volume, _ := strconv.ParseFloat(ticker.Turnover24h, 64)

	return CryptoInfo{
		Symbol:     req.Symbol,
		BaseAsset:  req.BaseAsset,
		QuoteAsset: req.QuoteAsset,
		Price:      price,
		Change24h:  changeDecimal * 100,
		Volume24h:  volume,
		Source:     "Bybit",
	}, nil
}
