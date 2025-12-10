package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var migrationPath, pgUser, pgPass, pgHost, pgPort, pgDB, pgSSL string

	flag.StringVar(&migrationPath, "migrations-path", "", "Path to a directory containing the migration files")
	flag.StringVar(&pgUser, "pg-user", "", "PostgreSQL user")
	flag.StringVar(&pgPass, "pg-pass", "", "PostgreSQL password")
	flag.StringVar(&pgHost, "pg-host", "", "PostgreSQL host")
	flag.StringVar(&pgPort, "pg-port", "", "PostgreSQL port")
	flag.StringVar(&pgDB, "pg-db", "", "PostgreSQL database")
	flag.StringVar(&pgSSL, "pg-ssl", "disable", "PostgreSQL SSL certificate")
	flag.Parse()

	if migrationPath == "" {
		panic("migrations-path is required")
	}

	if pgUser == "" {
		panic("postgre-user is required")
	}

	if pgDB == "" {
		panic("postgre-db is required")
	}

	m, err := migrate.New(
		"file://"+migrationPath,
		fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			pgUser,
			url.QueryEscape(pgPass),
			pgHost,
			pgPort,
			pgDB,
			pgSSL,
		),
	)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Printf("all migrations is up to date")

			return
		}
		panic(err)
	}
	fmt.Println("all migrations are up to date")
}
