// Command sets imports the KLS Martin set list (.xlsx) into the product
// category tables, replacing whatever was there.
//
//	sets import -file kls_martin_product_all_sets.xlsx [-dry-run]
//
// Like cmd/user it connects to DATABASE_URL only. -dry-run parses the file and
// prints the summary without touching the database.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/solenfw/calo-hub/internal/db"
	"github.com/solenfw/calo-hub/internal/productsets"
	"github.com/solenfw/calo-hub/internal/repository"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] != "import" {
		fmt.Fprintln(os.Stderr, "usage: sets import -file SETS.xlsx [-dry-run]")
		return errors.New("missing command")
	}
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	path := flags.String("file", "", "set list workbook (.xlsx)")
	dryRun := flags.Bool("dry-run", false, "parse and summarize without writing")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if *path == "" {
		return errors.New("-file is required")
	}

	file, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer file.Close()
	result, err := productsets.Parse(file)
	if err != nil {
		return err
	}
	printSummary(result)
	if *dryRun {
		fmt.Println("dry run: nothing written")
		return nil
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := repository.NewProductSetRepository(pool).ReplaceAll(ctx, result.Categories); err != nil {
		return fmt.Errorf("import failed, nothing was changed: %w", err)
	}
	fmt.Println("imported: previous categories, sets and items were replaced")
	return nil
}

func printSummary(r *productsets.Result) {
	sets, items, units, noCode := 0, 0, 0, 0
	for _, c := range r.Categories {
		sets += len(c.Sets)
		for _, s := range c.Sets {
			if s.Code == "" {
				noCode++
			}
			items += len(s.Items)
			for _, item := range s.Items {
				units += item.Quantity
			}
		}
	}
	fmt.Printf("categories: %d\nsets:       %d (%d without a set code)\nitems:      %d (%d units)\n", len(r.Categories), sets, noCode, items, units)
	fmt.Printf("skipped:    %d container rows\nmerged:     %d repeated codes within a set\n", r.SkippedContainers, r.MergedDuplicates)
	for _, w := range r.Warnings {
		fmt.Println("warning:", w)
	}
}
