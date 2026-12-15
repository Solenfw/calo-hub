import {
   CreateMartinReportRequest,
   MartinReportListResponse,
   ReportProductResponse,
   UpdateMartinReportRequest,
} from '@/types';
import { apiBlob, apiRequest as request } from '@/lib/api';

/** GET /report */
export const listMartinReports = async (): Promise<MartinReportListResponse[]> => {
    try {
        return await request<MartinReportListResponse[]>('/report');
    } catch (error) {
        console.error('Error fetching Martin reports:', error);
        return [];
    }
};

/** POST /report */
export const createMartinReport = async (name: string): Promise<MartinReportListResponse | null> => {
    try {
        const payload: CreateMartinReportRequest = { name };
        return await request<MartinReportListResponse>('/report', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
        });
    } catch (error) {
        console.error('Error creating Martin report:', error);
        return null;
    }
};

/** DELETE /report/{id} */
export const deleteMartinReport = async (reportId: number): Promise<boolean> => {
    try {
        await request<{ status: string }>(`/report/${reportId}`, {
            method: 'DELETE',
        });
        return true;
    } catch (error) {
        console.error('Error deleting Martin report:', error);
        return false;
    }
};

/** PUT /report/{id}/products */
export const updateReportProducts = async (reportId: number, products: ReportProductResponse[]): Promise<boolean> => {
    try {
        const payload: UpdateMartinReportRequest = { products };
        await request<{ status: string }>(`/report/${reportId}/products`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
        });
        return true;
    } catch (error) {
        console.error('Error updating Martin report products:', error);
        return false;
    }
};

/** GET /report/{name} */
export const getMartinReportByName = async (name: string): Promise<MartinReportListResponse | null> => {
    try {
        return await request<MartinReportListResponse>(`/report/${encodeURIComponent(name)}`);
    } catch (error) {
        console.error('Error fetching Martin report:', error);
        return null;
    }
};

/** GET /report/all/{report_id}; throws on failure. */
export const fetchReportProducts = async (reportId: number): Promise<ReportProductResponse[]> => {
    return await request<ReportProductResponse[]>(`/report/all/${reportId}`);
};

/** GET /report/all/{report_id}; returns [] on failure. */
export const getReportProducts = async (reportId: number): Promise<ReportProductResponse[]> => {
    try {
        return await fetchReportProducts(reportId);
    } catch (error) {
        console.error('Error fetching Martin report products:', error);
        return [];
    }
};

/** GET /report/template */
export const downloadImportTemplate = async (): Promise<Blob> => {
    return await apiBlob('/report/template');
};

/** GET /report/{name}/pdf */
export const exportMartinReportPdf = async (reportName: string): Promise<Blob> => {
    return await apiBlob(`/report/${encodeURIComponent(reportName)}/pdf`);
};
