import * as XLSX from "xlsx";
import type { ReportProductResponse } from "@/types";

// Same columns as the import template (server/data/sheet/template.xlsx), so an
// exported report can be imported again as-is.
const HEADER = ["stt", "code", "description", "qty"];

/** Builds a one-sheet workbook with a report's instrument rows. */
export function buildReportWorkbook(reportName: string, products: ReportProductResponse[]): XLSX.WorkBook {
  const rows = products.map((product, index) => [
    product.row_no || index + 1,
    product.code,
    product.description,
    product.quantity,
  ]);

  const sheet = XLSX.utils.aoa_to_sheet([HEADER, ...rows]);
  sheet["!cols"] = [{ wch: 6 }, { wch: 16 }, { wch: 70 }, { wch: 8 }];

  const workbook = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(workbook, sheet, toSheetName(reportName));
  return workbook;
}

// Excel sheet names are at most 31 characters, cannot contain : \ / ? * [ ]
// and cannot start or end with an apostrophe.
export function toSheetName(name: string): string {
  const cleaned = name
    .replace(/[:\\/?*[\]]/g, " ")
    .trim()
    .slice(0, 31)
    .replace(/^'+|'+$/g, "")
    .trim();
  return cleaned || "Report";
}
