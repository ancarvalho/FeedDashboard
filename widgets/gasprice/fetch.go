package gasprice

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

type etherscanGasResponse struct {
	Result struct {
		SafeGasPrice    string `json:"SafeGasPrice"`
		ProposeGasPrice string `json:"ProposeGasPrice"`
		FastGasPrice    string `json:"FastGasPrice"`
	} `json:"result"`
}
type etherscanPriceResponse struct {
	Result struct {
		EthUSD string `json:"ethusd"`
	} `json:"result"`
}
type mempoolFeesResponse struct {
	FastestFee  float64 `json:"fastestFee"`
	HalfHourFee float64 `json:"halfHourFee"`
	HourFee     float64 `json:"hourFee"`
}
type solanaFeeResponse struct {
	Jsonrpc string `json:"jsonrpc"`
	Result  []struct {
		Slot              int   `json:"slot"`
		PrioritizationFee int64 `json:"prioritizationFee"`
	} `json:"result"`
	ID int `json:"id"`
}
type coingeckoPriceResponse map[string]map[string]float64

func fetchEthGas(ctx context.Context) (NetworkGP, error) {
	gasUrl := "https://api.etherscan.io/v2/api?module=gastracker&action=gasoracle&chainid=1"
	priceUrl := "https://api.coingecko.com/api/v3/simple/price?ids=ethereum&vs_currencies=usd"

	gasResp, err := utils.NewParallelRequestManager[etherscanGasResponse, etherscanGasResponse]().
		WithURL(gasUrl).
		WithDecoder(func(i int, r *http.Response) (etherscanGasResponse, error) {
			var d etherscanGasResponse
			err := json.NewDecoder(r.Body).Decode(&d)
			return d, err
		}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, fmt.Errorf("etherscan gas: %w", err)
	}

	prices, err := utils.NewParallelRequestManager[coingeckoPriceResponse, coingeckoPriceResponse]().WithURL(priceUrl).WithDecoder(func(i int, r *http.Response) (coingeckoPriceResponse, error) {
		var d coingeckoPriceResponse
		json.NewDecoder(r.Body).Decode(&d)
		return d, nil
	}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, err
	}
	ethPrice := prices["ethereum"]["usd"]

	safeGwei, _ := strconv.ParseFloat(gasResp.Result.SafeGasPrice, 64)
	propGwei, _ := strconv.ParseFloat(gasResp.Result.ProposeGasPrice, 64)
	fastGwei, _ := strconv.ParseFloat(gasResp.Result.FastGasPrice, 64)

	const gasLimit = 21000

	return NetworkGP{
		ID: "ethereum", Name: "Ethereum", ClassName: "ethereum", Unit: "Gwei",
		LowFee: FeeTier{
			Fee:          fmt.Sprintf("%.2f", safeGwei),
			UsdCost:      fmt.Sprintf("$%.2f", (safeGwei*gasLimit*ethPrice)/1_000_000_000),
			TimeEstimate: "~1-3 min",
		},
		NormalFee: FeeTier{
			Fee:          fmt.Sprintf("%.2f", propGwei),
			UsdCost:      fmt.Sprintf("$%.2f", (propGwei*gasLimit*ethPrice)/1_000_000_000),
			TimeEstimate: "~45 sec",
		},
		HighFee: FeeTier{
			Fee:          fmt.Sprintf("%.2f", fastGwei),
			UsdCost:      fmt.Sprintf("$%.2f", (fastGwei*gasLimit*ethPrice)/1_000_000_000),
			TimeEstimate: "~15 sec",
		},
	}, nil
}

func fetchBtcFees(ctx context.Context) (NetworkGP, error) {
	feesUrl := "https://mempool.space/api/v1/fees/recommended"
	priceUrl := "https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=usd"

	fees, err := utils.NewParallelRequestManager[mempoolFeesResponse, mempoolFeesResponse]().WithURL(feesUrl).WithDecoder(func(i int, r *http.Response) (mempoolFeesResponse, error) {
		var d mempoolFeesResponse
		json.NewDecoder(r.Body).Decode(&d)
		return d, nil
	}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, err
	}

	prices, err := utils.NewParallelRequestManager[coingeckoPriceResponse, coingeckoPriceResponse]().WithURL(priceUrl).WithDecoder(func(i int, r *http.Response) (coingeckoPriceResponse, error) {
		var d coingeckoPriceResponse
		json.NewDecoder(r.Body).Decode(&d)
		return d, nil
	}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, err
	}
	btcPrice := prices["bitcoin"]["usd"]

	const txVBytes = 140

	return NetworkGP{
		ID: "bitcoin", Name: "Bitcoin", ClassName: "bitcoin", Unit: "sat/vB",
		LowFee:    FeeTier{Fee: fmt.Sprintf("%.1f", fees.HourFee), UsdCost: fmt.Sprintf("$%.2f", (fees.HourFee*txVBytes*btcPrice)/100_000_000), TimeEstimate: "~1 hr"},
		NormalFee: FeeTier{Fee: fmt.Sprintf("%.1f", fees.HalfHourFee), UsdCost: fmt.Sprintf("$%.2f", (fees.HalfHourFee*txVBytes*btcPrice)/100_000_000), TimeEstimate: "~30 min"},
		HighFee:   FeeTier{Fee: fmt.Sprintf("%.1f", fees.FastestFee), UsdCost: fmt.Sprintf("$%.2f", (fees.FastestFee*txVBytes*btcPrice)/100_000_000), TimeEstimate: "~10 min"},
	}, nil
}

