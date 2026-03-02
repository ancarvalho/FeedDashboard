package epicgames

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"sort"
	"time"
)

const epicGamesAPIURL = "https://store-site-backend-static.ak.epicgames.com/freeGamesPromotions?locale=en-US&country=US&allowCountries=US"

type apiResponse struct {
	Data struct {
		Catalog struct {
			SearchStore struct {
				Elements []apiElement `json:"elements"`
			} `json:"searchStore"`
		} `json:"Catalog"`
	} `json:"data"`
}

type keyImages []struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type apiElement struct {
	Title       string    `json:"title"`
	ProductSlug string    `json:"productSlug"`
	KeyImages   keyImages `json:"keyImages"`
	Promotions  struct {
		PromotionalOffers         []apiOfferWrapper `json:"promotionalOffers"`
		UpcomingPromotionalOffers []apiOfferWrapper `json:"upcomingPromotionalOffers"`
	} `json:"promotions"`
	OfferMappings []struct {
		PageSlug string `json:"pageSlug"`
	} `json:"offerMappings"`
	Price struct {
		TotalPrice struct {
			DiscountPrice int `json:"discountPrice"`
		} `json:"totalPrice"`
	} `json:"price"`
}

type apiOfferWrapper struct {
	PromotionalOffers []apiOffer `json:"promotionalOffers"`
}

type apiOffer struct {
	StartDate       string `json:"startDate"`
	EndDate         string `json:"endDate"`
	DiscountSetting struct {
		DiscountPercentage int `json:"discountPercentage"`
	} `json:"discountSetting"`
}

func fetchFreeGames(ctx context.Context) (EpicGamesData, error) {
	var result EpicGamesData

	jsonDecoder := func(index int, resp *http.Response) (apiResponse, error) {
		var apiResp apiResponse
		err := json.NewDecoder(resp.Body).Decode(&apiResp)
		return apiResp, err
	}

	transformer := func(index int, apiResp apiResponse) (EpicGamesData, error) {
		var data EpicGamesData
		now := time.Now()

		for _, element := range apiResp.Data.Catalog.SearchStore.Elements {
			if len(element.Promotions.PromotionalOffers) > 0 && len(element.Promotions.PromotionalOffers[0].PromotionalOffers) > 0 {
				offer := element.Promotions.PromotionalOffers[0].PromotionalOffers[0]
				if offer.DiscountSetting.DiscountPercentage == 0 && element.Price.TotalPrice.DiscountPrice == 0 {
					startDate, _ := time.Parse(time.RFC3339, offer.StartDate)
					endDate, _ := time.Parse(time.RFC3339, offer.EndDate)
					if now.After(startDate) && now.Before(endDate) {
						data.CurrentGames = append(data.CurrentGames, parseElementToGameInfo(element, startDate.Unix(), endDate.Unix(), true, false))
					}
				}
			}

			if len(element.Promotions.UpcomingPromotionalOffers) > 0 && len(element.Promotions.UpcomingPromotionalOffers[0].PromotionalOffers) > 0 {
				offer := element.Promotions.UpcomingPromotionalOffers[0].PromotionalOffers[0]
				if offer.DiscountSetting.DiscountPercentage == 0 {
					startDate, _ := time.Parse(time.RFC3339, offer.StartDate)
					endDate, _ := time.Parse(time.RFC3339, offer.EndDate)
					if now.Before(startDate) {
						data.UpcomingGames = append(data.UpcomingGames, parseElementToGameInfo(element, startDate.Unix(), endDate.Unix(), false, true))
					}
				}
			}
		}
		sort.Slice(data.CurrentGames, func(i, j int) bool { return data.CurrentGames[i].StartDate < data.CurrentGames[j].StartDate })
		sort.Slice(data.UpcomingGames, func(i, j int) bool { return data.UpcomingGames[i].StartDate < data.UpcomingGames[j].StartDate })
		return data, nil
	}

	data, err := utils.NewParallelRequestManager[apiResponse, EpicGamesData]().
		WithURL(epicGamesAPIURL).
		WithDecoder(jsonDecoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)

	if err != nil {
		return result, err
	}
	return data, nil
}

func parseElementToGameInfo(element apiElement, start, end int64, isFreeNow, isComingSoon bool) GameInfo {
	return GameInfo{
		Title:        element.Title,
		ImageURL:     findImageURL(element.KeyImages),
		URL:          buildStoreURL(element),
		StartDate:    start,
		EndDate:      end,
		IsFreeNow:    isFreeNow,
		IsComingSoon: isComingSoon,
	}
}

func findImageURL(images keyImages) string {
	for _, img := range images {
		if img.Type == "OfferImageWide" {
			return img.URL
		}
	}
	for _, img := range images {
		if img.Type == "Thumbnail" {
			return img.URL
		}
	}
	return ""
}

func buildStoreURL(element apiElement) string {
	slug := element.ProductSlug
	if slug == "" && len(element.OfferMappings) > 0 {
		slug = element.OfferMappings[0].PageSlug
	}
	if slug != "" {
		return fmt.Sprintf("https://store.epicgames.com/p/%s", slug)
	}
	return "https://store.epicgames.com/en-US/free-games"
}
