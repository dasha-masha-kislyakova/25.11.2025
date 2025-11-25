package main

import (
	"github.com/joho/godotenv"
	"go.uber.org/fx"
	"project/internal/app"
)

func main() {
	godotenv.Load()
	fx.New(app.Module).Run()
}
