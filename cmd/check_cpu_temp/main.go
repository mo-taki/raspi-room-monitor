package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mo-taki/raspi-room-monitor/internal/nagios"
)

func main() {
	var (
		w = flag.Int("w", 0, "warning threshold (C)")
		c = flag.Int("c", 0, "critical threshold (C)")
		f = flag.String("f", "", "sysfs thermal file path")
	)
	flag.Parse()

	content, err := os.ReadFile(*f)
	if err != nil {
		fmt.Println(err)
		os.Exit(nagios.Unknown)
	}

	value, err := strconv.Atoi(strings.ReplaceAll(string(content), "\n", ""))
	if err != nil {
		fmt.Println(err)
		os.Exit(nagios.Unknown)
	}

	temp := value / 1000

	fmt.Printf("CPU Temperature is %dC\n", temp)

	os.Exit(nagios.Evaluate(temp, *w, *c))
}
