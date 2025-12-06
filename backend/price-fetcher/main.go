package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	dbInit "pricefetcher/db"
	"pricefetcher/fetcher"
	"time"
)

var db *sql.DB

func main() {
	db = dbInit.InitDB()

	go func() {
		for {
			price, err := fetcher.FetchPrices([]string{"BTCUSDT"})
			if err != nil {
				log.Println("Fetch error:", err)
				continue
			}

			_, err = db.Exec(`
				INSERT INTO prices(symbol, price, updated_at)
				VALUES('bitcoin', ?, CURRENT_TIMESTAMP)
				ON CONFLICT(symbol)
				DO UPDATE SET price=excluded.price, updated_at=CURRENT_TIMESTAMP
			`, price)

			if err != nil {
				log.Println("DB error:", err)
			} else {
				log.Println("Updated BTC price:", price)
			}

			time.Sleep(10 * time.Second)
		}
	}()

	http.HandleFunc("/prices", func(w http.ResponseWriter, r *http.Request) {
		row := db.QueryRow(`SELECT price, updated_at FROM prices WHERE symbol='bitcoin'`)

		var price float64
		var updated string
		row.Scan(&price, &updated)

		resp := map[string]interface{}{
			"symbol":     "bitcoin",
			"price_usd":  price,
			"updated_at": updated,
		}

		json.NewEncoder(w).Encode(resp)
	})

	fmt.Println("Price fetcher running on :8080")
	http.ListenAndServe(":8080", nil)
}
