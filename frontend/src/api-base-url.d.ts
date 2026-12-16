export type AppEnvironment = "hml" | "prd";
export type Phase10ApiTarget = "nestjs" | "go";

export declare function resolveApiBaseUrl(
  mode: string,
  phase10Target: string | undefined,
  hostname: string,
  environment: AppEnvironment,
): string;
