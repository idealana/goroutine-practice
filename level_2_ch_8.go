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
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	wg.Add(3)
	
	go temperature(ctx, ch1, &wg)
	go humidity(ctx, ch2, &wg)
	go airPressure(ctx, ch3, &wg)
	
	done := make(chan struct{})
	
	go func() {
		wg.Wait()
		close(done)
	}()
	
	for ch1 != nil || ch2 != nil || ch3 != nil || done != nil {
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

func temperature(ctx context.Context, ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch)

	datas := []int{30, 22, 45, 34, 23, 27, 25, 33, 34, 40}
	for _, data := range datas {
		select {
		case ch <- data:
			time.Sleep(500 * time.Millisecond)
		case <-ctx.Done():
			return
		}
	}
}

func humidity(ctx context.Context, ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch)

	datas := []int{70, 65, 90, 25, 57, 68, 77, 88, 93, 40}
	for _, data := range datas {
		select {
		case ch <- data:
			time.Sleep(1 * time.Second)
		case <-ctx.Done():
			return
		}
	}
}

func airPressure(ctx context.Context, ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch)

	datas := []int{654, 983, 389, 892, 263, 596, 473, 672, 893, 783}
	for _, data := range datas {
		select {
		case ch <- data:
			time.Sleep(750 * time.Millisecond)
		case <-ctx.Done():
			return
		}
	}
}
