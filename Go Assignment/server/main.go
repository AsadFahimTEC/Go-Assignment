package main

import (
	"spotsync/config"

	"github.com/labstack/echo/v4"
)

func main() {

	cfg := config.LoadConfig()

	db := config.ConnectDB(cfg)

	_ = db

	e := echo.New()

	e.GET("/", func(c echo.Context) error {

		return c.JSON(200, map[string]string{
			"message": "SpotSync API Running",
		})

	})

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
