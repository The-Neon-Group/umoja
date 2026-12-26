import type { Account, AuthTokens, Resident, TokenStore } from "./types";
export declare class UmojaApi {
    private readonly baseUrl;
    private readonly tokens;
    constructor(baseUrl: string, tokens: TokenStore);
    private url;
    private json;
    hasSession(): Promise<boolean>;
    login(email: string, password: string): Promise<AuthTokens>;
    register(email: string, password: string, residentId: string): Promise<AuthTokens>;
    refresh(): Promise<AuthTokens>;
    logout(): Promise<void>;
    private authed;
    getMe(): Promise<Account>;
    listResidents(): Promise<Resident[]>;
    getResident(id: string): Promise<Resident>;
    listAccounts(): Promise<Account[]>;
    pushResident(id: string, payload: Uint8Array): Promise<Uint8Array>;
    pullResident(id: string): Promise<Uint8Array>;
}
