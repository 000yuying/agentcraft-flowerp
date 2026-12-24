package receiptorders

import (
	"fmt"
	"time"
)

var Taipei = time.FixedZone("Asia/Taipei", 8*60*60)

func Number(now time.Time, id int64) string {
	return fmt.Sprintf("IN-%s-%04d", now.In(Taipei).Format("20060102"), id)
}

// BatchNumber 是每批收貨的收貨單號。
func BatchNumber(now time.Time, id int64) string {
	return fmt.Sprintf("GRN-%s-%04d", now.In(Taipei).Format("20060102"), id)
}

type Day struct {
	Date     string `json:"date"`
	Quantity string `json:"quantity"`
}

func Days(now time.Time, quantities map[string]string) []Day {
	days := make([]Day, 30)
	for i := range days {
		key := now.In(Taipei).AddDate(0, 0, i-29).Format("2006-01-02")
		value := quantities[key]
		if value == "" {
			value = "0"
		}
		days[i] = Day{key, value}
	}
	return days
}
