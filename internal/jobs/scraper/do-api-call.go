package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

func (s *Scraper) DoAPICall(
	page int,
	size int,
	useProxy bool,
	XCGAPIKey string,
) (
	responseObject APIResponse,
	err error,
) {
	// wait for the cookies reloading to be finished
	s.waitIsReloadingCookies <- false
	<-s.waitIsReloadingCookies

	var startTimeOfCall = time.Now()

	requestUrl, urlErr := url.ParseRequestURI(s.cfg.ProductsEndpoint)
	if urlErr != nil {
		return APIResponse{}, urlErr
	}
	queryParams := requestUrl.Query()
	queryParams.Set("clientCode", "CLP")
	queryParams.Set("page", fmt.Sprint(page))
	queryParams.Set("size", fmt.Sprint(size))
	queryParams.Set("placeId", s.placeID)
	queryParams.Set("sort", "basicprice asc")
	requestUrl.RawQuery = queryParams.Encode()

	request, requestErr := http.NewRequest("GET", requestUrl.String(), nil)
	if requestErr != nil {
		return APIResponse{}, requestErr
	}

	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("X-Cg-Apikey", XCGAPIKey)
	// request.Header.Set("Host", "apip.colruyt.be")
	// request.Header.Set("Origin", "https://www.colruyt.be")
	// request.Header.Set("priority", "u=1,i")
	// request.Header.Set("referer", "https://www.colruyt.be/")
	// request.Header.Set("sec-ch-ua", `"Not A(Brand";v="8", "Chromium";v="132", "Opera GX";v="117"`)
	// request.Header.Set("sec-ch-ua-mobile", "?0")
	// request.Header.Set("sec-ch-ua-platform", `"Windows"`)
	// request.Header.Set("sec-fetch-dest", "empty")
	// request.Header.Set("sec-fetch-mode", "cors")
	// request.Header.Set("sec-fetch-site", "same-site")
	// request.Header.Set("accept", "*/*")
	// request.Header.Set("accept-encoding", "gzip, deflate, br, zstd")
	// request.Header.Set("accept-language", "en")

	s.addCookies(request)

	if page == 1 && size == 1 {
		fmt.Println("- Doing initial API call")
	}

	var response *http.Response
	var responseErr error

	if useProxy {
		response, responseErr = s.proxy.do(request)
	} else {
		client := &http.Client{Timeout: 10 * time.Second}
		response, responseErr = client.Do(request)
	}
	s.stats.requests.Add(1)
	if responseErr != nil {
		s.stats.failedRequests.Add(1)
		fmt.Println(responseErr.Error())
		return s.retry(page, size, useProxy, XCGAPIKey)
	}
	defer response.Body.Close()

	body, bodyErr := io.ReadAll(response.Body)
	if bodyErr != nil {
		s.stats.failedRequests.Add(1)
		return s.retry(page, size, useProxy, XCGAPIKey)
	}
	var networkBandwidth = float64(len(body))
	s.stats.bandwidth.Add(int64(len(body)))

	if response.StatusCode != 200 {
		s.stats.failedRequests.Add(1)
		fmt.Printf("[%d] Status code: %d\n", page, response.StatusCode)
		// reload cookies if no other process is already reloading them
		if response.StatusCode == 456 && len(s.waitIsReloadingCookies) == 0 {
			s.reloadCookies()
		}
		return s.retry(page, size, useProxy, XCGAPIKey)
	}

	// save all cookies from the response
	s.keepCookies(response)

	var apiResponse APIResponse
	unmarshalErr := json.Unmarshal(body, &apiResponse)
	if unmarshalErr != nil {
		s.stats.failedRequests.Add(1)
		return s.retry(page, size, useProxy, XCGAPIKey)
	}

	var elapsed = time.Since(startTimeOfCall)
	fmt.Printf("[%d] Call successful (elapsed: %d ms | network bandwidth: %.2f KB)\n", page, elapsed.Milliseconds(), networkBandwidth/1024.0)

	return apiResponse, nil
}

func (s *Scraper) retry(
	page int,
	size int,
	useProxy bool,
	XCGAPIKey string,
) (
	responseObject APIResponse,
	err error,
) {
	if s.mayQuit.Load() {
		return APIResponse{Products: []models.Product{}}, nil
	}
	return s.DoAPICall(page, size, useProxy, XCGAPIKey)
}

func (s *Scraper) GetAllProducts() ([]models.Product, error) {
	return s.GetAllProductsWithParams(100.0, s.cfg.ConcurrencyLimit, 250, s.cfg.UseProxy)
}

