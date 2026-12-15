import type { ProductResponse } from "./product";

/** Matches server/internal/dto.BrandResponse. */
export interface BrandResponse {
    code: string;
    name: string;
}

/** Matches server/internal/dto.ConvertRequest. */
export interface ConvertRequest {
    codes: string[];
    to:    string;
}

/** Matches the dto.Conversion* status constants. */
export type ConversionStatus = "converted" | "no_match" | "same_brand" | "not_found";

/** Matches server/internal/dto.ConversionResult. */
export interface ConversionResult {
    input:   string;
    status:  ConversionStatus;
    source:  ProductResponse | null;
    matches: ProductResponse[];
}

/** Matches server/internal/dto.ConvertResponse. */
export interface ConvertResponse {
    to:      BrandResponse;
    results: ConversionResult[];
}
