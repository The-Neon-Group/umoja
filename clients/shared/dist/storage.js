const STORAGE_KEY = "umoja.auth.tokens";
export class BrowserTokenStore {
    read() {
        try {
            const raw = localStorage.getItem(STORAGE_KEY);
            return raw ? JSON.parse(raw) : null;
        }
        catch {
            return null;
        }
    }
    async getAccess() {
        return this.read()?.access_token ?? null;
    }
    async getRefresh() {
        return this.read()?.refresh_token ?? null;
    }
    async set(tokens) {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(tokens));
    }
    async clear() {
        localStorage.removeItem(STORAGE_KEY);
    }
}
