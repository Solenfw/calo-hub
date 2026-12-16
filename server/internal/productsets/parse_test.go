package productsets

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// row is one spreadsheet line: fill ("" for none) and the NO/EN/VI/CODE cells.
type row struct {
	fill             string
	no, en, vi, code string
}

// workbook builds an .xlsx shaped like the real set list: three empty rows,
// the header on row 4, then the given rows.
func workbook(t *testing.T, rows []row) *bytes.Reader {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	sheet := f.GetSheetName(0)
	styles := map[string]int{}
	for _, color := range []string{fillCategory, fillSet, fillContainer, "FF0000"} {
		id, err := f.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
		if err != nil {
			t.Fatal(err)
		}
		styles[color] = id
	}

	if err := f.SetSheetRow(sheet, "A4", &[]any{"NO", "MÔ TẢ TIẾNG ANH", "MÔ TẢ TIẾNG VIỆT", "CODE", "NOTE"}); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		n := i + 5
		if err := f.SetSheetRow(sheet, fmt.Sprintf("A%d", n), &[]any{r.no, r.en, r.vi, r.code}); err != nil {
			t.Fatal(err)
		}
		if r.fill != "" {
			if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", n), fmt.Sprintf("D%d", n), styles[r.fill]); err != nil {
				t.Fatal(err)
			}
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestParseStructure(t *testing.T) {
	res, err := Parse(workbook(t, []row{
		{fill: fillCategory, no: "A", en: "MODULAR RETRACTOR SYSTEMS", vi: "BÁNH MO-ĐUN SET"},
		{fill: fillSet, no: "1", en: "marTract frame, standard", vi: "Khung marTract", code: "15-924-00-04"},
		{no: "", en: "marTract bracket", vi: "Khung giữ", code: "15-920-10-07"},
		{fill: fillContainer, en: "MicroStop 30X19X9", code: "03-008-00-08"},
		{en: " storage rack ", vi: "Khay", code: " 55-801-00-04 "},
		{}, // blank separator
		{fill: fillSet, no: "2", en: "Set without code", vi: "Bộ không mã"},
		{en: "Scissors", vi: "Kéo", code: "11-401-00-07"},
		{en: "Scissors again", vi: "Kéo lần nữa", code: "11-401-00-07"},
		{fill: fillCategory, no: "B", en: "ENT OUTPATIENT", vi: "TAI MŨI HỌNG"},
		{fill: fillSet, no: "1", en: "Ear set", vi: "Bộ tai", code: "15-924-00-04"},
		{en: "Ear hook", vi: "Móc tai", code: "40-100-00-07"},
	}))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(res.Categories) != 2 || res.Categories[0].Label != "A" || res.Categories[1].NameVi != "TAI MŨI HỌNG" {
		t.Fatalf("categories = %+v", res.Categories)
	}
	a := res.Categories[0]
	if len(a.Sets) != 2 {
		t.Fatalf("category A sets = %d, want 2", len(a.Sets))
	}
	first := a.Sets[0]
	if first.Code != "15-924-00-04" || first.NameEn != "marTract frame, standard" || len(first.Items) != 2 {
		t.Fatalf("first set = %+v", first)
	}
	if first.Items[1].Code != "55-801-00-04" || first.Items[1].NameEn != "storage rack" {
		t.Fatalf("item values are not trimmed: %+v", first.Items[1])
	}
	if res.SkippedContainers != 1 {
		t.Fatalf("skipped containers = %d, want 1", res.SkippedContainers)
	}

	noCode := a.Sets[1]
	if noCode.Code != "" || len(noCode.Items) != 1 || noCode.Items[0].NameEn != "Scissors" {
		t.Fatalf("set without code / merged duplicate = %+v", noCode)
	}
	if res.MergedDuplicates != 1 {
		t.Fatalf("merged = %d, want 1", res.MergedDuplicates)
	}

	// The same set code under another category is kept as its own set.
	if b := res.Categories[1]; len(b.Sets) != 1 || b.Sets[0].Code != "15-924-00-04" || b.Sets[0].Items[0].Code != "40-100-00-07" {
		t.Fatalf("category B = %+v", b)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("warnings = %v, want none", res.Warnings)
	}
}

func TestParseQuantities(t *testing.T) {
	rows := []row{{fill: fillCategory, no: "A", en: "Cat", vi: "Cat"}, {fill: fillSet, no: "1", en: "Big set", vi: "Bộ"}}
	for i := range 400 {
		rows = append(rows, row{en: "item", vi: "món", code: fmt.Sprintf("10-%03d-00-07", i)})
	}
	// Ten copies of one code: merged into one row, total capped at 9.
	for range 10 {
		rows = append(rows, row{en: "dup", vi: "dup", code: "99-000-00-07"})
	}

	parse := func() []Item {
		res, err := Parse(workbook(t, rows))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		return res.Categories[0].Sets[0].Items
	}
	items := parse()
	if len(items) != 401 {
		t.Fatalf("items = %d, want 401 (duplicates merged)", len(items))
	}

	ones, seen := 0, map[int]bool{}
	for _, item := range items[:400] {
		if item.Quantity < 1 || item.Quantity > 8 {
			t.Fatalf("%s quantity = %d, want 1..8", item.Code, item.Quantity)
		}
		seen[item.Quantity] = true
		if item.Quantity == 1 {
			ones++
		}
	}
	if ones < 250 || ones > 350 || len(seen) < 6 {
		t.Fatalf("quantity spread: %d of 400 are 1, values seen %v; want mostly 1 with a mix of 2..8", ones, seen)
	}
	if dup := items[400]; dup.Code != "99-000-00-07" || dup.Quantity > MaxQuantity || dup.Quantity < 1 {
		t.Fatalf("merged duplicate = %+v, want one row with quantity <= %d", dup, MaxQuantity)
	}

	again := parse()
	for i := range items {
		if items[i].Quantity != again[i].Quantity {
			t.Fatalf("quantities differ between imports at %s: %d vs %d", items[i].Code, items[i].Quantity, again[i].Quantity)
		}
	}
}

func TestParseErrorsAndWarnings(t *testing.T) {
	tests := []struct {
		name    string
		rows    []row
		wantErr string
		warning string
	}{
		{name: "item before any set", rows: []row{{fill: fillCategory, no: "A", en: "Cat"}, {en: "x", code: "10-000-00-07"}}, wantErr: "outside a set"},
		{name: "set before any category", rows: []row{{fill: fillSet, no: "1", en: "Set"}}, wantErr: "before any category"},
		{name: "item without code", rows: []row{{fill: fillCategory, no: "A", en: "Cat"}, {fill: fillSet, no: "1", en: "Set"}, {en: "x"}}, wantErr: "has no code"},
		{name: "unknown fill", rows: []row{{fill: "FF0000", no: "A", en: "Cat"}}, wantErr: "unrecognised fill"},
		{name: "no categories", rows: []row{{}}, wantErr: "no categories"},
		{
			name:    "numbering mismatch is a warning",
			rows:    []row{{fill: fillCategory, no: "1", en: "Cat"}, {fill: fillSet, no: "A", en: "Set"}, {en: "x", code: "10-000-00-07"}},
			warning: "expected a letter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Parse(workbook(t, tt.rows))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if !strings.Contains(strings.Join(res.Warnings, "\n"), tt.warning) {
				t.Fatalf("warnings = %v, want one containing %q", res.Warnings, tt.warning)
			}
		})
	}
}

func TestParseRejectsMissingHeader(t *testing.T) {
	f := excelize.NewFile()
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(bytes.NewReader(buf.Bytes())); err == nil || !strings.Contains(err.Error(), "header row") {
		t.Fatalf("err = %v, want a missing-header error", err)
	}
}
