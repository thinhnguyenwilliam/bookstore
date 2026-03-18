package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// route đơn giản
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello Echo 🚀")
	})

	e.Logger.Fatal(e.Start(":8080"))
}
