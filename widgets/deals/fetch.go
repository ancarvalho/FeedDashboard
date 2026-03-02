package deals

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Pelando API types
type pelandoDeal struct {
	Title        string  `json:"title"`
	CommentCount int     `json:"commentCount"`
	Price        float64 `json:"price"`
	SourceUrl    string  `json:"sourceUrl"`
	ImageUrl     string  `json:"imageUrl"`
	Kind         string  `json:"kind"`
	CreatedAt    string  `json:"createdAt"`
	Store        struct {
		Name string `json:"name"`
		Logo string `json:"logo"`
	} `json:"store"`
}

type pelandoResponse struct {
	Data struct {
		Deals []pelandoDeal `json:"deals"`
	} `json:"data"`
}

// Promobit API types
type promobitOffer struct {
	Title       string  `json:"offer_title"`
	Comments    int     `json:"offer_comments"`
	Price       float64 `json:"offer_price"`
	OldPrice    float64 `json:"offer_old_price"`
	Photo       string  `json:"offer_photo"`
	Slug        string  `json:"offer_slug"`
	Published   string  `json:"offer_published"`
	StoreDomain string  `json:"store_domain"`
	StoreName   string  `json:"store_name"`
}

type promobitResponse struct {
	Offers []promobitOffer `json:"offers"`
}

func fetchDeals(ctx context.Context, provider string, limit int) ([]DealInfo, error) {
	switch provider {
	case "pelando":
		return fetchPelandoDeals(ctx, limit)
	case "promobit":
		return fetchPromobitDeals(ctx, limit)
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}

func fetchPelandoDeals(ctx context.Context, limit int) ([]DealInfo, error) {
	apiUrl := fmt.Sprintf("https://api-web.pelando.com.br/feed/v2/recents?limit=%d&hideExpired=false", limit)

	decoder := func(index int, resp *http.Response) (pelandoResponse, error) {
		var response pelandoResponse
		err := json.NewDecoder(resp.Body).Decode(&response)
		return response, err
	}

	transformer := func(index int, decoded pelandoResponse) ([]DealInfo, error) {
		deals := make([]DealInfo, 0, len(decoded.Data.Deals))
		for _, deal := range decoded.Data.Deals {
			if strings.ToLower(deal.Kind) != "promotion" {
				continue
			}
			var storeLogo string
			if parsedSourceURL, err := url.Parse(deal.SourceUrl); err == nil && parsedSourceURL.Hostname() != "" {
				storeLogo = fmt.Sprintf("https://icons.duckduckgo.com/ip3/%s.ico", parsedSourceURL.Hostname())
			}

			postedAt := time.Now().Unix()
			if t, err := time.Parse(time.RFC3339, deal.CreatedAt); err == nil {
				postedAt = t.Unix()
			}

			deals = append(deals, DealInfo{
				ID:           utils.GenerateHash(deal.SourceUrl),
				Title:        deal.Title,
				Price:        deal.Price,
				CommentCount: deal.CommentCount,
				SourceUrl:    deal.SourceUrl,
				ImageUrl:     deal.ImageUrl,
				StoreName:    deal.Store.Name,
				StoreLogoUrl: storeLogo,
				PostedAt:     postedAt,
			})
		}
		return deals, nil
	}

	return utils.NewParallelRequestManager[pelandoResponse, []DealInfo]().
		WithURL(apiUrl).
		WithDecoder(decoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}

func fetchPromobitDeals(ctx context.Context, limit int) ([]DealInfo, error) {
	apiUrl := fmt.Sprintf("https://api.promobit.com.br/offers/recents?sort=latest&limit=%d", limit)

	decoder := func(index int, resp *http.Response) (promobitResponse, error) {
		var response promobitResponse
		err := json.NewDecoder(resp.Body).Decode(&response)
		return response, err
	}

	transformer := func(index int, decoded promobitResponse) ([]DealInfo, error) {
		deals := make([]DealInfo, 0, len(decoded.Offers))
		for _, offer := range decoded.Offers {
			postedAt := time.Now().Unix()
			if t, err := time.Parse("2006-01-02T15:04:05-0700", offer.Published); err == nil {
				postedAt = t.Unix()
			}
			deals = append(deals, DealInfo{
				ID:           utils.GenerateHash(fmt.Sprintf("https://www.promobit.com.br/oferta/%s", offer.Slug)),
				Title:        offer.Title,
				Price:        offer.Price,
				OldPrice:     offer.OldPrice,
				CommentCount: offer.Comments,
				SourceUrl:    fmt.Sprintf("https://www.promobit.com.br/oferta/%s", offer.Slug),
				ImageUrl:     "https://i.promobit.com.br" + offer.Photo,
				StoreName:    offer.StoreName,
				StoreLogoUrl: fmt.Sprintf("https://icons.duckduckgo.com/ip3/%s.ico", offer.StoreDomain),
				PostedAt:     postedAt,
			})
		}
		return deals, nil
	}

	return utils.NewParallelRequestManager[promobitResponse, []DealInfo]().
		WithURL(apiUrl).
		WithDecoder(decoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}
