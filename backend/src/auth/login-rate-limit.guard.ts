import { CanActivate, ExecutionContext, HttpException, Injectable } from "@nestjs/common";
import { createHash } from "node:crypto";
import { Request, Response } from "express";

type Window = { count: number; until: number };

@Injectable()
export class LoginRateLimitGuard implements CanActivate {
  private readonly windows = new Map<string, Window>();
  private nextCleanup = 0;

  canActivate(context: ExecutionContext) {
    const request = context.switchToHttp().getRequest<Request>();
    const response = context.switchToHttp().getResponse<Response>();
    const now = Date.now();
    if (now >= this.nextCleanup) {
      for (const [key, window] of this.windows) {
        if (window.until <= now) this.windows.delete(key);
      }
      this.nextCleanup = now + 60_000;
    }
    const email = typeof request.body?.email === "string" && request.body.email.length <= 254
      ? request.body.email.trim().toLowerCase() : "";
    const hash = (value: string) => createHash("sha256").update(value).digest("hex");
    const keys = [hash(`ip:${request.ip ?? request.socket.remoteAddress ?? ""}`), hash(`account:${email}`)];
    const limits = [50, 10];
    let retry = 0;
    keys.forEach((key, index) => {
      const window = this.windows.get(key);
      if (window && window.until > now && window.count >= limits[index]) {
        retry = Math.max(retry, window.until - now);
      }
    });
    if (!retry && this.windows.size >= 20_000) retry = 60_000;
    if (retry) {
      response.setHeader("Retry-After", String(Math.ceil(retry / 1000)));
      throw new HttpException("Muitas tentativas. Tente novamente mais tarde.", 429);
    }
    for (const key of keys) {
      const current = this.windows.get(key);
      const window = current && current.until > now ? current : { count: 0, until: now + 600_000 };
      window.count++;
      this.windows.set(key, window);
    }
    return true;
  }
}
