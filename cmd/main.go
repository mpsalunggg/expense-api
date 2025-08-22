package main

import (
	"expense-api/config"
	"expense-api/internal/router"
)

func main() {
	db := config.InitDB()
	r := router.SetupRouter(db)

	r.Run(":8080")
}
