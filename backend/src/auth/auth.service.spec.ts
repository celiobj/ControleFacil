import { JwtService } from "@nestjs/jwt";
import * as bcrypt from "bcryptjs";
import { PrismaService } from "../prisma.service";
import { AuthService } from "./auth.service";
import { JwtGuard } from "./jwt.guard";
import { ExecutionContext, UnauthorizedException } from "@nestjs/common";

describe("session version", () => {
  it("issues and checks a versioned token using the current account state", async () => {
    const user = {
      id: "user-1",
      email: "user@example.test",
      name: "Test",
      role: "INVESTIDOR",
      active: true,
      sessionVersion: 1,
      passwordHash: await bcrypt.hash("test-password", 4),
    };
    const prisma = { user: { findUnique: jest.fn().mockImplementation(() => Promise.resolve(user)) } };
    const jwt = new JwtService({ secret: "test-secret", signOptions: { expiresIn: "8h" } });
    const service = new AuthService(prisma as unknown as PrismaService, jwt);
    const guard = new JwtGuard(jwt, prisma as unknown as PrismaService);
    const response = await service.login(user.email, "test-password");
    const request = { method: "GET", headers: { authorization: `Bearer ${response.accessToken}` } };
    const context = { switchToHttp: () => ({ getRequest: () => request }) } as ExecutionContext;

    await expect(guard.canActivate(context)).resolves.toBe(true);
    user.name = "Renamed";
    await expect(guard.canActivate(context)).resolves.toBe(true);
    user.sessionVersion++;
    await expect(guard.canActivate(context)).rejects.toBeInstanceOf(UnauthorizedException);
  });
});
