package repository

import (
	"expense-tracker/internal/config"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Expense struct {
	ID     int64   `db:"id" json:"id"`
	Title  string  `db:"title" json:"title"`
	Amount float64 `db:"amount" json:"amount"`
}

type ExpenseRepository struct {
	db *sqlx.DB
}

func NewPostgresDB(cfg *config.Config) *sqlx.DB {
	dsn := "host=" + cfg.DBHost + " port=" + cfg.DBPort + " user=" + cfg.DBUser +
		" password=" + cfg.DBPassword + " dbname=" + cfg.DBName + " sslmode=disable"

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	// Создаём таблицу, если нет
	schema := `
	CREATE TABLE IF NOT EXISTS expenses (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		amount NUMERIC(10,2) NOT NULL
	);`
	db.MustExec(schema)

	return db
}

func NewExpenseRepository(db *sqlx.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) Create(exp *Expense) error {
	query := `INSERT INTO expenses (title, amount) VALUES ($1, $2) RETURNING id`
	return r.db.QueryRow(query, exp.Title, exp.Amount).Scan(&exp.ID)
}

func (r *ExpenseRepository) GetAll() ([]Expense, error) {
	var expenses []Expense
	err := r.db.Select(&expenses, "SELECT id, title, amount FROM expenses ORDER BY id")
	return expenses, err
}

func (r *ExpenseRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM expenses WHERE id=$1", id)
	return err
}
