package repository

import (
	"context"
	"reflect"
	"testing"

	"github.com/solenfw/calo-hub/internal/models"
)

// seedConversionFixtures registers three brands with directed, many-to-one
// mappings like the real data: two Martin codes map to one Aesculap code,
// which maps back to only one of them; one Martin code also has a Stema twin.
func seedConversionFixtures(t *testing.T) *ConversionRepository {
	t.Helper()
	pool := repositoryTestPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `
		TRUNCATE code_conversions, report_products, report_list, images, products, brands
		RESTART IDENTITY CASCADE;

		INSERT INTO brands (code, name) VALUES
			('Martin', 'Martin'), ('BBraun', 'Aesculap (B. Braun)'), ('Stema', 'Stema');

		INSERT INTO products (code, eng, viet, alternative, brand) VALUES
			('10-000-01-07', 'Martin knife', 'Dao Martin', 'BA503R', 'Martin'),
			('10-000-02-07', 'Martin knife 2', 'Dao Martin 2', 'BA503R', 'Martin'),
			('BA503R', 'Aesculap knife', 'Dao Aesculap', '10-000-01-07', 'BBraun'),
			('GC461R', 'None', 'Mui khoan', '99-999-99-99', 'BBraun'),
			('ST-1', 'Stema knife', 'Dao Stema', '', 'Stema');

		INSERT INTO code_conversions (source_code, target_code) VALUES
			('10-000-01-07', 'BA503R'),
			('10-000-02-07', 'BA503R'),
			('BA503R', '10-000-01-07'),
			('10-000-01-07', 'ST-1');
	`); err != nil {
		t.Fatalf("seed conversion fixtures: %v", err)
	}
	return NewConversionRepository(pool)
}

func TestConversionRepositoryListBrands(t *testing.T) {
	repo := seedConversionFixtures(t)

	brands, err := repo.ListBrands(context.Background())
	if err != nil {
		t.Fatalf("ListBrands: %v", err)
	}
	want := []models.Brand{
		{Code: "BBraun", Name: "Aesculap (B. Braun)"},
		{Code: "Martin", Name: "Martin"},
		{Code: "Stema", Name: "Stema"},
	}
	if !reflect.DeepEqual(brands, want) {
		t.Fatalf("brands = %+v, want %+v (ordered by name)", brands, want)
	}
}

func TestConversionRepositoryGetProductsByCodes(t *testing.T) {
	repo := seedConversionFixtures(t)

	products, err := repo.GetProductsByCodes(context.Background(), []string{"BA503R", "NOPE", "10-000-01-07"})
	if err != nil {
		t.Fatalf("GetProductsByCodes: %v", err)
	}
	if got := productCodes(products); len(got) != 2 {
		t.Fatalf("codes = %v, want BA503R and 10-000-01-07 only", got)
	}

	empty, err := repo.GetProductsByCodes(context.Background(), nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty lookup = %v, %v; want no rows", empty, err)
	}
}

func TestConversionRepositoryGetConversions(t *testing.T) {
	repo := seedConversionFixtures(t)
	ctx := context.Background()

	targets := func(matches []models.ConversionMatch) map[string][]string {
		out := map[string][]string{}
		for _, m := range matches {
			out[m.SourceCode] = append(out[m.SourceCode], m.Target.Code)
		}
		return out
	}

	tests := []struct {
		name    string
		sources []string
		brand   string
		want    map[string][]string
	}{
		{
			name:    "many Martin codes share one Aesculap code",
			sources: []string{"10-000-01-07", "10-000-02-07"},
			brand:   "BBraun",
			want:    map[string][]string{"10-000-01-07": {"BA503R"}, "10-000-02-07": {"BA503R"}},
		},
		{
			name:    "reverse direction only returns explicit mappings",
			sources: []string{"BA503R"},
			brand:   "Martin",
			want:    map[string][]string{"BA503R": {"10-000-01-07"}},
		},
		{
			name:    "target brand filters the mappings",
			sources: []string{"10-000-01-07"},
			brand:   "Stema",
			want:    map[string][]string{"10-000-01-07": {"ST-1"}},
		},
		{
			name:    "code without a mapping",
			sources: []string{"GC461R"},
			brand:   "Martin",
			want:    map[string][]string{},
		},
		{
			name:    "no sources",
			sources: nil,
			brand:   "Martin",
			want:    map[string][]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := repo.GetConversions(ctx, tt.sources, tt.brand)
			if err != nil {
				t.Fatalf("GetConversions: %v", err)
			}
			if got := targets(matches); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("matches = %v, want %v", got, tt.want)
			}
		})
	}

	matches, _ := repo.GetConversions(ctx, []string{"BA503R"}, "Martin")
	if matches[0].Target.Eng != "Martin knife" || matches[0].Target.Brand != "Martin" {
		t.Fatalf("target product = %+v, want the full Martin product row", matches[0].Target)
	}
}

func TestConversionSchemaConstraints(t *testing.T) {
	seedConversionFixtures(t)
	pool := repositoryTestPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx,
		`INSERT INTO products (code, eng, viet, alternative, brand) VALUES ('X-1', 'x', 'x', '', 'Unregistered')`,
	); err == nil {
		t.Fatal("inserted a product with an unregistered brand; want a foreign key error")
	}

	if _, err := pool.Exec(ctx, `DELETE FROM products WHERE code = 'BA503R'`); err != nil {
		t.Fatalf("delete product: %v", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM code_conversions WHERE source_code = 'BA503R' OR target_code = 'BA503R'`,
	).Scan(&remaining); err != nil {
		t.Fatalf("count conversions: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("conversions left for a deleted product = %d, want 0", remaining)
	}
}
