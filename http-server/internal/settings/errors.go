package settings

import "errors"

var (
	ErrLoadSettings = errors.New("settings: error log settings")
	ErrParseFile = errors.New("settings: pase file error")
)