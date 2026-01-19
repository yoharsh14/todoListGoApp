package config

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDatabase() {
	var err error

	dsn := "postgres://postgres:root@localhost:5432/MyApp"
	DB, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Panic("Unable to connect to database: %v", err)
	}

	err = DB.Ping(context.Background())

	if err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	log.Println("Database connected")
}
