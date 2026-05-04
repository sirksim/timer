package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {

	sets := flag.Int("sets", 0, "The number of repetition")
	workInterval := flag.Int("work", 0, "The number of time to work")
	restPeriod := flag.Int("rest", 0, "The number of time to rest")

	flag.Parse()
	fmt.Println(*sets)

	for i := 1; i <= *sets; i++ {
		ticker := time.NewTicker(1 * time.Second)
		fmt.Printf("Set %d out of %d\n", i, *sets)
		workTime := time.Now()
		for tick := range ticker.C {
			ellapsedTime := tick.Sub(workTime).Round(time.Second)
			if ellapsedTime.Seconds() >= float64(*workInterval) {
				fmt.Println()
				ticker.Stop()
				break
			}
			fmt.Printf("\r%s", ellapsedTime)
		}
		resTime := time.Now()
		ticker = time.NewTicker(1 * time.Second)
		for tick := range ticker.C {
			ellapsedTime := tick.Sub(resTime).Round(time.Second)
			if ellapsedTime.Seconds() >= float64(*restPeriod) {
				fmt.Println()
				ticker.Stop()
				break
			}
			fmt.Printf("\r%s", ellapsedTime)
		}
	}
}
