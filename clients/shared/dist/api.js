async function errorMessage(response) {
    const text = await response.text();
    try {
        const body = JSON.parse(text);
        return body.error ?? text;
    }
    catch {
        return text || response.statusText;
    }
}
export class UmojaApi {
    baseUrl;
    tokens;
    constructor(baseUrl, tokens) {
        this.baseUrl = baseUrl;
        this.tokens = tokens;
    }
    url(path) {
        return `${this.baseUrl.replace(/\/$/, "")}`;
    }
    async json(path, init) {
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
        return (await response.json());
    }
    async hasSession() {
        return Boolean(await this.tokens.getAccess());
    }
    async login(email, password) {
        const tokens = await this.json("/auth/login", {
            method: "POST",
            body: JSON.stringify({ email, password }),
        });
        await this.tokens.set(tokens);
        return tokens;
    }
    async register(email, password, residentId) {
        const tokens = await this.json("/auth/register", {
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
    async refresh() {
        const refreshToken = await this.tokens.getRefresh();
        if (!refreshToken) {
            throw new Error("No refresh token availables");
        }
        const tokens = await this.json("/auth/refresh", {
            method: "POST",
            body: JSON.stringify({ refresh_token: refreshToken }),
        });
        await this.tokens.set(tokens);
        return tokens;
    }
    async logout() {
        await this.tokens.clear();
    }
    async authed(path, init = {}, retry = true) {
        const accessToken = await this.tokens.getAccess();
        const headers = new Headers(init.headers);
        if (accessToken) {
            headers.set("Authorization", `Bearer ${accessToken}`);
        }
        const response = await fetch(this.url(path), {
            ...init,
            headers,
        });
        if (response.status === 401 &&
            retry &&
            (await this.tokens.getRefresh())) {
            await this.refresh();
            return this.authed(path, init, false);
        }
        return response;
    }
    async getMe() {
        const response = await this.authed("/resident/me");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json());
    }
    async listResidents() {
        const response = await this.authed("/admin/residents");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json());
    }
    async getResident(id) {
        const response = await this.authed(`/admin/residents/${encodeURIComponent(id)}`);
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json());
    }
    async listAccounts() {
        const response = await this.authed("/admin/accounts");
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return (await response.json());
    }
    async pushResident(id, payload) {
        const response = await this.authed(`/resident/sync/${encodeURIComponent(id)}`, {
            method: "POST",
            headers: {
                "Content-Type": "application/octet-stream",
            },
            body: payload,
        });
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return new Uint8Array(await response.arrayBuffer());
    }
    async pullResident(id) {
        const response = await this.authed(`/resident/sync/${encodeURIComponent(id)}`);
        if (!response.ok) {
            throw new Error(await errorMessage(response));
        }
        return new Uint8Array(await response.arrayBuffer());
    }
}
