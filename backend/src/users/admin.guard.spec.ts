import { ExecutionContext, ForbiddenException, UnauthorizedException } from "@nestjs/common";
import { Test } from "@nestjs/testing";
import { UsersService } from "./users.service";
import { AdminGuard } from "./admin.guard";

describe("AdminGuard", () => {
  let guard: AdminGuard;
  const users = {
    authorizationUser: jest.fn(),
  };

  beforeEach(async () => {
    users.authorizationUser.mockReset();
    const module = await Test.createTestingModule({
      providers: [
        AdminGuard,
        { provide: UsersService, useValue: users },
      ],
    }).compile();
    guard = module.get(AdminGuard);
  });

  function context(user: unknown): ExecutionContext {
    return {
      switchToHttp: () => ({ getRequest: () => ({ user }) }),
    } as ExecutionContext;
  }

  it("allows an active administrator based on the current database role", async () => {
    users.authorizationUser.mockResolvedValue({ active: true, role: "ADMIN" });

    await expect(guard.canActivate(context({ sub: "admin-1" }))).resolves.toBe(true);
    expect(users.authorizationUser).toHaveBeenCalledWith("admin-1");
  });

  it("rejects an investor even when authenticated", async () => {
    users.authorizationUser.mockResolvedValue({ active: true, role: "INVESTIDOR" });

    await expect(guard.canActivate(context({ sub: "investor-1" }))).rejects.toBeInstanceOf(
      ForbiddenException,
    );
  });

  it("rejects a deactivated account", async () => {
    users.authorizationUser.mockResolvedValue({ active: false, role: "ADMIN" });

    await expect(guard.canActivate(context({ sub: "admin-1" }))).rejects.toBeInstanceOf(
      UnauthorizedException,
    );
  });

  it("rejects a token without a user subject", async () => {
    await expect(guard.canActivate(context({}))).rejects.toBeInstanceOf(
      UnauthorizedException,
    );
    expect(users.authorizationUser).not.toHaveBeenCalled();
  });
});
