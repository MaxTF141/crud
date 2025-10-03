package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	user  = PostgresUser.GetValue()
	pass  = PostgresPassword.GetValue()
	host  = PostgressHost.GetValue()
	port  = PostgresDatabasePort.GetValue()
	name  = PostgresDatabase.GetValue()
	dberr error
	pool  *pgxpool.Pool
)

func StartUpDatabase() (*pgxpool.Pool, error) {
	pool, dberr = pgxpool.New(context.Background(), fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, name))
	if dberr != nil {
		log.Fatalf("Database connection failed: %v\n", dberr)
		// return nil, fmt.Errorf("unable to connect to database: %w", dberr)
	}

	_, err := pool.Exec(context.Background(),
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`)
	if err != nil {
		fmt.Println("Database query error:", err)
		return pool, fmt.Errorf("table creation failed: %w", err)
	}

	fmt.Println("✅ Connected to PostgreSQL and ensured users table exists")
	return pool, nil
}

func fetchAll(app *App) (User, error) {
	var user User
	rows, err := app.dbPool.Query(context.Background(), `SELECT id, name, email FROM users`)
	if err != nil {
		fmt.Println("Database error:", err)
		// http.Error(w, "Database query error", http.StatusInternalServerError)
		return user, fmt.Errorf("database query error: %s", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name, email string
		if err := rows.Scan(&id, &name, &email); err != nil {
			// http.Error(w, "Row scan error", http.StatusInternalServerError)
			return user, fmt.Errorf("row scan error: %s", err)
		}
		if id == 0 {
			return user, errors.New("no rows were returned")
		}
		user = User{
			ID:    id,
			Name:  name,
			Email: email,
		}
		fmt.Printf("User: %d, %s, %s\n", id, name, email)
	}

	return user, nil

}
