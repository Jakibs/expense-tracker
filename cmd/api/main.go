package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"expense-tracker/internal/config"
	"expense-tracker/internal/repository"
)

func main() {
	cfg := config.LoadConfig()
	db := repository.NewPostgresDB(cfg)
	log.Println("Connected to PostgreSQL")

	expenseRepo := repository.NewExpenseRepository(db)

	mux := http.NewServeMux()

	mux.HandleFunc("/expenses", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			expenses, err := expenseRepo.GetAll()
			if err != nil {
				http.Error(w, "Failed to get expenses", http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(expenses)
			return
		}

		if r.Method == http.MethodPost {
			var e repository.Expense
			if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}
			if err := expenseRepo.Create(&e); err != nil {
				http.Error(w, "Failed to create expense", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(e)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/expenses/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		idStr := strings.TrimPrefix(r.URL.Path, "/expenses/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := expenseRepo.Delete(id); err != nil {
			http.Error(w, "Failed to delete expense", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	log.Printf("Server started on port %s", cfg.AppPort)
	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, mux))
}
