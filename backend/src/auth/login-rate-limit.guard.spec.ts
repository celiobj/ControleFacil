import { INestApplication, UnauthorizedException } from "@nestjs/common";
import { Test } from "@nestjs/testing";
import { AddressInfo } from "node:net";
import { AuthController } from "./auth.controller";
import { AuthService } from "./auth.service";
import { LoginRateLimitGuard } from "./login-rate-limit.guard";

describe("login rate limiting", () => {
  let app: INestApplication;
  let base: string;

  beforeEach(async () => {
    const module = await Test.createTestingModule({
      controllers: [AuthController],
      providers: [
        LoginRateLimitGuard,
        { provide: AuthService, useValue: { login: jest.fn().mockRejectedValue(new UnauthorizedException("Credenciais inválidas")) } },
      ],
    }).compile();
    app = module.createNestApplication();
    await app.listen(0, "127.0.0.1");
    const address = app.getHttpServer().address() as AddressInfo;
    base = `http://127.0.0.1:${address.port}`;
  });
  afterEach(async () => { jest.restoreAllMocks(); await app.close(); });

  it("limits both existing and unknown accounts equally and temporarily", async () => {
    const now = jest.spyOn(Date, "now").mockReturnValue(1_000_000);
    for (const email of ["known@example.test", "unknown@example.test"]) {
      for (let i = 0; i <= 10; i++) {
        const response = await fetch(`${base}/auth/login`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, password: "wrong" }),
        });
        expect(response.status).toBe(i === 10 ? 429 : 401);
        if (i === 10) expect(Number(response.headers.get("retry-after"))).toBeGreaterThan(0);
      }
    }
    now.mockReturnValue(1_600_001);
    const response = await fetch(`${base}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: "known@example.test", password: "wrong" }),
    });
    expect(response.status).toBe(401);
  });

  it("does not trust arbitrary forwarded IPs by default", async () => {
    for (let i = 0; i <= 50; i++) {
      const response = await fetch(`${base}/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Forwarded-For": `192.0.2.${i + 1}` },
        body: JSON.stringify({ email: `user${i}@example.test`, password: "wrong" }),
      });
      expect(response.status).toBe(i === 50 ? 429 : 401);
    }
  });

  it("uses forwarded addresses only when the direct proxy is explicitly trusted", async () => {
    app.getHttpAdapter().getInstance().set("trust proxy", ["127.0.0.1"]);
    for (let i = 0; i <= 50; i++) {
      const response = await fetch(`${base}/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Forwarded-For": "192.0.2.15" },
        body: JSON.stringify({ email: `user${i}@example.test`, password: "wrong" }),
      });
      expect(response.status).toBe(i === 50 ? 429 : 401);
    }
    const anotherIP = await fetch(`${base}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Forwarded-For": "192.0.2.16" },
      body: JSON.stringify({ email: "another@example.test", password: "wrong" }),
    });
    expect(anotherIP.status).toBe(401);
  });
});
