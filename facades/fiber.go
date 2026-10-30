package facades

import (
	"log"

	"github.com/gradii/framework/contracts/route"

	"github.com/gradii/fiber"
)

func Route(driver string) route.Route {
	instance, err := fiber.App.MakeWith(fiber.BindingRoute, map[string]any{
		"driver": driver,
	})
	if err != nil {
		log.Fatalln(err)
		return nil
	}

	return instance.(*fiber.Route)
}
