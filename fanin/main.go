package main

import (
	"context"
	"sync"
)

func fanIn(ctx context.Context, chans ...<-chan int) <-chan int {
	out := make(chan int)

	go func() {
		var wg sync.WaitGroup
		for _, ch := range chans {
			wg.Add(1)
			go func() {
				defer wg.Done()

				for {
					select {
					case <-ctx.Done():
						return
					case v, ok := <-ch:
						if !ok {
							return
						}
						select {
						case <-ctx.Done():
							return
						case out <- v:
						}
					}
				}
			}()
		}

		wg.Wait()
		close(out)
	}()

	return out
}

func main() {}
