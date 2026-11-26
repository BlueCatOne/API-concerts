package main

import (
	"API/handlers"
	"API/structures"
	"encoding/json"
	"log"
	"strconv"

	fiber "github.com/gofiber/fiber/v3"
	sqlite "gorm.io/driver/sqlite"
	gorm "gorm.io/gorm"
)

func main() {
	app := fiber.New()
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{}) // ouvre la base de données

	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&structures.Artist{}) // créé une table correspondant à la structure Artist

	app.Get("/artist", func(c fiber.Ctx) error {
		boolean, artists := handlers.Get(db)
		if boolean {
			return c.JSON(artists)
		} else {
			return c.SendStatus(500)
		}
	})

	app.Get("/artist/:id", func(c fiber.Ctx) error {
		id_int, err := strconv.Atoi(c.Params("id"))
		boolean, artists := handlers.GetID(db, id_int)
		if err != nil {
			return c.SendStatus(400) // erreur si id mise dans l'adresse n'est pas bonne
		}
		if boolean == false {
			return c.SendStatus(404)
		} else {
			return c.JSON(artists)
		}
	})

	app.Post("/artist", func(c fiber.Ctx) error {
		body := c.Body()
		artist := structures.Artist{}
		json.Unmarshal(body, &artist)
		boolean := handlers.Post(db, artist)
		if err != nil {
			return c.SendStatus(400) // erreur si id mise dans l'adresse n'est pas bonne
		}
		if boolean == false {
			return c.SendStatus(404)
		}
		return nil
	})

	app.Put("/artist/:id", func(c fiber.Ctx) error {
		body := c.Body()
		artist := structures.Artist{}
		json.Unmarshal(body, &artist)
		id_int, err := strconv.Atoi(c.Params("id"))
		boolean := handlers.Put(db, uint(id_int), artist)
		if err != nil {
			return c.SendStatus(400) // erreur si id mise dans l'adresse n'est pas bonne
		}
		if boolean == false {
			return c.SendStatus(404)
		}
		return nil
	})

	app.Delete("/artist/:id", func(c fiber.Ctx) error {
		id_int, err := strconv.Atoi(c.Params("id"))
		boolean := handlers.Delete(db, id_int)
		if err != nil {
			return c.SendStatus(400) // erreur si id mise dans l'adresse n'est pas bonne
		}
		if boolean == false {
			return c.SendStatus(404)
		}
		return nil
	})

	log.Fatal(app.Listen(":8080"))
}
