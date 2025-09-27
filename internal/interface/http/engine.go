package http

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	loggerConfig = middleware.LoggerConfig{
		Format:           "${remote_ip} - - [${time_custom}] \"${method} ${uri} ${protocol}\" ${status} ${bytes_out} \"${referer}\" \"${user_agent}\" ${latency_human} ${id}\n",
		CustomTimeFormat: "02/Jan/2006:15:04:05 -0700",
	}
	corsConfig = middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
	}
)

func EchoEngine() *echo.Echo {
	e := echo.New()

	// Options
	e.HideBanner = true

	// Middlewares
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.LoggerWithConfig(loggerConfig))
	e.Use(middleware.Secure())
	e.Use(middleware.CORSWithConfig(corsConfig))
	e.Use(middleware.Gzip())

	return e
}
