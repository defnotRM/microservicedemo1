package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Order struct {
	ID     int    `json:"id" gorm:"primaryKey"`
	Item   string `json:"item"`
	UserId int    `json:"userId"`
}

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type OrderDetail struct {
	OrderID int    `json:"orderId"`
	Item    string `json:"item"`
	User    User   `json:"user"`
}

func fetchUser(userID int) (*User, error) {
	resp, err := http.Get(fmt.Sprintf("http://localhost:3001/users/%d", userID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user not found")
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("./order-service.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	app := fiber.New()

	// API Composition: รวมข้อมูล order + user
	app.Get("/orders", func(c *fiber.Ctx) error {
		var details []OrderDetail
		var orders []Order
		db.Find(&orders)

		for _, o := range orders {
			// fmt.Println("Order ID:", o.ID, "UserID:", o.UserId)
			user, err := fetchUser(o.UserId)
			if err != nil {
				continue
			}

			details = append(details, OrderDetail{
				OrderID: o.ID,
				Item:    o.Item,
				User:    *user,
			})
		}
		return c.JSON(details)
	})

	app.Listen(":3002")
}
