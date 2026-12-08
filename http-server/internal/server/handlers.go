package server

import (
	"net/http"
)

func SystemHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_,_ = w.Write([]byte("PONG"))
}