func fetchSolanaFees(ctx context.Context) (NetworkGP, error) {
	rpcBody := `{"jsonrpc":"2.0","id":1, "method":"getRecentPrioritizationFees"}`
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.mainnet-beta.solana.com", strings.NewReader(rpcBody))
	req.Header.Set("Content-Type", "application/json")

	priceUrl := "https://api.coingecko.com/api/v3/simple/price?ids=solana&vs_currencies=usd"

	fees, err := utils.NewParallelRequestManager[solanaFeeResponse, solanaFeeResponse]().WithRequest(req).WithDecoder(func(i int, r *http.Response) (solanaFeeResponse, error) {
		var d solanaFeeResponse
		json.NewDecoder(r.Body).Decode(&d)
		return d, nil
	}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, err
	}

	prices, err := utils.NewParallelRequestManager[coingeckoPriceResponse, coingeckoPriceResponse]().WithURL(priceUrl).WithDecoder(func(i int, r *http.Response) (coingeckoPriceResponse, error) {
		var d coingeckoPriceResponse
		json.NewDecoder(r.Body).Decode(&d)
		return d, nil
	}).ExecuteSingle(ctx)
	if err != nil {
		return NetworkGP{}, err
	}
	solPrice := prices["solana"]["usd"]

	var totalFee int64 = 0
	if len(fees.Result) > 0 {
		for _, f := range fees.Result {
			totalFee += f.PrioritizationFee
		}
		totalFee = totalFee / int64(len(fees.Result))
	} else {
		totalFee = 5000
	}

	const computeUnits = 200_000
	feeInLamports := (totalFee * computeUnits) / 1_000_000
	usdCost := (float64(feeInLamports) * solPrice) / 1_000_000_000

	return NetworkGP{
		ID: "solana", Name: "Solana", ClassName: "solana", Unit: "μLamports/CU",

		LowFee:    FeeTier{Fee: fmt.Sprintf("%.0f", float64(totalFee)), UsdCost: fmt.Sprintf("$%.4f", usdCost), TimeEstimate: "~2 sec"},
		NormalFee: FeeTier{Fee: fmt.Sprintf("%.0f", float64(totalFee)), UsdCost: fmt.Sprintf("$%.4f", usdCost), TimeEstimate: "~2 sec"},
		HighFee:   FeeTier{Fee: fmt.Sprintf("%.0f", float64(totalFee)), UsdCost: fmt.Sprintf("$%.4f", usdCost), TimeEstimate: "~2 sec"},
	}, nil
}

func fetchAllGasPrices(ctx context.Context, networks []string) ([]NetworkGP, error) {
	type fetcherFunc func(context.Context) (NetworkGP, error)
	var fetchers []fetcherFunc
	var orderedIDs []string

	for _, net := range networks {
		id := strings.TrimSpace(strings.ToLower(net))
		switch id {
		case "ethereum":
			fetchers = append(fetchers, fetchEthGas)
			orderedIDs = append(orderedIDs, id)
		case "solana":
			fetchers = append(fetchers, fetchSolanaFees)
			orderedIDs = append(orderedIDs, id)
		case "bitcoin":
			fetchers = append(fetchers, fetchBtcFees)
			orderedIDs = append(orderedIDs, id)
		}
	}

	if len(fetchers) == 0 {
		return nil, errors.New("no supported networks were configured")
	}

	processor := func(ctx context.Context, index int, f fetcherFunc) (NetworkGP, error) {
		return f(ctx)
	}

	results, errs := utils.NewParallelManager[fetcherFunc, NetworkGP]().WithInputs(fetchers).WithProcessor(processor).Execute(ctx)

	var allErrors []string
	finalResults := make([]NetworkGP, 0, len(results))
	for i, err := range errs {
		if err != nil {
			allErrors = append(allErrors, fmt.Sprintf("%s: %v", orderedIDs[i], err))
		} else if (results[i] != NetworkGP{}) {
			finalResults = append(finalResults, results[i])
		}
	}

	var finalErr error
	if len(allErrors) > 0 {
		finalErr = errors.New(strings.Join(allErrors, "; "))
	}
	return finalResults, finalErr
}
