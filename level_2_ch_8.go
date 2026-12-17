// LEVEL 2 - CHAPTER 8 - Multiple Channel Communication

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	ch1 := make(chan int, 5)
	ch2 := make(chan int, 5)
	ch3 := make(chan int, 5)
	
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3 * time.Second,
	)
	defer cancel()
	
	wg.Add(3)
	
	go sensor(ctx, "Temperature", []int{
		30, 22, 45, 34, 23, 27, 25, 33, 34, 40,
	}, 500 * time.Millisecond, ch1, &wg)

	go sensor(ctx, "Humidity", []int{
		70, 65, 90, 25, 57, 68, 77, 88, 93, 40,
	}, 1 * time.Second, ch2, &wg)

	go sensor(ctx, "Air Pressure", []int{
		654, 983, 389, 892, 263, 596, 473, 672, 893, 783,
	}, 750 * time.Millisecond, ch3, &wg)
	
	done := make(chan struct{})
	
	go func() {
		wg.Wait()
		close(done)
	}()
	
	for ch1 != nil || ch2 != nil || ch3 != nil {
		select {
		case temperature, ok := <-ch1:
			if !ok {
				ch1 = nil
				continue
			}
			fmt.Printf("Temperature: %d°C\n", temperature)
		case humidity, ok := <-ch2:
			if !ok {
				ch2 = nil
				continue
			}
			fmt.Printf("Humidity: %d%% RH\n", humidity)
		case airPressure, ok := <-ch3:
			if !ok {
				ch3 = nil
				continue
			}
			fmt.Printf("Air Pressure: %d hPa\n", airPressure)
		case <-ctx.Done():
			fmt.Println("Shutdown signal received")
		case <-done:
			done = nil
			fmt.Println("Sensors has been compeleted")
		}
	}
}

func sensor(
	ctx context.Context,
	name string,
	datas []int,
	interval time.Duration,
	ch chan<- int,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	defer close(ch)

	for _, data := range datas {
		select {
		case ch <- data:
		case <-ctx.Done():
			return
		}

		timer := time.NewTimer(time.Second)

		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return
		}
	}

	fmt.Printf("%s sensor compeleted\n", name)
}
