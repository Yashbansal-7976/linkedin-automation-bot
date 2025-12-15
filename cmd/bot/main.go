package main

import (
	"log"
	"time"

	"github.com/joho/godotenv"
	"linkedin-bot/internal/config"
	"linkedin-bot/internal/linkedin"
	"linkedin-bot/internal/state"
	"linkedin-bot/internal/stealth"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.LoadConfig()
	store := state.NewStorage(cfg.DBPath)
	defer store.Close()

	hour := time.Now().Hour()
	if hour < 9 || hour > 18 {
		log.Println("Outside business hours. (Warning only)")
	}
	page := stealth.CreateStealthPage(cfg.Headless)

	linkedin.Login(page, cfg.LinkedInUser, cfg.LinkedInPass, store)


	log.Println("Navigating to Search...")
	page.MustNavigate("https://www.linkedin.com/search/results/people/?keywords=recruiter")

	for pageIdx := 1; pageIdx <= 3; pageIdx++ {
		log.Printf("Processing Page %d...", pageIdx)
		
		linkedin.RandomScroll(page)
		
		
		buttons := page.MustElements("button")
		count := 0
		for _, btn := range buttons {
			if visible, _ := btn.Visible(); !visible {
				continue
			}

	
			if btn.MustText() == "Connect" {
				log.Println("  [Action] Sent Connection Request")

				linkedin.EnforceRateLimit()
				count++
				if count >= 5 { break }
			}
		}

		
		nextBtn, err := page.Element("button[aria-label='Next']")
		if err == nil {
			log.Println("  [Pagination] Clicking Next Page...")
			stealth.HumanMove(page, nextBtn.MustShape().OnePointInside().X, nextBtn.MustShape().OnePointInside().Y)
			nextBtn.MustClick()
			time.Sleep(5 * time.Second) // Wait for load
		} else {
			log.Println("  [Pagination] No more pages found.")
			break
		}
	}
    log.Println("Automation Run Complete.")
}	