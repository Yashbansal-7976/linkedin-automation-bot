package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

func HumanType(element *rod.Element, text string) {

	element.MustClick()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for _, char := range text {

		delay := time.Duration(rng.Intn(100)+50) * time.Millisecond

		if rng.Float64() < 0.05 { 
			delay += time.Duration(rng.Intn(500)) * time.Millisecond
		}

		time.Sleep(delay)

		element.MustInput(string(char))
	}
}