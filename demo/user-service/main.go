package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// User struct
type User struct {
	ID   int    `json:"id" gorm:"primaryKey"`
	Name string `json:"name"`
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("./user-service.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	app := fiber.New()

	// GET /users
	app.Get("/users", func(c *fiber.Ctx) error {
		var users []User
		db.Find(&users)
		return c.JSON(users)
	})

	// GET /users/:id
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		var user User
		if result := db.First(&user, c.Params("id")); result.Error != nil {
			return fiber.NewError(404, "User not found")
		}
		return c.JSON(user)
	})

	log.Println("Server running on :3001")
	app.Listen(":3001")
}
