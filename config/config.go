package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Config struct {
	DBUrl     string
	AppPort   string
	JWTSecret string
}

var AppConfig Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading env variables")
	}

	AppConfig = Config{
		DBUrl:     os.Getenv("DATABASE_URL"),
		AppPort:   os.Getenv("APP_PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}
	// fmt.Print(AppConfig)
}

func ConnectDB() *sql.DB {
	db, err := sql.Open("postgres", AppConfig.DBUrl)

	if err != nil {
		log.Fatal("Failed to open DB connection: ", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to DB: ", err)
	}

	fmt.Println("✅ Connected to Postgres successfully")
	return db
}
