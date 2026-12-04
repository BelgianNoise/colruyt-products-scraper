package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

// For some reason the promotions endpoint does not have any rate limiting.
// So we don't need to do the hokey pokey with proxies, and we can just
// run sequentially.
func (s *Scraper) GetAllPromotions(products []models.Product) (promotions []models.Promotion, err error) {
	useProxies := s.cfg.UseProxy

	fmt.Printf("Using proxies: %v\n", useProxies)
	if useProxies && !s.cfg.Proxy.configured() {
		return []models.Promotion{}, errProxyNotConfigured
	}
	APIKey, err := s.GetXCGAPIKey()
	if err != nil {
		return []models.Promotion{}, err
	}
	fmt.Println("API key retrieved: " + APIKey)

	var promotionIDMap = map[string]string{} // Simulate a Set
	for _, prod := range products {
		for _, promotion := range prod.Promotion {
			promotionIDMap[promotion.TechPromoID] = promotion.TechPromoID
		}
	}

	fmt.Println("Promotions to scrape: ", len(promotionIDMap))

	var promotionsScraped = map[string]models.Promotion{}
	for id := range promotionIDMap {
		if _, ok := promotionsScraped[id]; !ok {
			promo, err := s.GetOnePromotion(id, useProxies, APIKey)
			if err == nil {
				promotionsScraped[id] = promo
				fmt.Printf("Promotion scraped: %q\n", promo.PromotionID)
			} else {
				fmt.Println("Error getting promotion: ", err)
			}
		}
	}
	for _, promo := range promotionsScraped {
		promotions = append(promotions, promo)
	}

	fmt.Println("Promotions scraped: ", len(promotions))
	return promotions, nil
}

type PromotionResponse struct {
	Promotion []models.Promotion `json:"promotion"`
}

func (s *Scraper) getOnePromotionHelper(
	promotionID string,
	useProxy bool,
	XCGAPIKey string,
) (
	promotion models.Promotion,
	err error,
) {
	requestUrl, urlErr := url.ParseRequestURI(s.cfg.PromotionsEndpoint)
	if urlErr != nil {
		return promotion, urlErr
	}
	queryParams := requestUrl.Query()
	queryParams.Set("clientCode", "CLP")
	queryParams.Set("placeId", s.placeID)
	queryParams.Set("promotionIds", promotionID)
	requestUrl.RawQuery = queryParams.Encode()

	request, requestErr := http.NewRequest("GET", requestUrl.String(), nil)
	if requestErr != nil {
		return promotion, requestErr
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("X-CG-APIKey", XCGAPIKey)

	s.addCookies(request)

	var response *http.Response
	var responseErr error

	if useProxy {
		response, responseErr = s.proxy.do(request)
	} else {
		response, responseErr = http.DefaultClient.Do(request)
	}
	s.stats.requests.Add(1)
	if responseErr != nil {
		s.stats.failedRequests.Add(1)
		return promotion, responseErr
	}

	defer response.Body.Close()
	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		s.stats.failedRequests.Add(1)
		return promotion, err
	}
	s.stats.bandwidth.Add(int64(len(bodyBytes)))

	var apiResponse PromotionResponse
	err = json.Unmarshal(bodyBytes, &apiResponse)
	if err != nil {
		s.stats.failedRequests.Add(1)
		return promotion, err
	}
	if len(apiResponse.Promotion) == 0 {
		s.stats.failedRequests.Add(1)
		return promotion, fmt.Errorf("no promotion found for id %q", promotionID)
	}
	return apiResponse.Promotion[0], nil
}

func (s *Scraper) GetOnePromotion(
	promotionID string,
	useProxy bool,
	XCGAPIKey string,
) (
	promotion models.Promotion,
	err error,
) {
	s.tryCount++
	if s.tryCount > 5 {
		// Reset tryCount for next call
		s.tryCount = 0
		return promotion, fmt.Errorf("[%q] Tried 5 times to get promotion", promotionID)
	}
	promotion, err = s.getOnePromotionHelper(promotionID, useProxy, XCGAPIKey)
	if err != nil {
		fmt.Println(err.Error())
		s.stats.cookieReloads.Add(1)
		s.LoadCookies()
		return s.GetOnePromotion(promotionID, useProxy, XCGAPIKey)
	}
	s.tryCount = 0
	return promotion, nil
}
