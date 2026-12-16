import axios from "axios";
import { resolveApiBaseUrl } from "./api-base-url.js";
import { roleFromToken } from "./auth-role.js";

export type AppEnvironment = "hml" | "prd";
export const environmentConfig: Record<
  AppEnvironment,
  { label: string; apiUrl: string }
> = {
  hml: { label: "Homologação", apiUrl: "http://localhost:3001" },
  prd: { label: "Produção", apiUrl: "http://localhost:3000" },
};

export const isPhase10Test = import.meta.env.MODE === "phase10";
export const isVps = import.meta.env.MODE === "vps";
export const isFixedEnvironment = isPhase10Test || isVps;
const phase10ApiTarget = import.meta.env.VITE_PHASE10_API_TARGET;
const phase10ApiLabel =
  phase10ApiTarget === "nestjs" ? "NestJS" : phase10ApiTarget === "go" ? "Go" : "";

export const getEnvironment = (): AppEnvironment =>
  isFixedEnvironment
    ? "prd"
    : (localStorage.getItem("environment") as AppEnvironment) || "prd";
export const setEnvironment = (environment: AppEnvironment) => {
  if (!isFixedEnvironment) localStorage.setItem("environment", environment);
};
export const getTokenKey = (environment = getEnvironment()) =>
  isPhase10Test
    ? `token_phase10_${phase10ApiTarget}`
    : isVps
      ? "token_vps"
      : `token_${environment}`;
export const getUserRole = () => roleFromToken(localStorage.getItem(getTokenKey()));
export const canWrite = () => {
  const role = getUserRole();
  return role === "ADMIN" || role === "INVESTIDOR";
};
export const getEnvironmentLabel = (environment = getEnvironment()) =>
  isPhase10Test
    ? `Teste local — API ${phase10ApiLabel}`
    : isVps
      ? "Produção"
      : environmentConfig[environment].label;

const apiHost = window.location.hostname;
export const api = axios.create({
  baseURL: resolveApiBaseUrl(
    import.meta.env.MODE,
    phase10ApiTarget,
    apiHost,
    getEnvironment(),
  ),
});
api.interceptors.request.use((config) => {
  const environment = getEnvironment();
  config.baseURL = resolveApiBaseUrl(
    import.meta.env.MODE,
    phase10ApiTarget,
    apiHost,
    environment,
  );
  const token = localStorage.getItem(getTokenKey(environment));
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});
api.interceptors.response.use(undefined, (error) => {
  if (error.response?.status === 401) {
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
  negotiationDeadline?: string | null;
};

export type CaixaPropertyImport = {
  title: string;
  type: string;
  negotiationType: string;
  negotiationDeadline: string;
  address: string;
  number: string;
  complement: string;
  neighborhood: string;
  city: string;
  state: string;
  zipCode: string;
  totalArea: string;
  builtArea: string;
  registryNumber: string;
  description: string;
  status: string;
  notes: string;
};
