package middleware

import (
	"log"
	"time"

	"github.com/labstack/echo/v4"
)

func Logger(next echo.HandlerFunc) echo.HandlerFunc {

	return func(c echo.Context) error {

		start := time.Now()

		req := c.Request()
		res := c.Response()

		err := next(c)

		stop := time.Now()

		latency := stop.Sub(start)

		log.Printf(
			"[%s] %s %s | Status:%d | IP:%s | Latency:%s",
			req.Method,
			req.RequestURI,
			req.Proto,
			res.Status,
			c.RealIP(),
			latency,
		)

		return err
	}
}
