import { Body, Controller, ForbiddenException, Inject, Post, UseGuards } from "@nestjs/common";
import { ApiTags } from "@nestjs/swagger";
import { IsEmail, IsNotEmpty, IsString, MaxLength, MinLength } from "class-validator";
import { AuthService } from "./auth.service";
import { LoginRateLimitGuard } from "./login-rate-limit.guard";

class LoginDto {
  @IsEmail() email!: string;
  @IsString() password!: string;
}
class RegisterDto {
  @IsString() @IsNotEmpty() name!: string;
  @IsEmail() email!: string;
  @IsString() @MinLength(8) @MaxLength(72) password!: string;
}
@ApiTags("auth")
@Controller("auth")
export class AuthController {
  constructor(@Inject(AuthService) private readonly service: AuthService) {}
  @Post("login") @UseGuards(LoginRateLimitGuard) login(@Body() dto: LoginDto) {
    return this.service.login(dto.email, dto.password);
  }
  @Post("register") register(@Body() dto: RegisterDto) {
    if (process.env.AUTH_REGISTRATION_ENABLED !== "true") {
      throw new ForbiddenException("Cadastro público desabilitado");
    }
    return this.service.register(dto);
  }
}
