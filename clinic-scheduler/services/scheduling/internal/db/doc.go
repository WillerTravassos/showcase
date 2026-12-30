// Package db holds the scheduling database queries: queries.sql, and the Go code sqlc
// generates from it and the migrations (ADR 0006).
package db

//go:generate sqlc generate --file ../../sqlc.yaml
