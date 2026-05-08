package db

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect() *pgxpool.Pool {

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/matchme?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Database connected")

	return pool
}

func RunMigrations(db *pgxpool.Pool) error {

	query, err := os.ReadFile("migrations/001_init_schema.sql")
	if err != nil {
		return err
	}

	_, err = db.Exec(context.Background(), string(query))
	return err
}
