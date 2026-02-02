package server

import "github.com/gofiber/fiber/v2"

func RegisterRoute(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(
			fiber.Map{
				"msg": "hello working sir",
			},
		)
	})
}
