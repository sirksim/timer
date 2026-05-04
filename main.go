package main

import (
	"fmt"
	"time"
)

func main() {
	const sets = 5
	const workInterval = 3 * time.Second
	const restPeriod = 30 * time.Second
	for i := 1; i <= sets; i++ {
		ticker := time.NewTicker(1 * time.Second)
		fmt.Printf("Set %d out of %d\n", i, sets)
		workTime := time.Now()
		for tick := range ticker.C {
			ellapsedTime := tick.Sub(workTime).Round(time.Second)
			fmt.Printf("\r%s", ellapsedTime)
			if ellapsedTime >= workInterval {
				fmt.Println()
				ticker.Stop()
				break
			}
		}
		resTime := time.Now()
		ticker = time.NewTicker(1 * time.Second)
		for tick := range ticker.C {
			ellapsedTime := tick.Sub(resTime).Round(time.Second)
			fmt.Printf("\r%s", ellapsedTime)
			if ellapsedTime >= restPeriod {
				fmt.Println()
				ticker.Stop()
				break
			}
		}
	}
}
