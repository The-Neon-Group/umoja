import type { AuthTokens, TokenStore } from "./types";

const STORAGE_KEY = "umoja.auth.tokens";

export class BrowserTokenStore implements TokenStore {
    private read(): AuthTokens | null {
        try {
            const raw = localStorage.getItem(STORAGE_KEY);
            return raw ? (JSON.parse(raw) as AuthTokens) : null;
        } catch {
            return null;
        }
    }

    async getAccess(): Promise<string | null> {
        return this.read()?.access_token ?? null;
    }

    async getRefresh(): Promise<string | null> {
        return this.read()?.refresh_token ?? null;
    }

    async set(tokens: AuthTokens): Promise<void> {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(tokens));
    }

    async clear(): Promise<void> {
        localStorage.removeItem(STORAGE_KEY);
    }
}