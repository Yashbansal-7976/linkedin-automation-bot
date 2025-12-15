package stealth

import (
	"math/rand"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
)


func CreateStealthPage(headless bool) *rod.Page {
	l := launcher.New().

		Leakless(false). 
		Headless(headless).
		Set("disable-blink-features", "AutomationControlled").
		Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	url := l.MustLaunch()
	browser := rod.New().ControlURL(url).MustConnect()


	page := stealth.MustPage(browser)


	width := 1920 + (rand.Intn(100) - 50)
	height := 1080 + (rand.Intn(100) - 50)
	page.MustSetViewport(width, height, 1, false)

	return page
}