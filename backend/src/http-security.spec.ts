import { Controller, Get, INestApplication } from "@nestjs/common";
import { Test } from "@nestjs/testing";
import { AddressInfo } from "node:net";
import { corsOptions, securityHeaders, trustedProxies } from "./http-security";

@Controller("test")
class TestController {
  @Get() read() { return { ok: true }; }
}

describe("HTTP security", () => {
  let app: INestApplication;
  let base: string;

  beforeAll(async () => {
    const module = await Test.createTestingModule({ controllers: [TestController] }).compile();
    app = module.createNestApplication();
    app.use(securityHeaders(true));
    app.enableCors(corsOptions("local", "http://localhost:5173"));
    await app.listen(0, "127.0.0.1");
    const address = app.getHttpServer().address() as AddressInfo;
    base = `http://127.0.0.1:${address.port}`;
  });
  afterAll(async () => { await app.close(); });

  it.each([
    ["https://controlefacil.bragancasystems.com.br", true],
    ["http://localhost:5173", true],
    ["https://attacker.example", false],
  ])("restricts preflight for %s", async (origin, allowed) => {
    const response = await fetch(`${base}/test`, {
      method: "OPTIONS",
      headers: {
        Origin: origin,
        "Access-Control-Request-Method": "POST",
        "Access-Control-Request-Headers": "authorization,content-type",
      },
    });
    expect(response.headers.get("access-control-allow-origin")).toBe(allowed ? origin : null);
    expect(response.headers.get("access-control-allow-credentials")).toBeNull();
    if (allowed) {
      expect(response.status).toBe(204);
      expect(response.headers.get("access-control-allow-methods")).toBe("GET,POST,PATCH,DELETE,OPTIONS");
      expect(response.headers.get("access-control-allow-headers")).toBe("Authorization,Content-Type");
    }
    expect(response.headers.get("x-content-type-options")).toBe("nosniff");
    expect(response.headers.get("x-frame-options")).toBe("DENY");
    expect(response.headers.get("content-security-policy")).toBe("frame-ancestors 'none'");
    expect(response.headers.get("referrer-policy")).toBe("strict-origin-when-cross-origin");
    expect(response.headers.get("strict-transport-security")).toBe("max-age=31536000");
  });

  it("rejects wildcard and non-local extra origin configuration", () => {
    expect(() => corsOptions("local", "*")).toThrow();
    expect(() => corsOptions("prd", "https://another.example")).toThrow();
  });

  it("accepts only explicitly specified proxy addresses", () => {
    expect(trustedProxies(undefined)).toEqual([]);
    expect(trustedProxies("127.0.0.1,192.0.2.0/24")).toEqual(["127.0.0.1", "192.0.2.0/24"]);
    for (const invalid of ["*", "0.0.0.0/0", "::/0", "not-an-address"]) {
      expect(() => trustedProxies(invalid)).toThrow();
    }
  });
});
