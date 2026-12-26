import type { AuthTokens, TokenStore } from "./types";
export declare class BrowserTokenStore implements TokenStore {
    private read;
    getAccess(): Promise<string | null>;
    getRefresh(): Promise<string | null>;
    set(tokens: AuthTokens): Promise<void>;
    clear(): Promise<void>;
}
