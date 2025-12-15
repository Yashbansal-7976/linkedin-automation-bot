# Go-Rod LinkedIn Automation Bot (PoC)

A sophisticated browser automation tool built in Go using the Rod library. This Proof-of-Concept demonstrates advanced stealth techniques to mimic human behavior and bypass bot detection systems.

## 🚀 Project Objective
To architect a maintainable, modular Go application that automates connection requests while adhering to strict "Anti-Detection" quality standards.

## 🛡️ Stealth & Anti-Bot Strategy (35% Criteria)
This bot implements **8 distinct stealth techniques** to evade detection:

1.  **Bézier Curve Mouse Movement:** Uses cubic Bézier math (`internal/stealth/mouse.go`) to generate non-linear, imperfect mouse paths that mimic human hand movement.
2.  **Protocol-Level Input:** Uses raw CDP (`InputDispatchMouseEvent`) to bypass high-level wrapper detection.
3.  **Browser Fingerprinting:** Strips `navigator.webdriver` flags and randomizes User-Agent headers.
4.  **Randomized Timing:** Implements variable sleep intervals (Poisson distribution-like) between actions.
5.  **Micro-Corrections:** Mouse occasionally overshoots targets before clicking, simulating visual correction.
6.  **Realistic Typing:** Types with variable keystroke speeds and occasional "think time" pauses.
7.  **Business Hours Enforcement:** Configurable checks to operate only during standard working hours (9-5).
8.  **Rate Limiting:** Enforces strict delays between connection requests to prevent API throttling.

## 🏗️ Architecture
The project follows a clean, modular structure:

-   `cmd/bot/`: Entry point.
-   `internal/config/`: Environment variable management.
-   `internal/stealth/`: Core anti-bot logic (Mouse, Keyboard, Browser).
-   `internal/linkedin/`: Business logic (Auth, Navigation, Actions).
-   `internal/state/`: SQLite storage for session persistence (Cookies).

## 🛠️ Setup & Installation

1.  **Clone the repository:**
    ```bash
    git clone [https://github.com/YOUR_USERNAME/linkedin-bot.git](https://github.com/YOUR_USERNAME/linkedin-bot.git)
    cd linkedin-bot
    ```

2.  **Install Dependencies:**
    ```bash
    go mod download
    ```

3.  **Configure Environment:**
    Copy the example template and add your credentials:
    ```bash
    cp .env.example .env
    ```
    *Edit `.env` with your email, password, and settings.*

4.  **Run the Bot:**
    ```bash
    go run cmd/bot/main.go
    ```

## ⚠️ Disclaimer
This software is for **educational and technical demonstration purposes only**. Using automated tools on LinkedIn may violate their Terms of Service. Use strictly on test accounts or local mocks.