import { DescriptionLanguage, ProductCategoryResponse, ProductSetResponse } from '@/types';
import { apiBlob, apiRequest } from '@/lib/api';

/** GET /sets/categories — every category with its sets (no items). */
export const listCategories = async (): Promise<ProductCategoryResponse[]> => {
    return await apiRequest<ProductCategoryResponse[]>('/sets/categories');
};

/** GET /sets/{id} — one set with its items. */
export const getProductSet = async (setId: number): Promise<ProductSetResponse> => {
    return await apiRequest<ProductSetResponse>(`/sets/${setId}`);
};

/** GET /sets/{id}/pdf?lang= */
export const downloadProductSetPdf = async (setId: number, lang: DescriptionLanguage): Promise<Blob> => {
    return await apiBlob(`/sets/${setId}/pdf?lang=${lang}`);
};
