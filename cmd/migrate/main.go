// Command migrate applies SQL migrations (golang-migrate), similar to "alembic upgrade/downgrade".
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go-gin-template/internal/config"
)

func main() {
	log.SetFlags(0)
	up := flag.Bool("up", false, "apply pending migrations (default if no -down/-down-all)")
	down := flag.Bool("down", false, "roll back migration(s)")
	downAll := flag.Bool("down-all", false, "roll back all migrations (dangerous)")
	steps := flag.Int("steps", 0, "with -up: apply at most N; with -down: roll back N (default 1 when -down and steps=0)")
	flag.Parse()

	if *up && *down {
		log.Fatal("use either -up or -down, not both")
	}
	if *down && *downAll {
		log.Fatal("use either -down or -down-all, not both")
	}

	doUp := *up
	doDown := *down
	if !*up && !*down && !*downAll {
		doUp = true
	}
	if *steps < 0 {
		log.Fatal("-steps must be non-negative")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	dir := migrationsDir()
	abs, err := filepath.Abs(dir)
	if err != nil {
		log.Fatal(err)
	}
	if st, e := os.Stat(abs); e != nil || !st.IsDir() {
		log.Fatalf("migrations directory missing: %s", abs)
	}
	srcURL := "file://" + filepath.ToSlash(abs)
	if strings.HasPrefix(os.Getenv("DATABASE_DEBUG"), "1") {
		log.Println("migrations from", srcURL)
	}

	m, err := migrate.New(srcURL, cfg.DB.DatabaseURL())
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _, _ = m.Close() }()

	switch {
	case *downAll:
		if err := m.Down(); err != nil {
			fatalMigrate(err)
		}
		log.Println("ok: all migrations rolled back")
	case doDown:
		n := *steps
		if n == 0 {
			n = 1
		}
		if err := m.Steps(-n); err != nil {
			fatalMigrate(err)
		}
		log.Println("ok: migration(s) rolled back")
	case doUp:
		if *steps > 0 {
			if err := m.Steps(*steps); err != nil {
				fatalMigrate(err)
			}
		} else {
			if err := m.Up(); err != nil {
				fatalMigrate(err)
			}
		}
		log.Println("ok: migrations applied")
	}
}

func fatalMigrate(err error) {
	if err == migrate.ErrNoChange {
		log.Println("ok: no change (schema already at target version)")
		return
	}
	log.Fatal(err)
}

func migrationsDir() string {
	if v := os.Getenv("MIGRATIONS_PATH"); v != "" {
		return v
	}
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "migrations")
		if st, e := os.Stat(candidate); e == nil && st.IsDir() {
			return candidate
		}
	}
	return "migrations"
}
