package wp

import (
	"fmt"
	"errors"
)

var(
	ErrPoolClosed = errors.New("workerpool: pool is stopping")
	ErrAlreadyShutdown = errors.New("workerpool: shutdown already called")
	ErrNilTask = errors.New("workerpool: empty execution funciont")
)

type PanicError struct {
	Recovered any
	Stack 	  []byte
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("workerpool: panic in task %v", e.Recovered)
}