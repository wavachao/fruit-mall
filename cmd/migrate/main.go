package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fruitmall/internal/config"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/postgres"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "migrate error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	defaultDSN := strings.TrimSpace(os.Getenv("MALL_DATABASE_URL"))
	if defaultDSN == "" {
		defaultDSN = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	defaultFrom := config.Env("MALL_DATA", "data/store.json")

	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	fs.SetOutput(stderr)

	dsn := fs.String("dsn", defaultDSN, "PostgreSQL connection DSN (defaults to MALL_DATABASE_URL / DATABASE_URL)")
	fromPath := fs.String("from", defaultFrom, "Source JSON store file path (defaults to MALL_DATA / data/store.json)")
	schemaOnly := fs.Bool("schema-only", false, "Only apply SQL schema migrations without importing JSON data")
	force := fs.Bool("force", false, "Allow overwriting an existing non-empty PostgreSQL database")
	dryRun := fs.Bool("dry-run", false, "Parse JSON and print entity summary without connecting or writing to PostgreSQL")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *dryRun {
		if *schemaOnly {
			migrations, err := postgres.Migrations()
			if err != nil {
				return err
			}
			fmt.Fprintf(stdout, "[dry-run] embedded schema migrations (%d):\n", len(migrations))
			for _, m := range migrations {
				fmt.Fprintf(stdout, "  - %s\n", m.Version)
			}
			return nil
		}

		data, err := readJSONStore(*fromPath)
		if err != nil {
			return err
		}
		summary := repository.CountSummary(data)
		fmt.Fprintf(stdout, "[dry-run] parsed %s successfully (store=%q):\n", *fromPath, data.Store.Name)
		printSummary(stdout, summary)
		return nil
	}

	cleanDSN := strings.TrimSpace(*dsn)
	if cleanDSN == "" {
		return errors.New("missing PostgreSQL DSN: pass -dsn or set MALL_DATABASE_URL / DATABASE_URL")
	}

	var data *repository.StoreData
	if !*schemaOnly {
		var err error
		data, err = readJSONStore(*fromPath)
		if err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := pgxpool.New(ctx, cleanDSN)
	if err != nil {
		return fmt.Errorf("connect postgres (%s): %w", config.RedactDSN(cleanDSN), err)
	}
	defer pool.Close()

	pingCtx, pingCancel := context.WithTimeout(ctx, 15*time.Second)
	err = pool.Ping(pingCtx)
	pingCancel()
	if err != nil {
		return fmt.Errorf("ping postgres (%s): %w", config.RedactDSN(cleanDSN), err)
	}

	if *schemaOnly {
		applied, err := postgres.MigratePool(ctx, pool)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "schema migrations complete on %s (newly applied: %d)\n", config.RedactDSN(cleanDSN), applied)
		return nil
	}

	summary, err := postgres.ImportStoreData(ctx, pool, data, *force)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "imported %s into %s successfully:\n", *fromPath, config.RedactDSN(cleanDSN))
	printSummary(stdout, summary)
	return nil
}

func readJSONStore(path string) (*repository.StoreData, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return nil, errors.New("source JSON path (-from) cannot be empty")
	}
	raw, err := os.ReadFile(trimmed)
	if err != nil {
		return nil, fmt.Errorf("read JSON store %s: %w", trimmed, err)
	}
	var data repository.StoreData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parse JSON store %s: %w", trimmed, err)
	}
	repository.EnsureMaps(&data)
	return &data, nil
}

func printSummary(w io.Writer, s repository.StoreSummary) {
	fmt.Fprintf(w, "  categories:        %d\n", s.Categories)
	fmt.Fprintf(w, "  products:          %d\n", s.Products)
	fmt.Fprintf(w, "  sku_stock:         %d\n", s.Stock)
	fmt.Fprintf(w, "  campaigns:         %d\n", s.Campaigns)
	fmt.Fprintf(w, "  rewards:           %d\n", s.Rewards)
	fmt.Fprintf(w, "  group_sessions:    %d\n", s.Groups)
	fmt.Fprintf(w, "  merchants:         %d\n", s.Merchants)
	fmt.Fprintf(w, "  merchant_sessions: %d\n", s.MerchantSessions)
	fmt.Fprintf(w, "  users:             %d\n", s.Users)
	fmt.Fprintf(w, "  credentials:       %d\n", s.Credentials)
	fmt.Fprintf(w, "  customer_sessions: %d\n", s.CustomerSessions)
	fmt.Fprintf(w, "  orders:            %d\n", s.Orders)
	fmt.Fprintf(w, "  inquiries:         %d\n", s.Inquiries)
	fmt.Fprintf(w, "  reviews:           %d\n", s.Reviews)
	fmt.Fprintf(w, "  monthly_profit:    %d\n", s.MonthlyNetProfit)
}
