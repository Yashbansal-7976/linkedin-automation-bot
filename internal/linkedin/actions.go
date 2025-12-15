package linkedin

import (
	"math/rand"
	"time"
	"github.com/go-rod/rod"
)

func RandomScroll(page *rod.Page) {

	page.Mouse.Scroll(0, float64(rand.Intn(500)+200), 10)
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(1000)+500))
	

	if rand.Float64() > 0.8 {
		page.Mouse.Scroll(0, -100, 10)
	}
}

func EnforceRateLimit() {

	delay := time.Duration(rand.Intn(60) + 30) * time.Second
	time.Sleep(delay)
}