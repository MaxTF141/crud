package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type EnvKey string

const (
	AppEnv                  EnvKey = "APP_ENV"
	ServerPort              EnvKey = "SERVER_PORT"
	PostgressHost           EnvKey = "POSTGRES_HOST"
	PostgresUser            EnvKey = "POSTGRES_USER"
	PostgresPassword        EnvKey = "POSTGRES_PASSWORD"
	PostgresDatabase        EnvKey = "POSTGRES_DB_NAME"
	PostgresDatabaseAddress EnvKey = "POSTGRES_DB_ADDRESS"
	PostgresDatabasePort    EnvKey = "POSTGRES_DB_PORT"
)

func (key EnvKey) GetValue() string {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Could not load environment variables: %v\n", err)
	}
	// envValue := os.Getenv("POSTGRES_DB_PORT")
	envValue := os.Getenv(string(key))
	return envValue
}
