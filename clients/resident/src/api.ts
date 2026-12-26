import { UmojaApi } from "@umoja/shared";
import { residentTokenStore } from "./tokenStore";

const API_URL = process.env.EXPO_PUBLIC_UMOJA_API ?? "http://localhost:8080";

export const api = new UmojaApi(API_URL, residentTokenStore);