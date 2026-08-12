package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/mo-taki/raspi-room-monitor/internal/nagios"
)

func getCO2() string {
	out, err := exec.Command("sudo", "python3", "/usr/local/bin/get_co2.py").Output()
	if err != nil {
		log.Fatal(err)
	}
	CO2Value := string(out)
	return CO2Value
}

func main() {
	var (
		w = flag.Int("w", 0, "warning threshold (C)")
		c = flag.Int("c", 0, "critical threshold (C)")
	)
	flag.Parse()

	co2String := getCO2()

	s := strings.ReplaceAll(co2String, "\n", "")
	co2Value, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}

	msg := "CO2 Concentration: %vppm\n"

	fmt.Printf(msg, co2Value)
	os.Exit(nagios.Evaluate(co2Value, *w, *c))
}
