package server

import (
	"errors"
	"fmt"
)


var (
	ErrStopServer = errors.New("server: stop server error")
)

type PanicError struct {
	Recovered any
	Stack 	  []byte
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("workerpool: panic in task %v", e.Recovered)
}