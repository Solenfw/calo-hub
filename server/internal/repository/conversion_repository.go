package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/solenfw/calo-hub/internal/models"
)

// ConversionRepository reads brands and the code_conversions mapping table.
type ConversionRepository struct {
	pool *pgxpool.Pool
}

// NewConversionRepository creates a conversion repository backed by a pgx pool.
func NewConversionRepository(pool *pgxpool.Pool) *ConversionRepository {
	return &ConversionRepository{pool: pool}
}

// ListBrands returns every registered brand ordered by display name.
func (r *ConversionRepository) ListBrands(ctx context.Context) ([]models.Brand, error) {
	rows, err := r.pool.Query(ctx, `SELECT code, name FROM brands ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.Brand])
}

// GetProductsByCodes returns the catalog products whose codes are in codes.
// Catalog codes are stored uppercase, so callers should uppercase their input.
// Missing codes are simply absent from the result.
func (r *ConversionRepository) GetProductsByCodes(ctx context.Context, codes []string) ([]models.Products, error) {
	if len(codes) == 0 {
		return []models.Products{}, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT code, eng, viet, alternative, brand FROM products WHERE code = ANY($1::text[])`, codes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.Products])
}

// GetConversions returns, for each source code, the products of targetBrand it
// converts to, ordered by source code then target code.
func (r *ConversionRepository) GetConversions(ctx context.Context, sourceCodes []string, targetBrand string) ([]models.ConversionMatch, error) {
	if len(sourceCodes) == 0 {
		return []models.ConversionMatch{}, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT c.source_code, t.code, t.eng, t.viet, t.alternative, t.brand
		FROM code_conversions c
		JOIN products t ON t.code = c.target_code
		WHERE c.source_code = ANY($1::text[]) AND t.brand = $2
		ORDER BY c.source_code, t.code`,
		sourceCodes, targetBrand)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []models.ConversionMatch{}
	for rows.Next() {
		var m models.ConversionMatch
		if err := rows.Scan(&m.SourceCode, &m.Target.Code, &m.Target.Eng, &m.Target.Viet, &m.Target.Alternative, &m.Target.Brand); err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}
