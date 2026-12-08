package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestFanIn(t *testing.T) {
	tests := []struct {
		name   string
		inputs [][]int
		want   []int
	}{
		{
			name:   "two channels",
			inputs: [][]int{{1, 2, 3}, {4, 5, 6}},
			want:   []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:   "three channels",
			inputs: [][]int{{1, 2}, {3, 4}, {5, 6}},
			want:   []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:   "one empty channel",
			inputs: [][]int{{}, {1, 2, 3}},
			want:   []int{1, 2, 3},
		},
		{
			name:   "all channels empty",
			inputs: [][]int{{}, {}},
			want:   []int{},
		},
		{
			name:   "duplicate values",
			inputs: [][]int{{1, 2, 2}, {2, 3}},
			want:   []int{1, 2, 2, 2, 3},
		},
		{
			name:   "different channel lengths",
			inputs: [][]int{{1}, {2, 3, 4, 5}},
			want:   []int{1, 2, 3, 4, 5},
		},
		{
			name:   "single channel",
			inputs: [][]int{{1, 2, 3}},
			want:   []int{1, 2, 3},
		},
		{
			name:   "no channels",
			inputs: [][]int{},
			want:   []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channels := make([]<-chan int, 0, len(tt.inputs))
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
			defer cancel()

			for _, input := range tt.inputs {
				channels = append(channels, toChannel(input))
			}

			out := fanIn(ctx, channels...)
			var got []int

			timeout := time.NewTimer(time.Second)
			defer timeout.Stop()

			for {
				select {
				case v, ok := <-out:
					if !ok {
						slices.Sort(got)

						if !slices.Equal(got, tt.want) {
							t.Errorf("got %v, want %v", got, tt.want)
						}

						return
					}

					got = append(got, v)

				case <-timeout.C:
					t.Fatalf("timeout: received %v", got)
				}
			}
		})
	}
}

func TestFanInCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := make(chan int)
	ch2 := make(chan int)

	out := fanIn(ctx, ch1, ch2)

	cancel()

	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("expected output channel to be closed")
		}
	case <-time.After(time.Second):
		t.Fatal("fanIn did not stop after cancellation")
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
