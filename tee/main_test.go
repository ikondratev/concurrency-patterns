package main

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestTee(t *testing.T) {
	tests := []struct {
		name      string
		input     []int
		chanCount int
	}{
		{
			name:      "two channels",
			input:     []int{1, 2, 3, 4, 5},
			chanCount: 2,
		},
		{
			name:      "three channels",
			input:     []int{1, 2, 3, 4, 5},
			chanCount: 3,
		},
		{
			name:      "single channel",
			input:     []int{1, 2, 3},
			chanCount: 1,
		},
		{
			name:      "empty input",
			input:     []int{},
			chanCount: 2,
		},
		{
			name:      "single value",
			input:     []int{42},
			chanCount: 3,
		},
		{
			name:      "duplicate values",
			input:     []int{1, 2, 2, 3, 3},
			chanCount: 2,
		},
		{
			name:      "unordered values",
			input:     []int{5, 1, 4, 2, 3},
			chanCount: 2,
		},
		{
			name:      "negative and zero values",
			input:     []int{-3, 0, 2, -1, 0},
			chanCount: 3,
		},
		{
			name:      "many channels",
			input:     []int{1, 2, 3},
			chanCount: 100,
		},
		{
			name:      "zero channels",
			input:     []int{1, 2, 3},
			chanCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(
				context.Background(),
				2*time.Second,
			)
			defer cancel()

			input := toChannel(tt.input)
			outputs := tee(ctx, input, tt.chanCount)

			if len(outputs) != tt.chanCount {
				t.Fatalf(
					"got %d channels, want %d",
					len(outputs),
					tt.chanCount,
				)
			}

			results := make([][]int, tt.chanCount)

			var wg sync.WaitGroup
			wg.Add(len(outputs))

			for i, ch := range outputs {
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

							results[i] = append(results[i], v)
						}
					}
				}()
			}

			wg.Wait()

			if ctx.Err() != nil {
				t.Fatalf("tee timeout: %v", ctx.Err())
			}

			for i, got := range results {
				if !slices.Equal(got, tt.input) {
					t.Errorf(
						"channel %d: got %v, want %v",
						i,
						got,
						tt.input,
					)
				}
			}
		})
	}
}

func TestTeeCancelWhileReading(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	input := make(chan int)
	outputs := tee(ctx, input, 3)

	cancel()

	for i, ch := range outputs {
		select {
		case _, ok := <-ch:
			if ok {
				t.Errorf("channel %d should be closed", i)
			}

		case <-time.After(time.Second):
			t.Fatalf("channel %d was not closed", i)
		}
	}
}

func TestTeeCancelWhileWriting(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	input := toChannel([]int{1, 2, 3})
	outputs := tee(ctx, input, 2)

	select {
	case v, ok := <-outputs[0]:
		if !ok || v != 1 {
			t.Fatalf("expected 1, got %d, open=%v", v, ok)
		}

	case <-time.After(time.Second):
		t.Fatal("failed to receive first value")
	}

	cancel()

	for i, ch := range outputs {
		timeout := time.NewTimer(time.Second)

	drain:
		for {
			select {
			case _, ok := <-ch:
				if !ok {
					break drain
				}

			case <-timeout.C:
				t.Fatalf("channel %d was not closed", i)
			}
		}

		timeout.Stop()
	}
}

func toChannel(values []int) <-chan int {
	ch := make(chan int, len(values))

	for _, v := range values {
		ch <- v
	}

	close(ch)

	return ch
}