// Retrieve a valid X-CG-APIKey (Config.APIKey when set).
// Not providing this header will result in a 401.
func (s *Scraper) GetXCGAPIKey() (XCGAPIKey string, err error) {
	if s.cfg.APIKey != "" {
		return s.cfg.APIKey, nil
	}

	// fetch https://www.colruyt.be/content/clp/nl.model.json
	// and extract the X-CG-APIKey from the response body
	request, requestErr := http.NewRequest("GET", "https://www.colruyt.be/content/clp/nl.model.json", nil)
	if requestErr != nil {
		return "", requestErr
	}
	request.Header.Set("User-Agent", userAgent)

	response, responseErr := http.DefaultClient.Do(request)
	if responseErr != nil {
		return "", responseErr
	}
	defer response.Body.Close()

	body, bodyErr := io.ReadAll(response.Body)
	if bodyErr != nil {
		return "", bodyErr
	}

	// Look for a string: '"X-CG-APIKey: a8ylmv13-b285-4788-9e14-0f79b7ed2411"'
	// and extract the key using regex
	re := regexp.MustCompile(`"X-CG-APIKey: ([a-zA-Z0-9-]+)"`)
	match := re.FindStringSubmatch(string(body))
	if len(match) < 2 {
		return "", fmt.Errorf("API key not found")
	}
	return match[1], nil
}

func (s *Scraper) GetAllProductsWithParams(
	percentageRequiredOutOf100 float64,
	concurrencyLimit int,
	pageSize int,
	useProxy bool,
) (
	products []models.Product,
	err error,
) {
	fmt.Printf("Using proxies: %v\n", useProxy)
	if useProxy && !s.cfg.Proxy.configured() {
		return []models.Product{}, errProxyNotConfigured
	}
	APIKey, err := s.GetXCGAPIKey()
	if err != nil {
		return []models.Product{}, err
	}
	fmt.Println("API key retrieved: " + APIKey)

	percentageRequired := percentageRequiredOutOf100 / 100.0

	initResp, err := s.DoAPICall(1, 1, useProxy, APIKey)
	if err != nil {
		return []models.Product{}, err
	}

	pages := initResp.ProductsFound/pageSize + 1

	fmt.Println("making limiters for concurrency of " + fmt.Sprint(concurrencyLimit))
	concurrencyLimiter := make(chan int, concurrencyLimit)

	wg := sync.WaitGroup{}

	productsMutex := sync.Mutex{}
	alreadyAdded := map[string]bool{}

	productsRequired := int(float64(initResp.ProductsFound) * percentageRequired)
	percentRequiredString := int(percentageRequired * 100)
	fmt.Printf("Should retrieve at least %d products out of %d (%d%s)\n", productsRequired, initResp.ProductsFound, percentRequiredString, "%")

	// For some absolute bonkers reason the API likes to go wild and return
	// different objects for the same page.
	// It seems as if it sometimes just doesn't care about parameters passed along.
	//
	// Go to the `assortiment` page and order by `new`, refresh a couple of
	// times and you'll see different results, like it somehow doesn't list some
	// products. I am proper mad about this tbh.
waitTillWeGotEnoughProducts:
	for {
		for i := 1; i <= pages; i++ {
			concurrencyLimiter <- 1
			wg.Add(1)
			productsMutex.Lock()
			found := len(products)
			productsMutex.Unlock()
			fmt.Printf(
				"--- Acc: %d / %d (%d%s)\n",
				found,
				productsRequired,
				int((float32(found)/float32(productsRequired))*100),
				"%",
			)
			if found >= int(float64(initResp.ProductsFound)*percentageRequired) {
				<-concurrencyLimiter
				wg.Done()
				fmt.Println("==========      Got enough products, breaking (pending processes will still finish)")
				s.mayQuit.Store(true)
				break waitTillWeGotEnoughProducts
			}
			go func(page int) {
				defer wg.Done()
				defer func() { <-concurrencyLimiter }()
				responseObject, err := s.DoAPICall(page, pageSize, useProxy, APIKey)
				if err != nil {
					fmt.Println(err)
				}

				for _, product := range responseObject.Products {
					productsMutex.Lock()
					if !alreadyAdded[product.ProductID] {
						alreadyAdded[product.ProductID] = true
						products = append(products, product)
					}
					productsMutex.Unlock()
				}

			}(i)
		}
	}

	wg.Wait()

	fmt.Printf("[TOTAL BANDWIDTH] %.2f MB\n", float64(s.stats.bandwidth.Load())/1024.0/1024.0)
	return products, nil
}
