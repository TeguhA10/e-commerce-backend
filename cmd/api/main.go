package main

import "github.com/TeguhA10/e-commerce-backend/internal/bootstrap"

func main() {

	app := bootstrap.NewApp()

	bootstrap.Run(app)
}
