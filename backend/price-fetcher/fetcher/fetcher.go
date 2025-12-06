package fetcher

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

func FetchPrices(symbols []string) (float64, error) {
	url := fmt.Sprintf(
		"https://api.binance.com/api/v3/ticker/price?symbol=%s",
		symbols[0],
	)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var data struct {
		Price string `json:"price"`
	}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(data.Price, 64)
}
