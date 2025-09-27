package middleware

import "github.com/labstack/echo/v4"

type AuthConfig struct {
}

func defaultConfig() AuthConfig {
	return AuthConfig{}
}

func Auth() echo.MiddlewareFunc {
	c := defaultConfig()
	_ = c
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			return next(c)
		}
	}
}

func AuthWithConfig(c AuthConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			return next(c)
		}
	}
}
