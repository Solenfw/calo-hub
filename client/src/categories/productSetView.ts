import * as XLSX from "xlsx";
import { toSheetName } from "@/report/reportWorkbook";
import type { DescriptionLanguage, ProductCategoryResponse, ProductSetResponse } from "@/types";

/** Name in the chosen language, falling back to the other one when empty. */
export function localized(item: { name_en: string; name_vi: string }, lang: DescriptionLanguage): string {
  const preferred = lang === "vi" ? item.name_vi : item.name_en;
  return preferred.trim() || (lang === "vi" ? item.name_en : item.name_vi);
}

// Lowercase without Vietnamese diacritics, so "khung" matches "Khung" and
// "banh" matches "bánh".
function normalize(text: string): string {
  return text
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .replace(/đ/gi, "d")
    .toLowerCase();
}

/**
 * Categories narrowed to the sets matching query (set names in both languages
 * or set code). A category whose own name matches keeps all of its sets.
 * Categories with nothing left are dropped.
 */
export function filterCategories(categories: ProductCategoryResponse[], query: string): ProductCategoryResponse[] {
  const q = normalize(query.trim());
  if (!q) {
    return categories;
  }
  const matches = (...texts: string[]) => texts.some((text) => normalize(text).includes(q));
  return categories
    .map((category) =>
      matches(category.name_en, category.name_vi)
        ? category
        : { ...category, sets: category.sets.filter((set) => matches(set.name_en, set.name_vi, set.code)) },
    )
    .filter((category) => category.sets.length > 0);
}

/** File name stem for a set download, e.g. "A1_marTract_frame_standard". */
export function setFileStem(set: ProductSetResponse): string {
  const name = set.name_en.replace(/[\\/:*?"<>|]+/g, " ").trim().replace(/\s+/g, "_");
  return `${set.category.label}${set.label}_${name}`.slice(0, 80) || "set";
}

// Same columns as the Reports import template plus Vietnamese descriptions,
// so a set can be imported into a report.
const HEADER = ["stt", "code", "description", "description_vi", "qty"];

/** One-sheet workbook with a set's items. */
export function buildSetWorkbook(set: ProductSetResponse): XLSX.WorkBook {
  const rows = set.items.map((item, index) => [index + 1, item.code, item.name_en, item.name_vi, item.quantity]);
  const sheet = XLSX.utils.aoa_to_sheet([HEADER, ...rows]);
  sheet["!cols"] = [{ wch: 6 }, { wch: 16 }, { wch: 60 }, { wch: 60 }, { wch: 6 }];
  const workbook = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(workbook, sheet, toSheetName(set.name_en));
  return workbook;
}
