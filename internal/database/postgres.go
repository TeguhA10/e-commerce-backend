package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TeguhA10/e-commerce-backend/internal/config"
)

func NewPostgres(
	cfg *config.Config,
) *pgxpool.Pool {

	// ========================================
	// DSN
	// ========================================

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	// ========================================
	// PARSE CONFIG
	// ========================================

	poolConfig, err := pgxpool.ParseConfig(
		dsn,
	)

	if err != nil {
		log.Fatal(err)
	}

	// ========================================
	// FIX SUPABASE / PGBOUNCER
	// ========================================

	poolConfig.ConnConfig.DefaultQueryExecMode =
		pgx.QueryExecModeSimpleProtocol

	// ========================================
	// OPTIONAL POOL CONFIG
	// ========================================

	poolConfig.MaxConns = 20
	poolConfig.MinConns = 5

	// ========================================
	// CREATE POOL
	// ========================================

	db, err := pgxpool.NewWithConfig(
		context.Background(),
		poolConfig,
	)

	if err != nil {
		log.Fatal(err)
	}

	// ========================================
	// TEST CONNECTION
	// ========================================

	err = db.Ping(
		context.Background(),
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("postgres connected")

	return db
}
