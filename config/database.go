package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DbClient *pgxpool.Pool

func InitDB() {
	connStr := "postgresql://postgres:1234@localhost:5432/db_first?sslmode=disable"

	var err error
	DbClient, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ไม่สามารถเชื่อมต่อฐานข้อมูลได้: %v\n", err)
		os.Exit(1)
	}

}

func CloseDB() {
	if DbClient != nil {
		DbClient.Close()

	}
}

func GetDB() *pgxpool.Pool {
	return DbClient
}
