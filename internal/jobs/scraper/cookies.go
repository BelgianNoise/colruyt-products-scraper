package scraper

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
)

func (s *Scraper) LoadCookies() {
	if s.cfg.IgnoreCookies {
		fmt.Printf("====== cookies loading skipped because of env variable\n")
		return
	}

	l, browser := s.launchBrowser()
	defer l.Cleanup()
	defer browser.MustClose()

	page := stealth.MustPage(browser)
	page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: userAgent,
	})

	page.MustNavigate("https://www.colruyt.be/nl/producten")
	// built in Wait load functions dont work reliably
	fmt.Println("====== waiting 10 seconds for page to load")
	time.Sleep(10 * time.Second)

	cookies := extractCookiesFromPage(page)
	s.cookiesMu.Lock()
	s.cookies = cookies
	s.cookiesMu.Unlock()
}

func (s *Scraper) reloadCookies() {
	s.waitIsReloadingCookies <- true
	s.stats.cookieReloads.Add(1)
	s.LoadCookies()
	<-s.waitIsReloadingCookies
}

func (s *Scraper) addCookies(req *http.Request) {
	s.cookiesMu.RLock()
	defer s.cookiesMu.RUnlock()
	for _, cookie := range s.cookies {
		req.AddCookie(&http.Cookie{
			Name:  cookie.Name,
			Value: cookie.Value,
		})
	}
}

func (s *Scraper) keepCookies(resp *http.Response) {
	s.cookiesMu.Lock()
	defer s.cookiesMu.Unlock()
	for _, cookie := range resp.Cookies() {
		fmt.Printf("Set Cookie: %s=%s\n", cookie.Name, cookie.Value)
		s.cookies = append(s.cookies, &proto.NetworkCookie{
			Name:  cookie.Name,
			Value: cookie.Value,
		})
	}
}

func (s *Scraper) launchBrowser() (*launcher.Launcher, *rod.Browser) {
	headless := s.cfg.Headless
	fmt.Printf("====== starting browser (headless: %v)\n", headless)

	l := launcher.New().
		Leakless(false).
		Headless(headless).
		Devtools(!headless).
		NoSandbox(headless)
	url := l.MustLaunch()

	browser := rod.New().
		ControlURL(url).
		Trace(true). // Trace shows verbose debug information for each action executed
		SlowMotion(1 * time.Second).
		MustConnect()

	fmt.Printf("====== browser started")

	return l, browser
}

func extractCookiesFromPage(page *rod.Page) []*proto.NetworkCookie {
	// Extract cookies from the page
	cookies := page.MustCookies()
	for _, cookie := range cookies {
		fmt.Printf("Cookie: %s=%s\n", cookie.Name, cookie.Value)
	}
	return cookies
}
