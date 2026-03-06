package main

import (
	"github.com/labstack/echo/v4"

	"jwt_sample/application/infrastructure"
)

func main() {
	e := echo.New()
	infrastructure.SetupRoutes(e)
	e.Logger.Fatal(e.Start(":8080"))
}
