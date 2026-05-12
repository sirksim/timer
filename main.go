package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	sets := flag.Int("sets", 0, "The number of repetition")
	workInterval := flag.Int("work", 0, "The number of time to work")
	restPeriod := flag.Int("rest", 0, "The number of time to rest")

	flag.Parse()
	if *sets <= 0 || *workInterval <= 0 || *restPeriod <= 0 {
		fmt.Fprintln(os.Stderr, "Error: all flags must be positive integers")
		flag.Usage()
		os.Exit(1)
	}

	for i := 1; i <= *sets; i++ {
		fmt.Printf("Set %d out of %d\n", i, *sets)
		runPhase("Work", *workInterval)
		runPhase("Rest", *restPeriod)
	}
}

func runPhase(label string, duration int) {
	start := time.Now()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for tick := range ticker.C {
		ellapsedTime := tick.Sub(start).Round(time.Second)
		if ellapsedTime.Seconds() >= float64(duration) {
			fmt.Println("\a")
			break
		}
		fmt.Printf("\r %s: %s", label, ellapsedTime)
	}
}
