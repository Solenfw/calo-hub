package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/solenfw/calo-hub/internal/productsets"
)

// seedProductSets loads two catalog products and imports a small set list:
// one item code is in the catalog (its descriptions should win), one has
// English "None" in the catalog (English falls back), one is not in the
// catalog at all.
func seedProductSets(t *testing.T) *ProductSetRepository {
	t.Helper()
	pool := repositoryTestPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		TRUNCATE product_set_items, product_sets, product_categories, code_conversions,
		         report_products, report_list, images, products, brands
		RESTART IDENTITY CASCADE;

		INSERT INTO brands (code, name) VALUES ('Martin', 'Martin');
		INSERT INTO products (code, eng, viet, alternative, brand) VALUES
			('15-920-10-07', 'Catalog bracket', 'Khung catalog', '', 'Martin'),
			('15-920-30-07', 'None', 'Thanh catalog', '', 'Martin'),
			('15-924-00-04', 'Catalog frame set', 'Bộ khung catalog', '', 'Martin');
	`); err != nil {
		t.Fatalf("seed products: %v", err)
	}

	repo := NewProductSetRepository(pool)
	if err := repo.ReplaceAll(ctx, []productsets.Category{
		{Label: "A", NameEn: "MODULAR RETRACTOR SYSTEMS", NameVi: "BÁNH MO-ĐUN SET", Sets: []productsets.Set{
			{Label: "1", Code: "15-924-00-04", NameEn: "sheet frame set", NameVi: "bộ khung sheet", Items: []productsets.Item{
				{Code: "15-920-10-07", NameEn: "sheet bracket", NameVi: "khung sheet", Quantity: 2},
				{Code: "15-920-30-07", NameEn: "sheet rod", NameVi: "thanh sheet", Quantity: 1},
				{Code: "03-001-00-01", NameEn: "sheet only item", NameVi: "chỉ có trong sheet", Quantity: 9},
			}},
			{Label: "2", Code: "", NameEn: "Set without code", NameVi: "Bộ không mã", Items: []productsets.Item{
				{Code: "15-920-10-07", NameEn: "x", NameVi: "x", Quantity: 1},
			}},
		}},
		{Label: "B", NameEn: "ENT OUTPATIENT", NameVi: "TAI MŨI HỌNG", Sets: []productsets.Set{
			{Label: "1", Code: "15-924-00-04", NameEn: "same set code, other category", NameVi: "y", Items: []productsets.Item{
				{Code: "40-100-00-07", NameEn: "Ear hook", NameVi: "Móc tai", Quantity: 3},
			}},
		}},
	}); err != nil {
		t.Fatalf("ReplaceAll: %v", err)
	}
	return repo
}

func TestProductSetRepositoryListCategories(t *testing.T) {
	repo := seedProductSets(t)

	categories, err := repo.ListCategories(context.Background())
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(categories) != 2 || categories[0].Label != "A" || categories[1].Label != "B" {
		t.Fatalf("categories = %+v, want A then B", categories)
	}
	a := categories[0]
	if a.NameEn != "MODULAR RETRACTOR SYSTEMS" || len(a.Sets) != 2 {
		t.Fatalf("category A = %+v", a)
	}
	// Set code in the catalog: catalog names win.
	if s := a.Sets[0]; s.Label != "1" || s.Code != "15-924-00-04" || s.NameEn != "Catalog frame set" || s.NameVi != "Bộ khung catalog" || s.ItemCount != 3 {
		t.Fatalf("set A1 = %+v", s)
	}
	// No set code: sheet names.
	if s := a.Sets[1]; s.Code != "" || s.NameEn != "Set without code" || s.ItemCount != 1 {
		t.Fatalf("set A2 = %+v", s)
	}
	if s := categories[1].Sets[0]; s.Code != "15-924-00-04" || s.ItemCount != 1 {
		t.Fatalf("set B1 = %+v (same set code kept under its own category)", s)
	}
}

func TestProductSetRepositoryGetSet(t *testing.T) {
	repo := seedProductSets(t)
	ctx := context.Background()

	set, err := repo.GetSet(ctx, 1)
	if err != nil {
		t.Fatalf("GetSet: %v", err)
	}
	if set.CategoryLabel != "A" || set.CategoryNameVi != "BÁNH MO-ĐUN SET" || set.NameEn != "Catalog frame set" || set.ItemCount != 3 {
		t.Fatalf("set header = %+v", set.ProductSetSummary)
	}

	type item struct {
		code, en, vi string
		qty          int
		inCatalog    bool
	}
	var got []item
	for _, i := range set.Items {
		got = append(got, item{i.Code, i.NameEn, i.NameVi, i.Quantity, i.InCatalog})
	}
	want := []item{
		{"15-920-10-07", "Catalog bracket", "Khung catalog", 2, true},       // catalog wins
		{"15-920-30-07", "sheet rod", "Thanh catalog", 1, true},             // catalog "None" English falls back
		{"03-001-00-01", "sheet only item", "chỉ có trong sheet", 9, false}, // not in catalog
	}
	if len(got) != len(want) {
		t.Fatalf("items = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i+1, got[i], want[i])
		}
	}

	if _, err := repo.GetSet(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing set error = %v, want ErrNotFound", err)
	}
}

func TestProductSetRepositoryReplaceAll(t *testing.T) {
	repo := seedProductSets(t)
	ctx := context.Background()

	// A second import replaces everything and restarts IDs.
	if err := repo.ReplaceAll(ctx, []productsets.Category{
		{Label: "Z", NameEn: "ONLY", NameVi: "CHỈ", Sets: []productsets.Set{
			{Label: "1", NameEn: "Solo", NameVi: "Đơn", Items: []productsets.Item{{Code: "10-000-00-07", NameEn: "a", NameVi: "a", Quantity: 1}}},
		}},
	}); err != nil {
		t.Fatalf("second ReplaceAll: %v", err)
	}
	categories, err := repo.ListCategories(ctx)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(categories) != 1 || categories[0].Label != "Z" || categories[0].ID != 1 || categories[0].Sets[0].ID != 1 {
		t.Fatalf("after re-import = %+v, want only Z with restarted IDs", categories)
	}

	// A failing import (quantity out of range) changes nothing.
	err = repo.ReplaceAll(ctx, []productsets.Category{
		{Label: "Y", NameEn: "BAD", NameVi: "BAD", Sets: []productsets.Set{
			{Label: "1", NameEn: "Bad", NameVi: "Bad", Items: []productsets.Item{{Code: "10-000-00-07", NameEn: "a", NameVi: "a", Quantity: 10}}},
		}},
	})
	if err == nil {
		t.Fatal("import with quantity 10 succeeded; want the CHECK constraint to reject it")
	}
	categories, _ = repo.ListCategories(ctx)
	if len(categories) != 1 || categories[0].Label != "Z" {
		t.Fatalf("after failed import = %+v, want the previous data untouched", categories)
	}
}
