package main

import (
	"fmt"
	"time"
)

func main() {
	const sets = 5
	const workInterval = 10 * time.Second
	const restPeriod = 30

	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)

	go func() {
		for i := range uint(sets) {
			fmt.Printf("Sets %d out of %d\n", i+1, sets)
			startTime := time.Now()
			for {
				select {
				case <-done:
					return
				case tick := <-ticker.C:
					duration := tick.Sub(startTime)
					if duration == workInterval {
						// ticker.Stop()
						break
					}
					fmt.Printf("\rEllapsed Time: %s", duration.Round(time.Second).String())
				}
			}
		}
	}()
	select {}
}
