import { ExecutionContext, ForbiddenException, UnauthorizedException } from "@nestjs/common";
import { JwtService } from "@nestjs/jwt";
import { PrismaService } from "../prisma.service";
import { JwtGuard } from "./jwt.guard";

describe("JwtGuard", () => {
  const jwt = { verifyAsync: jest.fn() };
  const prisma = { user: { findUnique: jest.fn() } };
  const guard = new JwtGuard(jwt as unknown as JwtService, prisma as unknown as PrismaService);

  function context(method: string) {
    const request = { method, headers: { authorization: "Bearer test" }, user: undefined };
    const execution = { switchToHttp: () => ({ getRequest: () => request }) } as ExecutionContext;
    return { execution, request };
  }

  beforeEach(() => {
    jest.resetAllMocks();
    jwt.verifyAsync.mockResolvedValue({ sub: "user-1", exp: 9999999999, role: "ADMIN", session_version: 1 });
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "CONSULTA", sessionVersion: 1 });
  });

  it.each(["POST", "PATCH", "DELETE", "PUT"])("denies CONSULTA %s", async (method) => {
    await expect(guard.canActivate(context(method).execution)).rejects.toBeInstanceOf(ForbiddenException);
  });

  it("allows reads and uses the current database role instead of the token role", async () => {
    const { execution, request } = context("GET");
    await expect(guard.canActivate(execution)).resolves.toBe(true);
    expect(request.user).toMatchObject({ sub: "user-1", role: "CONSULTA" });
    expect(jwt.verifyAsync).toHaveBeenCalledWith("test", { algorithms: ["HS256"] });
  });

  it("rejects inactive users", async () => {
    prisma.user.findUnique.mockResolvedValue({ active: false, role: "ADMIN", sessionVersion: 1 });
    await expect(guard.canActivate(context("GET").execution)).rejects.toBeInstanceOf(UnauthorizedException);
  });

  it("rejects invalid JWTs and missing expiration", async () => {
    jwt.verifyAsync.mockRejectedValueOnce(new Error("invalid"));
    await expect(guard.canActivate(context("GET").execution)).rejects.toBeInstanceOf(UnauthorizedException);
    jwt.verifyAsync.mockResolvedValueOnce({ sub: "user-1" });
    await expect(guard.canActivate(context("GET").execution)).rejects.toBeInstanceOf(UnauthorizedException);
    expect(prisma.user.findUnique).not.toHaveBeenCalled();
  });

  it("allows an active investor to write", async () => {
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "INVESTIDOR", sessionVersion: 1 });
    await expect(guard.canActivate(context("POST").execution)).resolves.toBe(true);
  });

  it("rejects older sessions after a security update", async () => {
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "INVESTIDOR", sessionVersion: 2 });
    await expect(guard.canActivate(context("GET").execution)).rejects.toBeInstanceOf(UnauthorizedException);
  });

  it("rejects legacy tokens without a session version", async () => {
    jwt.verifyAsync.mockResolvedValue({ sub: "user-1", exp: 9999999999 });
    await expect(guard.canActivate(context("GET").execution)).rejects.toBeInstanceOf(UnauthorizedException);
  });
});
