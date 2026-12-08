package main

import (
	"os"

	"github.com/kilia/http-example/internal/app"
)

const devEnv = "dev"

func main() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = devEnv
	}

	application, err := app.New(env)
	if err != nil {
		panic(err)
	}

	if err := application.Run(); err != nil {
		panic(err)
	}
}