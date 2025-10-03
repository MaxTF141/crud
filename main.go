package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	dbPool *pgxpool.Pool
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	pool, dberr = StartUpDatabase()
	if dberr != nil {
		log.Fatalf("Failed to startup db: %s", dberr)
	}
	app := &App{dbPool: pool}
	defer pool.Close()

	r := mux.NewRouter()
	// Define endpoints
	r.HandleFunc("/", HomeHandler).Methods("GET")
	r.HandleFunc("/create", CreateHandler).Methods("POST")
	r.HandleFunc("/read", app.GetAll).Methods("GET")
	// r.HandleFunc("/read/{id}", ReadHandler).Methods("GET")
	r.HandleFunc("/update/{id}", UpdateHandler).Methods("PUT")
	r.HandleFunc("/delete/{id}", DeleteHandler).Methods("DELETE")

	// Start the server
	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Welcome to the CRUD API"))
}

func CreateHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Create endpoint hit"))
}

func (app *App) GetAll(w http.ResponseWriter, r *http.Request) {
	user, err := fetchAll(app)
	if err != nil {
		http.Error(w, fmt.Sprintf("%s", err), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	sendJSON(w, user)
}

func UpdateHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Update endpoint hit for ID: %s", id)))
}

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Delete endpoint hit for ID: %s", id)))
}

func sendJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
