package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/mo-taki/raspi-room-monitor/internal/nagios"
)

const (
	latestJSONPath = "/run/room-monitor/latest.json"
	staleAfter     = 60 * time.Second
)

type RoomData struct {
	CO2         int   `json:"co2"`
	Temperature int   `json:"temperature"`
	Timestamp   int64 `json:"timestamp"`
}

func main() {
	var (
		w = flag.Int("w", 0, "warning threshold (ppm)")
		c = flag.Int("c", 0, "critical threshold (ppm)")
	)
	flag.Parse()

	raw, err := os.ReadFile(latestJSONPath)
	if err != nil {
		fmt.Printf("UNKNOWN: cannot read sensor data: %v\n", err)
		os.Exit(nagios.Unknown)
	}

	var data RoomData
	if err := json.Unmarshal(raw, &data); err != nil {
		fmt.Printf("UNKNOWN: cannot parse sensor data: %v\n", err)
		os.Exit(nagios.Unknown)
	}

	age := time.Since(time.Unix(data.Timestamp, 0))
	if age > staleAfter {
		fmt.Printf("UNKNOWN: sensor data is stale (%v old)\n", age.Round(time.Second))
		os.Exit(nagios.Unknown)
	}

	fmt.Printf("CO2 Concentration: %vppm\n", data.CO2)
	os.Exit(nagios.Evaluate(data.CO2, *w, *c))
}
