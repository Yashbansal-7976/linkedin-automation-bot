package linkedin

import (
	"log"
	"time"

	"github.com/go-rod/rod"
	"linkedin-bot/internal/stealth"
	"linkedin-bot/internal/state" 
)

func Login(page *rod.Page, email, password string, store *state.Storage) {
	log.Println("Navigating to LinkedIn Login...")
    

	page.MustNavigate("https://www.linkedin.com/login")
	

    page.MustWaitStable()

	if page.MustHas(".global-nav__me-photo") {
		log.Println("Already logged in.")
		return
	}

	emailInput := page.MustElement("#username")
	stealth.HumanType(emailInput, email)
	
	passInput := page.MustElement("#password")
	stealth.HumanType(passInput, password)


	btn := page.MustElement(".btn__primary--large")
	stealth.HumanMove(page, btn.MustShape().OnePointInside().X, btn.MustShape().OnePointInside().Y)
	btn.MustClick()


	time.Sleep(5 * time.Second)
	if page.MustHas("input[name='pin']") {
		log.Fatal("2FA Detected! Please handle manually.")
	}
	
	cookies, _ := page.Browser().GetCookies()
	store.SaveCookies(cookies)
}