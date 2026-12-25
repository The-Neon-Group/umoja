import { BrowserTokenStore, UmojaApi } from "@umoja/shared";

const API_URL = import.meta.env.VITE_UMOJA_API ?? "http://localhost:8080";

export const tokenStore = new BrowserTokenStore();
export const api = new UmojaApi(API_URL, tokenStore);