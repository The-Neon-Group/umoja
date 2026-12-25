export type Role = "resident" | "admin";

export interface AuthTokens {
    access_token: string;
    refresh_token: string;
    token_type: string;
    expires_in: number;
    role: Role;
    resident_id?: string;
    account_id: string;
    email: string;
}

export interface Account {
    id: string;
    email: string;
    role: Role;
    resident_id?: string;
}

export interface Resident {
    id: string;
    name: string;
    address: string;
    registeredVoter: boolean;
}

export interface TokenStore {
    getAccess(): Promise<string | null>;
    getRefresh(): Promise<string | null>;
    set(tokens: AuthTokens): Promise<void>;
    clear(): Promise<void>;
}