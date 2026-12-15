import { BrandResponse, ConvertRequest, ConvertResponse } from '@/types';
import { apiRequest } from '@/lib/api';

/** GET /convert/brands */
export const listBrands = async (): Promise<BrandResponse[]> => {
    return await apiRequest<BrandResponse[]>('/convert/brands');
};

/** POST /convert — one or many codes; the source brand is detected per code. */
export const convertCodes = async (codes: string[], to: string): Promise<ConvertResponse> => {
    const payload: ConvertRequest = { codes, to };
    return await apiRequest<ConvertResponse>('/convert', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
};
