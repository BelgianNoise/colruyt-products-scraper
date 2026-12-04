package scraper

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

var errProxyNotConfigured = errors.New("USE_PROXY=true but the private proxy is not configured (PRIVATE_PROXY_HOST, PRIVATE_PROXY_USERNAME, PRIVATE_PROXY_PASSWORD)")

type ProxyConfig struct {
	Host     string
	Username string
	Password string
}

func (c ProxyConfig) configured() bool {
	return c.Host != "" && c.Username != "" && c.Password != ""
}

type proxy struct {
	url *url.URL // nil when not configured
}

func newProxy(cfg ProxyConfig) *proxy {
	if !cfg.configured() {
		return &proxy{}
	}
	return &proxy{url: &url.URL{
		Scheme: "http",
		User:   url.UserPassword(cfg.Username, cfg.Password),
		Host:   cfg.Host,
	}}
}

func (p *proxy) do(req *http.Request) (*http.Response, error) {
	if p.url == nil {
		return &http.Response{}, errProxyNotConfigured
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(p.url),
		},
	}
	defer client.CloseIdleConnections()
	response, responseErr := client.Do(req)
	if responseErr != nil {
		return &http.Response{}, responseErr
	}
	return response, nil
}
