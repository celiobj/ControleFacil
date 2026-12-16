import { CorsOptions } from "@nestjs/common/interfaces/external/cors-options.interface";
import { NextFunction, Request, Response } from "express";
import { isIP } from "node:net";

const productionOrigin = "https://controlefacil.bragancasystems.com.br";

export function trustedProxies(value: string | undefined): string[] {
  if (!value?.trim()) return [];
  return value.split(",").map((entry) => {
    const proxy = entry.trim();
    const parts = proxy.split("/");
    const version = isIP(parts[0]);
    const prefix = parts.length === 2 && /^\d+$/.test(parts[1]) ? Number(parts[1]) : -1;
    if (!version || parts.length > 2 ||
        (parts.length === 2 && (prefix < 1 || prefix > (version === 4 ? 32 : 128)))) {
      throw new Error("Invalid TRUSTED_PROXIES entry");
    }
    return proxy;
  });
}

export function corsOptions(environment: string | undefined, additional: string | undefined): CorsOptions {
  const allowed = new Set([productionOrigin]);
  if (additional?.trim()) {
    if (environment !== "local") {
      throw new Error("CORS_ADDITIONAL_ORIGINS is allowed only in local environment");
    }
    for (const entry of additional.split(",")) {
      const origin = entry.trim();
      let parsed: URL;
      try {
        parsed = new URL(origin);
      } catch {
        throw new Error("Invalid CORS origin");
      }
      if (!["http:", "https:"].includes(parsed.protocol) || parsed.origin !== origin ||
          parsed.username || parsed.password) {
        throw new Error("Invalid CORS origin");
      }
      allowed.add(origin);
    }
  }
  return {
    origin: (origin, callback) => callback(null, !origin || allowed.has(origin)),
    methods: ["GET", "POST", "PATCH", "DELETE", "OPTIONS"],
    allowedHeaders: ["Authorization", "Content-Type"],
    credentials: false,
  };
}

export function securityHeaders(production: boolean) {
  return (_request: Request, response: Response, next: NextFunction) => {
    response.setHeader("X-Content-Type-Options", "nosniff");
    response.setHeader("X-Frame-Options", "DENY");
    response.setHeader("Referrer-Policy", "strict-origin-when-cross-origin");
    response.setHeader("Content-Security-Policy", "frame-ancestors 'none'");
    if (production) response.setHeader("Strict-Transport-Security", "max-age=31536000");
    next();
  };
}
