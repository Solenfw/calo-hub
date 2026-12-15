
/** Matches server/internal/dto.UserResponse. */
export interface UserResponse {
    id:           number;
    username:     string;
    display_name: string;
}

/** Matches server/internal/dto.LoginRequest. */
export interface LoginRequest {
    username: string;
    password: string;
}
