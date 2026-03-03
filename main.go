package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
}

type PriceResult struct {
	USD    float64
	BRL    float64
	Source string
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "bitcoin-panel",
		Short: "Shows Bitcoin price in USD and BRL",
		Run: func(cmd *cobra.Command, args []string) {
			result, err := getBitcoinPrice()
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}

			displayTable(result)
		},
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getBitcoinPrice() (*PriceResult, error) {
	// Try CoinGecko
	result, err := getCoinGeckoPrice()
	if err == nil {
		return result, nil
	}

	// Try Blockchain.info
	result, err = getBlockchainInfoPrice()
	if err == nil {
		return result, nil
	}

	return nil, fmt.Errorf("all sources failed to fetch Bitcoin price")
}

func getCoinGeckoPrice() (*PriceResult, error) {
	url := "https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=usd,brl"
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coingecko returned status %d", resp.StatusCode)
	}

	var data map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return &PriceResult{
		USD:    data["bitcoin"]["usd"],
		BRL:    data["bitcoin"]["brl"],
		Source: "CoinGecko",
	}, nil
}

func getBlockchainInfoPrice() (*PriceResult, error) {
	url := "https://blockchain.info/ticker"
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("blockchain.info returned status %d", resp.StatusCode)
	}

	var data map[string]struct {
		Last float64 `json:"last"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	usd, okUSD := data["USD"]
	brl, okBRL := data["BRL"]

	if !okUSD || !okBRL {
		return nil, fmt.Errorf("blockchain.info response missing USD or BRL")
	}

	return &PriceResult{
		USD:    usd.Last,
		BRL:    brl.Last,
		Source: "Blockchain.info",
	}, nil
}

func displayTable(res *PriceResult) {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Moeda", "Valor", "Fonte"})
	table.SetBorder(true)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	table.Append([]string{"Dólar (USD)", fmt.Sprintf("$ %.2f", res.USD), res.Source})
	table.Append([]string{"Real (BRL)", fmt.Sprintf("R$ %.2f", res.BRL), res.Source})

	table.Render()
}
