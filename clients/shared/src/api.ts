import type { Account, AuthTokens, Resident, TokenStore } from "./types";

async function errorMessage(response: Response): Promise<string> {
    const text = await response.text();
    try {
        const body = JSON.parse(text) as { error?: string };
        return body.error ?? text;
    } catch {
        return text || response.statusText;
    }
}

export class UmojaApi {
    constructor(
        private readonly baseUrl: string,
        private readonly tokens: TokenStore,
    ) {}

    private url(path: string): string {
        return `${this.baseUrl.replace(/\/$/, "")}`;
    }

    private async json<T>(path: string, init?: RequestInit): Promise<T> {
        const response = await fetch(this.url(path), {
            ...init,
            headers: {
                "Content-Type": "application/json",
                ...(init?.headers ?? {}),
            },
        });
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json()) as T;
    }

    async hasSession(): Promise<boolean> {
        return Boolean(await this.tokens.getAccess());
    }

    async login(email: string, password: string): Promise<AuthTokens> {
        const tokens = await this.json<AuthTokens>("/auth/login", {
            method: "POST",
            body: JSON.stringify({ email, password }),
        });
        await this.tokens.set(tokens);
        return tokens;
    }

    async register(
        email: string,
        password: string,
        residentId: string,
    ): Promise<AuthTokens> {
        const tokens = await this.json<AuthTokens>("/auth/register", {
            method: "POST",
            body: JSON.stringify({
                email,
                password,
                resident_id: residentId,
            }),
        });
        await this.tokens.set(tokens);
        return tokens;
    }

    async refresh(): Promise<AuthTokens> {
        const refreshToken = await this.tokens.getRefresh();
        if (!refreshToken) {
            throw new Error("No refresh token availables");
        }
        const tokens = await this.json<AuthTokens>("/auth/refresh", {
            method: "POST",
            body: JSON.stringify({ refresh_token: refreshToken }),
        });
        await this.tokens.set(tokens);
        return tokens;
    }

    async logout(): Promise<void> {
        await this.tokens.clear();
    }

    private async authed(
        path: string,
        init: RequestInit = {},
        retry = true,
    ): Promise<Response> {
        const accessToken = await this.tokens.getAccess();
        const headers = new Headers(init.headers);
        if (accessToken) {
            headers.set("Authorization", `Bearer ${accessToken}`);
        }

        const response = await fetch(this.url(path), {
            ...init,
            headers,
        });

        if (
            response.status === 401 &&
            retry &&
            (await this.tokens.getRefresh())
        ) {
            await this.refresh();
            return this.authed(path, init, false);
        }

        return response;
    }

    async getMe(): Promise<Account> {
        const response = await this.authed("/resident/me");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json()) as Account;
    }

    async listResidents(): Promise<Resident[]> {
        const response = await this.authed("/admin/residents");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json()) as Resident[];
    }

    async getResident(id: string): Promise<Resident> {
        const response = await this.authed(
            `/admin/residents/${encodeURIComponent(id)}`,
        );
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json()) as Resident;
    }

    async listAccounts(): Promise<Account[]> {
        const response = await this.authed("/admin/accounts");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json()) as Account[];
    }

    async pushResident(id: string, payload: Uint8Array): Promise<Uint8Array> {
        const response = await this.authed(
            `/resident/sync/${encodeURIComponent(id)}`,
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/octet-stream",
                },
                body: payload as unknown as BodyInit,
            },
        );
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return new Uint8Array(await response.arrayBuffer());
    }

    async pullResident(id: string): Promise<Uint8Array> {
        const response = await this.authed(
            `/resident/sync/${encodeURIComponent(id)}`,
        );
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return new Uint8Array(await response.arrayBuffer());
    }
}