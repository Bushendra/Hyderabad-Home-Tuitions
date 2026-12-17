package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bushendra/hyderabad-home-tuitions/internal/config"
)

func NewDatabase(cfg *config.Config) *pgxpool.Pool {

	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)

	if err != nil {
		log.Fatal("Failed to create database pool:", err)
	}

	err = db.Ping(context.Background())

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Connected to PostgreSQL successfully!")

	return db
}