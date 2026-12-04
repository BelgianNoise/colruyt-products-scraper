package scraper

import (
	"sync"
	"sync/atomic"

	"github.com/go-rod/rod/lib/proto"
)

type Scraper struct {
	placeID string
	cfg     Config
	proxy   *proxy

	cookiesMu              sync.RWMutex
	cookies                []*proto.NetworkCookie
	waitIsReloadingCookies chan bool

	mayQuit  atomic.Bool // enough products: pending retries give up
	tryCount int         // attempts for the current promotion (fetched sequentially)

	stats stats
}

func New(placeID string, cfg Config) *Scraper {
	return &Scraper{
		placeID:                placeID,
		cfg:                    cfg,
		proxy:                  newProxy(cfg.Proxy),
		cookies:                []*proto.NetworkCookie{},
		waitIsReloadingCookies: make(chan bool, 1),
	}
}

type Stats struct {
	Requests       int64 // HTTP requests to the Colruyt API (products + promotions)
	FailedRequests int64 // requests that failed and were retried or given up on
	CookieReloads  int64 // cookie reloads after the initial load
	BandwidthBytes int64 // response bytes received
}

type stats struct {
	requests       atomic.Int64
	failedRequests atomic.Int64
	cookieReloads  atomic.Int64
	bandwidth      atomic.Int64
}

func (s *Scraper) Stats() Stats {
	return Stats{
		Requests:       s.stats.requests.Load(),
		FailedRequests: s.stats.failedRequests.Load(),
		CookieReloads:  s.stats.cookieReloads.Load(),
		BandwidthBytes: s.stats.bandwidth.Load(),
	}
}
