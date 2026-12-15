import { LoginRequest, UserResponse } from '@/types';
import { apiRequest } from '@/lib/api';

/** POST /auth/login — sets the session cookie on success. */
export const login = async (username: string, password: string): Promise<UserResponse> => {
    const payload: LoginRequest = { username, password };
    return await apiRequest<UserResponse>('/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
    });
};

/** POST /auth/logout — ends the session and clears the cookie. */
export const logout = async (): Promise<void> => {
    await apiRequest<{ status: string }>('/auth/logout', { method: 'POST' });
};

/** GET /auth/me */
export const getCurrentUser = async (): Promise<UserResponse> => {
    return await apiRequest<UserResponse>('/auth/me');
};

/** Name to show for an account: its display name, else its username. */
export const displayNameOf = (user: UserResponse): string => user.display_name.trim() || user.username;
