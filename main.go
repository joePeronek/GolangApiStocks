package main

import (
	"github.com/joho/godotenv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
) 

type FinnhubQuote struct {
	currentPrice float64 'json:"c"' 
	high float64 'json:"h"' 
	low float64 'json:"l"' 
	open float64 'json:"o"' 
	previousClose float64 'json:"pc"' 
	time float64 'json:"t"' 
	change float64 'json:"d"' 
	changePercent float64 'json:"dp"' 
}

func main() {
	_ = godgodotenv.Load()

	symbol := flag.string("s", "AAPL", "Ticker symbol e.g. AAPL")
	apikey := flag.string("key", "", "Finnhub API key")
	flag.Parse()


}
