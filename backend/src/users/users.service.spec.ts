import { BadRequestException } from "@nestjs/common";
import { PrismaService } from "../prisma.service";
import { UsersService } from "./users.service";

describe("password validation", () => {
  it("rejects absent, short and bcrypt-truncated passwords before any database access", async () => {
    const findUnique = jest.fn();
    const prisma = { user: { findUnique } } as unknown as PrismaService;
    const service = new UsersService(prisma);
    for (const password of ["", "short", "x".repeat(73), "á".repeat(37)]) {
      expect(() => service.updatePassword("test-user", password)).toThrow(BadRequestException);
    }
    expect(findUnique).not.toHaveBeenCalled();
  });
});
