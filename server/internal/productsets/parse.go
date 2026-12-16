// Package productsets reads the KLS Martin set list (an .xlsx where row fills
// mark structure) into categories, sets and items for import.
//
// Layout: a header row starting with "NO", then rows of NO | English |
// Vietnamese | CODE. Row fill decides what a row is:
//
//	FFC000 (dark yellow)  category, NO is a letter (A, B, ...)
//	4EA72E (green)        set, NO is a number; CODE is the set code (optional)
//	FFFF00 (light yellow) sterilization container line: skipped
//	no fill               item of the current set
//
// Blank rows separate sets and are ignored.
package productsets

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	fillCategory  = "FFC000"
	fillSet       = "4EA72E"
	fillContainer = "FFFF00"

	// MaxQuantity is the largest quantity any code may have within a set.
	MaxQuantity = 9
)

// Category is a dark-yellow row and the sets under it.
type Category struct {
	Label  string
	NameEn string
	NameVi string
	Sets   []Set
}

// Set is a green row and its items.
type Set struct {
	Label  string
	Code   string // may be empty
	NameEn string
	NameVi string
	Items  []Item
}

// Item is one product line of a set. A code appears at most once per set.
type Item struct {
	Code     string
	NameEn   string
	NameVi   string
	Quantity int
}

// Result is the parsed workbook plus non-fatal observations worth reporting.
type Result struct {
	Categories        []Category
	SkippedContainers int
	MergedDuplicates  int
	Warnings          []string
}

var (
	letterLabel = regexp.MustCompile(`^[A-Za-z]+$`)
	numberLabel = regexp.MustCompile(`^[0-9]+$`)
)

// Parse reads the first sheet of the workbook.
func Parse(r io.Reader) (*Result, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("workbook has no sheets")
	}
	sheet := sheets[0]
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", err)
	}

	header := -1
	for i, row := range rows {
		if len(row) > 0 && strings.EqualFold(strings.TrimSpace(row[0]), "NO") {
			header = i
			break
		}
	}
	if header < 0 {
		return nil, errors.New(`header row (first column "NO") not found`)
	}

	res := &Result{}
	var category *Category
	var set *Set
	for i := header + 1; i < len(rows); i++ {
		rowNum := i + 1
		cells := make([]string, 4)
		for c := range cells {
			if c < len(rows[i]) {
				cells[c] = strings.TrimSpace(rows[i][c])
			}
		}
		label, nameEn, nameVi, code := cells[0], cells[1], cells[2], strings.ToUpper(cells[3])
		if label == "" && nameEn == "" && nameVi == "" && code == "" {
			continue
		}

		fill, err := rowFill(f, sheet, rowNum)
		if err != nil {
			return nil, err
		}

		switch fill {
		case fillCategory:
			if !letterLabel.MatchString(label) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("row %d: category %q has NO %q, expected a letter", rowNum, nameEn, label))
			}
			res.Categories = append(res.Categories, Category{Label: label, NameEn: nameEn, NameVi: nameVi})
			category = &res.Categories[len(res.Categories)-1]
			set = nil

		case fillSet:
			if category == nil {
				return nil, fmt.Errorf("row %d: set %q appears before any category", rowNum, nameEn)
			}
			if !numberLabel.MatchString(label) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("row %d: set %q has NO %q, expected a number", rowNum, nameEn, label))
			}
			if nameEn == "" && nameVi == "" {
				return nil, fmt.Errorf("row %d: set has no name", rowNum)
			}
			category.Sets = append(category.Sets, Set{Label: label, Code: code, NameEn: nameEn, NameVi: nameVi})
			set = &category.Sets[len(category.Sets)-1]

		case fillContainer:
			res.SkippedContainers++

		case "":
			if set == nil {
				return nil, fmt.Errorf("row %d: item %q appears outside a set", rowNum, nameEn)
			}
			if code == "" {
				return nil, fmt.Errorf("row %d: item %q has no code", rowNum, nameEn)
			}
			if label != "" {
				res.Warnings = append(res.Warnings, fmt.Sprintf("row %d: item %s has NO %q but no set fill", rowNum, code, label))
			}
			set.Items = append(set.Items, Item{Code: code, NameEn: nameEn, NameVi: nameVi})

		default:
			return nil, fmt.Errorf("row %d: unrecognised fill colour %s", rowNum, fill)
		}
	}

	if len(res.Categories) == 0 {
		return nil, errors.New("no categories found")
	}
	for ci := range res.Categories {
		c := &res.Categories[ci]
		for si := range c.Sets {
			s := &c.Sets[si]
			if len(s.Items) == 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("set %s%s %q has no items", c.Label, s.Label, s.NameEn))
			}
			res.MergedDuplicates += assignQuantities(c.Label+"/"+s.Label+"/"+s.NameEn, s)
		}
	}
	return res, nil
}

// rowFill returns the solid fill colour of a row (from its first four cells)
// as six uppercase hex digits, or "" when the row has no fill.
func rowFill(f *excelize.File, sheet string, row int) (string, error) {
	for _, col := range []string{"A", "B", "C", "D"} {
		cell := fmt.Sprintf("%s%d", col, row)
		styleID, err := f.GetCellStyle(sheet, cell)
		if err != nil {
			return "", fmt.Errorf("style of %s: %w", cell, err)
		}
		if styleID == 0 {
			continue
		}
		style, err := f.GetStyle(styleID)
		if err != nil {
			return "", fmt.Errorf("style of %s: %w", cell, err)
		}
		if style.Fill.Pattern == 0 || len(style.Fill.Color) == 0 {
			continue
		}
		color := strings.ToUpper(strings.TrimPrefix(style.Fill.Color[0], "#"))
		if len(color) > 6 {
			color = color[len(color)-6:] // drop the ARGB alpha byte
		}
		if color != "" {
			return color, nil
		}
	}
	return "", nil
}

// assignQuantities gives every item a quantity and merges repeated codes into
// their first row, capping the total at MaxQuantity. Quantities come from a
// hash of the set and code, so re-importing the same file gives the same
// numbers: about three items in four get 1, the rest 2 to 8. It returns how
// many duplicate rows were merged.
func assignQuantities(setKey string, s *Set) int {
	merged := 0
	index := make(map[string]int, len(s.Items))
	items := s.Items[:0]
	for _, item := range s.Items {
		qty := quantityFor(setKey, item.Code)
		if i, ok := index[item.Code]; ok {
			items[i].Quantity = min(items[i].Quantity+qty, MaxQuantity)
			merged++
			continue
		}
		item.Quantity = qty
		index[item.Code] = len(items)
		items = append(items, item)
	}
	s.Items = items
	return merged
}

func quantityFor(setKey, code string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(setKey + "|" + code))
	v := h.Sum32()
	if v%100 < 75 {
		return 1
	}
	return 2 + int(v/100%7) // 2..8
}
