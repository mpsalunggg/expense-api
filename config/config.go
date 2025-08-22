package config

import (
	"expense-api/internal/expense"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

func InitDB() *gorm.DB {
	host := "localhost"
	port := "5432"
	user := "expense_user"
	pass := "expense_pass"
	name := "expense_db"

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, user, pass, name, port,
	)

	fmt.Println("[DEBUG] DSN:", dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("[DB] connection gagal:", err)
	}

	if err := db.AutoMigrate(&expense.Expense{}); err != nil {
		log.Fatal("[DB] gagal migrate:", err)
	}

	return db
}
