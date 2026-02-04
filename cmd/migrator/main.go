package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var storagePatch, migrationsPath string

	flag.StringVar(&storagePatch, "storage-path", "", "path to db")
	flag.StringVar(&migrationsPath, "migration-path", "", "path to migration")
	flag.Parse()

	if storagePatch == "" {
		panic("storage-path is required")
	}
	if migrationsPath == "" {
		panic("migration-path is required")
	}



	m, err := migrate.New("file://"+migrationsPath, fmt.Sprintf("sqlite3://%s", storagePatch))

	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no migration to apply")
			return
		}
		panic(err)
	}

	fmt.Println("migration applied successfully")
}
