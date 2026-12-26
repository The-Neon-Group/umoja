import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";
import type { AuthTokens, TokenStore } from "@umoja/shared";

const KEY = "umoja.auth.tokens";

async function readTokens(): Promise<AuthTokens | null> {
    const raw =
    Platform.OS === "web"
        ? localStorage.getItem(KEY)
        : await SecureStore.getItemAsync(KEY);
    return raw ? (JSON.parse(raw) as AuthTokens) : null;
}

async function writeTokens(tokens: AuthTokens | null): Promise<void> {
    if (Platform.OS === "web") {
        if (tokens) {
            localStorage.setItem(KEY, JSON.stringify(tokens));
        } else {
            localStorage.removeItem(KEY);
        }
        return;
    }

    if (tokens) {
        await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
    } else {
        await SecureStore.deleteItemAsync(KEY);
    }
}

export const residentTokenStore: TokenStore = {
    async getAccess() {
        return (await readTokens())?.access_token ?? null;
    },
    async getRefresh() {
        return (await readTokens())?.refresh_token ?? null;
    },
    async set(tokens: any) {
        await writeTokens(tokens);
    },
    async clear() {
        await writeTokens(null);
    },
};