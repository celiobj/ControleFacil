import axios from "axios";
import { roleFromToken } from "./auth-role.js";
import { resolveApiBaseUrl } from "./api-base-url.js";
import { clearDemoData, demoAdapter } from "./demo-api";

export type AppEnvironment = "hml" | "prd";
export const environmentConfig: Record<
  AppEnvironment,
  { label: string; apiUrl: string }
> = {
  hml: { label: "Homologação", apiUrl: "http://localhost:3001" },
  prd: { label: "Produção", apiUrl: "http://localhost:3000" },
};

export const getEnvironment = (): AppEnvironment =>
  (localStorage.getItem("environment") as AppEnvironment) || "prd";
export const setEnvironment = (environment: AppEnvironment) =>
  localStorage.setItem("environment", environment);
export const getTokenKey = (environment = getEnvironment()) =>
  `token_${environment}`;
const demoSessionKey = "controle_facil_demo_session";
export const isDemoSession = () => sessionStorage.getItem(demoSessionKey) === "active";
export const startDemoSession = () => {
  clearDemoData();
  localStorage.removeItem(getTokenKey());
  sessionStorage.setItem(demoSessionKey, "active");
};
export const endDemoSession = () => {
  clearDemoData();
  sessionStorage.removeItem(demoSessionKey);
};
export const getUserRole = () =>
  isDemoSession() ? "ADMIN" : roleFromToken(localStorage.getItem(getTokenKey()));
export const canWrite = () => {
  const role = getUserRole();
  return role === "ADMIN" || role === "INVESTIDOR";
};
const apiUrl = (environment: AppEnvironment) =>
  resolveApiBaseUrl(import.meta.env.MODE, undefined, window.location.hostname, environment);

export const api = axios.create({
  baseURL: apiUrl(getEnvironment()),
});
api.interceptors.request.use((config) => {
  if (isDemoSession()) {
    config.adapter = demoAdapter;
    delete config.headers.Authorization;
    return config;
  }
  const environment = getEnvironment();
  config.baseURL = apiUrl(environment);
  const token = localStorage.getItem(getTokenKey(environment));
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});
api.interceptors.response.use(undefined, (error) => {
  if (!isDemoSession() && error.response?.status === 401) {
    localStorage.removeItem(getTokenKey());
    if (window.location.pathname !== "/login") window.location.assign("/login");
  }
  return Promise.reject(error);
});
export type Property = {
  id: string;
  code: string;
  title: string;
  city: string;
  neighborhood: string;
  status: string;
  type: string;
  createdAt: string;
};
