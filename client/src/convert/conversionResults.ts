import * as XLSX from "xlsx";
import type { BrandResponse, ConversionResult, ConversionStatus, ConvertResponse, ProductResponse } from "@/types";

/** Server limit for one request (handler.maxConvertCodes). */
export const MAX_CONVERT_CODES = 1000;

/**
 * Splits pasted text into codes. Catalog codes never contain whitespace, commas
 * or semicolons, so any of those separate codes (one per line, a pasted Excel
 * column, or "A, B; C" all work). The server uppercases and de-duplicates.
 */
export function parseCodes(text: string): string[] {
  return text.split(/[\s,;]+/).filter(Boolean);
}

/**
 * English description, falling back to Vietnamese. Some imported rows carry the
 * literal text "None" instead of an English description.
 */
export function productDescription(product: ProductResponse): string {
  const eng = product.eng.trim();
  return eng && eng !== "None" ? eng : product.viet.trim();
}

/** Display name for a brand code, falling back to the code itself. */
export function brandName(brands: BrandResponse[], code: string): string {
  return brands.find((brand) => brand.code === code)?.name ?? code;
}

/** Short human label for a result status. */
export function statusLabel(status: ConversionStatus, targetName: string): string {
  switch (status) {
    case "converted":
      return "Converted";
    case "no_match":
      return `No ${targetName} equivalent`;
    case "same_brand":
      return `Already ${targetName}`;
    case "not_found":
      return "Not in catalog";
  }
}

/** Number of results per status, for the bulk summary. */
export function countByStatus(results: ConversionResult[]): Record<ConversionStatus, number> {
  const counts: Record<ConversionStatus, number> = { converted: 0, no_match: 0, same_brand: 0, not_found: 0 };
  for (const result of results) {
    counts[result.status] += 1;
  }
  return counts;
}

const HEADER = ["input", "source_brand", "source_description", "target_brand", "target_code", "target_description", "status"];

/**
 * Bulk results as a one-sheet workbook: one row per target code (a code with
 * several equivalents gets several rows), and one row for codes without one.
 */
export function buildConversionWorkbook(response: ConvertResponse, brands: BrandResponse[]): XLSX.WorkBook {
  const targetName = response.to.name;
  const rows: (string | number)[][] = [];
  for (const result of response.results) {
    const sourceCells = [
      result.input,
      result.source ? brandName(brands, result.source.brand) : "",
      result.source ? productDescription(result.source) : "",
    ];
    const status = statusLabel(result.status, targetName);
    if (result.matches.length === 0) {
      rows.push([...sourceCells, targetName, "", "", status]);
    }
    for (const match of result.matches) {
      rows.push([...sourceCells, targetName, match.code, productDescription(match), status]);
    }
  }

  const sheet = XLSX.utils.aoa_to_sheet([HEADER, ...rows]);
  sheet["!cols"] = [{ wch: 16 }, { wch: 20 }, { wch: 50 }, { wch: 20 }, { wch: 16 }, { wch: 50 }, { wch: 22 }];
  const workbook = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(workbook, sheet, "Conversions");
  return workbook;
}
