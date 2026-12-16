import { ForbiddenException } from "@nestjs/common";
import { AuthController } from "./auth.controller";
import { AuthService } from "./auth.service";

describe("public registration", () => {
  const original = process.env.AUTH_REGISTRATION_ENABLED;
  const auth = { register: jest.fn() };
  const controller = new AuthController(auth as unknown as AuthService);
  const input = { name: "Test", email: "test@example.test", password: "example-password" };

  afterEach(() => {
    if (original === undefined) delete process.env.AUTH_REGISTRATION_ENABLED;
    else process.env.AUTH_REGISTRATION_ENABLED = original;
    jest.clearAllMocks();
  });

  it("is disabled by default", () => {
    delete process.env.AUTH_REGISTRATION_ENABLED;
    expect(() => controller.register(input)).toThrow(ForbiddenException);
    expect(auth.register).not.toHaveBeenCalled();
  });

  it("is enabled only explicitly", () => {
    process.env.AUTH_REGISTRATION_ENABLED = "true";
    controller.register(input);
    expect(auth.register).toHaveBeenCalledWith(input);
  });
});
