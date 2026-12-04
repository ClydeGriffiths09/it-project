package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"project/internal/config"
	"project/internal/repository/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 || strings.TrimSpace(os.Args[1]) == "" {
		return fmt.Errorf("create-admin.run.arguments: specify a login")
	}
	password, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && len(password) == 0 {
		return fmt.Errorf("create-admin.run.readPassword: %w", err)
	}
	password = strings.TrimRight(password, "\r\n")
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("create-admin.run.validatePassword: password must contain 8 to 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("create-admin.run.hashPassword: %w", err)
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("create-admin.run.loadConfig: %w", err)
	}
	db, err := postgres.New(&cfg.Postgres)
	if err != nil {
		return fmt.Errorf("create-admin.run.connect: %w", err)
	}
	defer db.Close()
	ctx := context.Background()
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create-admin.run.begin: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `LOCK TABLE admins IN EXCLUSIVE MODE`); err != nil {
		return fmt.Errorf("create-admin.run.lock: %w", err)
	}
	var exists bool
	if err := tx.GetContext(ctx, &exists, `SELECT EXISTS (SELECT 1 FROM admins)`); err != nil {
		return fmt.Errorf("create-admin.run.check: %w", err)
	}
	if exists {
		return fmt.Errorf("create-admin.run.check: an administrator already exists")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO admins(login,password_hash) VALUES($1,$2)`, strings.TrimSpace(os.Args[1]), string(hash)); err != nil {
		return fmt.Errorf("create-admin.run.insert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create-admin.run.commit: %w", err)
	}
	fmt.Println("Administrator created")
	return nil
}
