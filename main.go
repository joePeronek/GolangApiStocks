package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type FinnhubQuote struct {
	CurrentPrice  float64 `json:"c"`
	High          float64 `json:"h"`
	Low           float64 `json:"l"`
	Open          float64 `json:"o"`
	PreviousClose float64 `json:"pc"`
	Time          float64 `json:"t"`
	Change        float64 `json:"d"`
	ChangePercent float64 `json:"dp"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: %v", err)
	}

	symbol := flag.String("s", "AAPL", "Ticker symbol e.g. AAPL")
	apikey := flag.String("key", "", "Finnhub API key")
	flag.Parse()

	token := *apikey
	if token == "" {
		token = os.Getenv("FINNHUB_TOKEN")
	}
	if token == "" {
		log.Fatal("Finnhub token not provided; use --key or set FINNHUB_TOKEN in your environment")
	}

	fmt.Printf("requesting %s with token %s\n", *symbol, token+"...")

	client := &http.Client{Timeout: 5 * time.Second}

	endpoint := fmt.Sprintf("https://finnhub.io/api/v1/quote?symbol=%s&token=%s",
		url.QueryEscape(*symbol), token)

	resp, err := client.Get(endpoint)
	if err != nil {
		log.Fatalf("finnhub request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("finnhub returned %s", resp.Status)
	}

	var quote FinnhubQuote
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		log.Fatalf("decode quote: %v", err)
	}

	ts := time.Unix(int64(quote.Time), 0)
	fmt.Printf("Price %.2f (day change %.2f / %.2f%%) as of %s\n",
		quote.CurrentPrice, quote.Change, quote.ChangePercent,
		ts.Format(time.RFC3339))
}
