import {
    ImageResponse,
    ProductResponse,
} from '@/types';
import { apiRequest as request } from '@/lib/api';

/** GET /catalog/products?q=... */
export const searchProducts = async (searchTerm: string): Promise<ProductResponse[]> => {
    try {
        return await request<ProductResponse[]>(`/catalog/products?q=${encodeURIComponent(searchTerm)}`);
    } catch (error) {
        console.error('Error searching products:', error);
        return [];
    }
};

/** GET /catalog/products/{code} */
export const getProductByCode = async (code: string): Promise<ProductResponse | null> => {
    try {
        return await request<ProductResponse>(`/catalog/products/${encodeURIComponent(code)}`);
    } catch (error) {
        console.error('Error fetching product:', error);
        return null;
    }
};

/** GET /catalog/images/{code} */
export const getImages = async (code: string): Promise<ImageResponse | null> => {
    try {
        return await request<ImageResponse>(`/catalog/images/${encodeURIComponent(code)}`);
    } catch (error) {
        console.error('Error fetching product images:', error);
        return null;
    }
};
