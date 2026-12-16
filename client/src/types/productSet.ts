
/** Matches server/internal/dto.ProductSetSummaryResponse. */
export interface ProductSetSummaryResponse {
    id:         number;
    label:      string;
    code:       string;
    name_en:    string;
    name_vi:    string;
    item_count: number;
}

/** Matches server/internal/dto.ProductCategoryResponse. */
export interface ProductCategoryResponse {
    id:      number;
    label:   string;
    name_en: string;
    name_vi: string;
    sets:    ProductSetSummaryResponse[];
}

/** Matches server/internal/dto.ProductSetItemResponse. */
export interface ProductSetItemResponse {
    position:   number;
    code:       string;
    name_en:    string;
    name_vi:    string;
    quantity:   number;
    in_catalog: boolean;
}

/** Matches server/internal/dto.ProductSetResponse. */
export interface ProductSetResponse extends ProductSetSummaryResponse {
    category: { label: string; name_en: string; name_vi: string };
    items:    ProductSetItemResponse[];
}

export type DescriptionLanguage = "en" | "vi";
