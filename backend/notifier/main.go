package main

import (
	"database/sql"
	"fmt"
	"log"
	dbInit "notifier/db"
	"notifier/notifier"
	"os"
	"time"
)

var db *sql.DB

func main() {
	db = dbInit.InitDB()

	fmt.Println("Notifier service running...")

	for {
		checkAlerts()
		time.Sleep(5 * time.Second)
	}
}

func checkAlerts() {
	row := db.QueryRow(`SELECT price FROM prices WHERE symbol='bitcoin'`)
	var price float64
	row.Scan(&price)

	row2 := db.QueryRow(`
		SELECT last_price, percent_trigger FROM alerts WHERE symbol='bitcoin' LIMIT 1
	`)
	var lastPrice float64
	var percent float64
	row2.Scan(&lastPrice, &percent)

	if lastPrice == 0 {
		db.Exec(`INSERT OR IGNORE INTO alerts(symbol, last_price, percent_trigger)
			VALUES('bitcoin', ?, 0.2)`, price)
		return
	}

	diff := ((price - lastPrice) / lastPrice) * 100

	if diff >= percent || diff <= -percent {
		msg := fmt.Sprintf("⚠️ BTC a bougé de %.2f%% — nouveau prix : %.2f$", diff, price)
		notifier.SendDiscordAlert(os.Getenv("DISCORD_WEBHOOK"), msg)

		db.Exec(`UPDATE alerts SET last_price=? WHERE symbol='bitcoin'`, price)
		log.Println("ALERTE envoyée:", msg)
	}
}
