package models

import (
	"database/sql"
	"time"
)

type DespesaFixa struct {
	ID        int       `json:"id"`
	Nome      string    `json:"nome"`
	Valor     float64   `json:"valor"`
	CreatedAt time.Time `json:"created_at"`
}

type Salario struct {
	ID              int       `json:"id"`
	Valor           float64   `json:"valor"`
	DataAtualizacao time.Time `json:"data_atualizacao"`
}

type GastoMensal struct {
	ID           int       `json:"id"`
	Mes          string    `json:"mes"`
	FaturaAtual  float64   `json:"fatura_atual"`
	DataRegistro time.Time `json:"data_registro"`
}

type CalculoOrcamento struct {
	Salario            float64 `json:"salario"`
	TotalDespesasFixas float64 `json:"totalDespesasFixas"`
	DisponivelCartao   float64 `json:"disponivelCartao"`
	FaturaAtual        float64 `json:"faturaAtual"`
	Restante           float64 `json:"restante"`
	Mes                string  `json:"mes"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type SuccessResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type Database interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
	Query(query string, args ...any) (*sql.Rows, error)
	Close() error
}
