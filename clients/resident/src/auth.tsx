import React, {
    createContext,
    useContext,
    useEffect,
    useState,
} from "react";
import type { AuthTokens } from "@umoja/shared";
import { api } from "./api";
import { residentTokenStore } from "./tokenStore";

type AuthContextValue = {
    tokens: AuthTokens | null;
    ready: boolean;
    login(email: string, password: string): Promise<void>;
    register(
        email: string,
        password: string,
        residentId: string,
    ): Promise<void>;
    logout(): Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
    const [tokens, setTokens] = useState<AuthTokens | null>(null);
    const [ready, setReady] = useState(false);

    useEffect(() => {
        residentTokenStore
            .getAccess()
            .then(async (access) => {
                if (access) {
                    const refresh = await residentTokenStore.getRefresh();
                    if (refresh) {
                        // Tokens exist. The API client can refresh on first 401
                        setTokens({
                            access_token: access,
                            refresh_token: refresh,
                            token_type: "Bearer",
                            expires_in: 0,
                            role: "resident",
                            account_id: "",
                            email: "",
                        });
                    }
                }
            })
            .finally(() => setReady(true));
    }, []);

    async function login(email: string, password: string) {
        const next = await api.login(email, password);
        setTokens(next);
    }

    async function register(
        email: string,
        password: string,
        residentId: string,
    ) {
        const next = await api.register(email, password, residentId);
        setTokens(next);
    }

    async function logout() {
        await api.logout();
        setTokens(null);
    }

    return(
        <AuthContext.Provider
        value={{ tokens, ready, login, register, logout }}
        >
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth(): AuthContextValue {
    const value = useContext(AuthContext);
    if (!value) {
        throw new Error("useAuth must be used inside AuthProvider");
    }
    return value;
}