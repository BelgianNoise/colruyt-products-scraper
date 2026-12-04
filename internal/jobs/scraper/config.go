package scraper

import (
	"fmt"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/env"
	"strconv"
	"strings"
)

const (
	DefaultProductsEndpoint   = "https://apip.colruyt.be/gateway/ictmgmt.emarkecom.cgproductretrsvc.v2/v2/v2/nl/products"
	DefaultPromotionsEndpoint = "https://apip.colruyt.be/gateway/ictmgmt.emarkecom.promotionretrsvc.v1/v1/v1/nl/promotion"
	DefaultConcurrencyLimit   = 10

	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36 OPR/107.0.0.0"
)

// Config holds everything a Scraper needs that doesn't change during a scrape.
type Config struct {
	ProductsEndpoint   string
	PromotionsEndpoint string
	Headless           bool   // run the cookie browser headless
	IgnoreCookies      bool   // skip loading cookies with a browser
	ConcurrencyLimit   int    // product pages fetched in parallel
	UseProxy           bool   // send API requests through the private proxy
	APIKey             string // X-CG-APIKey; fetched from colruyt.be when empty
	Proxy              ProxyConfig
}

func ConfigFromEnv() Config {
	cfg := Config{
		ProductsEndpoint:   DefaultProductsEndpoint,
		PromotionsEndpoint: DefaultPromotionsEndpoint,
		Headless:           true,
		IgnoreCookies:      false,
		ConcurrencyLimit:   DefaultConcurrencyLimit,
		UseProxy:           env.IsTrue(env.UseProxy),
		APIKey:             env.Get(env.ColruytAPIKey),
	}

	if v := env.Get(env.ColruytProductsEndpoint); v == "" {
		fmt.Printf("Using default Colruyt API endpoint: %s\n", cfg.ProductsEndpoint)
	} else {
		fmt.Printf("Using Colruyt API endpoint from environment variable: %s\n", v)
		cfg.ProductsEndpoint = v
	}
	if v := env.Get(env.ColruytPromotionsEndpoint); v == "" {
		fmt.Printf("Using default Colruyt Promotion API endpoint: %s\n", cfg.PromotionsEndpoint)
	} else {
		fmt.Printf("Using Colruyt Promotion API endpoint from environment variable: %s\n", v)
		cfg.PromotionsEndpoint = v
	}

	if v := env.Get(env.Headless); v == "" || v == "true" {
		fmt.Printf("Using default headless mode: %v\n", cfg.Headless)
	} else {
		if v == "false" {
			cfg.Headless = false
		}
		fmt.Printf("Using headless mode from environment variable: %v\n", cfg.Headless)
	}

	if v := env.Get(env.IgnoreCookies); v == "" || v == "false" {
		fmt.Printf("Using default ignore cookies: %v\n", cfg.IgnoreCookies)
	} else {
		if v == "true" {
			cfg.IgnoreCookies = true
		}
		fmt.Printf("Using ignore cookies from environment variable: %v\n", cfg.IgnoreCookies)
	}

	if v := env.Get(env.ConcurrencyLimit); v == "" {
		fmt.Printf("Using default concurrency limit: %v\n", cfg.ConcurrencyLimit)
	} else {
		limit, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Invalid CONCURRENCY_LIMIT value, using default ...")
		} else {
			cfg.ConcurrencyLimit = limit
			fmt.Printf("Using concurrency limit from environment variable: %s\n", v)
		}
	}

	cfg.Proxy = proxyConfigFromEnv(cfg.UseProxy)
	return cfg
}

func proxyConfigFromEnv(useProxy bool) ProxyConfig {
	cfg := ProxyConfig{
		Host:     env.Get(env.PrivateProxyHost),
		Username: env.Get(env.PrivateProxyUsername),
		Password: env.Get(env.PrivateProxyPassword),
	}
	if !useProxy {
		fmt.Println("Not using a proxy (set USE_PROXY=true to use the private proxy)")
		return cfg
	}
	status := "has been configured"
	if !cfg.configured() {
		status = "can not be configured"
	}
	fmt.Printf(
		"Private proxy %s (host=%q,username=%q,password=%q)\n",
		status, cfg.Host, cfg.Username, strings.Repeat("*", len(cfg.Password)),
	)
	return cfg
}
