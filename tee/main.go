package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func generate(ctx context.Context) chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for i := range 10 {
			select {
			case <-ctx.Done():
				return
			case out <- i + 1:
			}
		}
	}()

	return out
}

func tee(ctx context.Context, input <-chan int, chCount int) []chan int {
	chans := make([]chan int, chCount)
	for i := range chCount {
		chans[i] = make(chan int)
	}

	go func() {
		for i := range chCount {
			defer close(chans[i])
		}

		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-input:
				if !ok {
					return
				}

				var wg sync.WaitGroup
				for i := range chCount {
					wg.Add(1)
					go func() {
						defer wg.Done()

						select {
						case <-ctx.Done():
							return
						case chans[i] <- v:
						}
					}()
				}
				wg.Wait()
			}
		}
	}()

	return chans
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	chans := tee(ctx, generate(ctx), 2)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for v := range chans[0] {
			fmt.Println("Write log:", v)
		}
	}()

	go func() {
		defer wg.Done()
		for v := range chans[1] {
			time.Sleep(1 * time.Second)
			fmt.Println("Write metrics", v)
		}
	}()

	wg.Wait()
}
