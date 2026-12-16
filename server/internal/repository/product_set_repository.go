package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/productsets"
)

// ProductSetRepository reads and replaces product categories and their sets.
type ProductSetRepository struct {
	pool *pgxpool.Pool
}

// NewProductSetRepository creates a product set repository backed by a pgx pool.
func NewProductSetRepository(pool *pgxpool.Pool) *ProductSetRepository {
	return &ProductSetRepository{pool: pool}
}

// preferCatalog selects the catalog column unless it is missing, blank, or the
// literal "None" some imported product rows carry; then the set list's own
// text is used.
func preferCatalog(catalogColumn, ownColumn string) string {
	return fmt.Sprintf(`CASE WHEN btrim(coalesce(%[1]s, '')) NOT IN ('', 'None') THEN %[1]s ELSE %[2]s END`,
		catalogColumn, ownColumn)
}

var (
	setNameEn  = preferCatalog("p.eng", "s.name_en")
	setNameVi  = preferCatalog("p.viet", "s.name_vi")
	itemNameEn = preferCatalog("p.eng", "i.name_en")
	itemNameVi = preferCatalog("p.viet", "i.name_vi")
)

// ListCategories returns every category with its sets, in spreadsheet order.
func (r *ProductSetRepository) ListCategories(ctx context.Context) ([]models.ProductCategory, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, label, name_en, name_vi FROM product_categories ORDER BY position`)
	if err != nil {
		return nil, err
	}
	categories := []models.ProductCategory{}
	index := map[int]int{}
	for rows.Next() {
		c := models.ProductCategory{Sets: []models.ProductSetSummary{}}
		if err := rows.Scan(&c.ID, &c.Label, &c.NameEn, &c.NameVi); err != nil {
			rows.Close()
			return nil, err
		}
		index[c.ID] = len(categories)
		categories = append(categories, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = r.pool.Query(ctx, `
		SELECT s.id, s.category_id, s.label, coalesce(s.code, ''), `+setNameEn+`, `+setNameVi+`,
		       (SELECT count(*) FROM product_set_items i WHERE i.set_id = s.id)
		FROM product_sets s
		JOIN product_categories c ON c.id = s.category_id
		LEFT JOIN products p ON p.code = s.code
		ORDER BY c.position, s.position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s models.ProductSetSummary
		if err := rows.Scan(&s.ID, &s.CategoryID, &s.Label, &s.Code, &s.NameEn, &s.NameVi, &s.ItemCount); err != nil {
			return nil, err
		}
		c := &categories[index[s.CategoryID]]
		c.Sets = append(c.Sets, s)
	}
	return categories, rows.Err()
}

// GetSet returns one set with its items in order, or ErrNotFound.
func (r *ProductSetRepository) GetSet(ctx context.Context, id int) (models.ProductSet, error) {
	var set models.ProductSet
	err := r.pool.QueryRow(ctx, `
		SELECT s.id, s.category_id, s.label, coalesce(s.code, ''), `+setNameEn+`, `+setNameVi+`,
		       c.label, c.name_en, c.name_vi
		FROM product_sets s
		JOIN product_categories c ON c.id = s.category_id
		LEFT JOIN products p ON p.code = s.code
		WHERE s.id = $1`, id,
	).Scan(&set.ID, &set.CategoryID, &set.Label, &set.Code, &set.NameEn, &set.NameVi,
		&set.CategoryLabel, &set.CategoryNameEn, &set.CategoryNameVi)
	if err != nil {
		return models.ProductSet{}, mapRepositoryError(err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT i.position, i.code, `+itemNameEn+`, `+itemNameVi+`, i.quantity, p.code IS NOT NULL
		FROM product_set_items i
		LEFT JOIN products p ON p.code = i.code
		WHERE i.set_id = $1
		ORDER BY i.position`, id)
	if err != nil {
		return models.ProductSet{}, err
	}
	defer rows.Close()
	set.Items = []models.ProductSetItem{}
	for rows.Next() {
		var item models.ProductSetItem
		if err := rows.Scan(&item.Position, &item.Code, &item.NameEn, &item.NameVi, &item.Quantity, &item.InCatalog); err != nil {
			return models.ProductSet{}, err
		}
		set.Items = append(set.Items, item)
	}
	if err := rows.Err(); err != nil {
		return models.ProductSet{}, err
	}
	set.ItemCount = len(set.Items)
	return set, nil
}

// ReplaceAll swaps every category, set and item for the parsed set list in
// one transaction. Identities restart, so importing the same file again gives
// the same set IDs.
func (r *ProductSetRepository) ReplaceAll(ctx context.Context, categories []productsets.Category) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`TRUNCATE product_set_items, product_sets, product_categories RESTART IDENTITY`); err != nil {
		return err
	}

	var items [][]any
	for ci, c := range categories {
		var categoryID int
		if err := tx.QueryRow(ctx,
			`INSERT INTO product_categories (position, label, name_en, name_vi) VALUES ($1, $2, $3, $4) RETURNING id`,
			ci+1, c.Label, c.NameEn, c.NameVi,
		).Scan(&categoryID); err != nil {
			return fmt.Errorf("category %s: %w", c.Label, err)
		}

		for si, s := range c.Sets {
			var code *string
			if s.Code != "" {
				code = &s.Code
			}
			var setID int
			if err := tx.QueryRow(ctx,
				`INSERT INTO product_sets (category_id, position, label, code, name_en, name_vi)
				 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
				categoryID, si+1, s.Label, code, s.NameEn, s.NameVi,
			).Scan(&setID); err != nil {
				return fmt.Errorf("set %s%s: %w", c.Label, s.Label, err)
			}
			for ii, item := range s.Items {
				items = append(items, []any{setID, ii + 1, item.Code, item.NameEn, item.NameVi, item.Quantity})
			}
		}
	}

	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"product_set_items"},
		[]string{"set_id", "position", "code", "name_en", "name_vi", "quantity"},
		pgx.CopyFromRows(items),
	); err != nil {
		return fmt.Errorf("items: %w", err)
	}
	return tx.Commit(ctx)
}
