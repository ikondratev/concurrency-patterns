package storage

import "errors"

var (
	ErrTimeoutOpenStorage = errors.New("storage: time out to open")
	ErrOpenStorage = errors.New("storage: fail to open")
	ErrCloseDb = errors.New("storage: error to close db")
)