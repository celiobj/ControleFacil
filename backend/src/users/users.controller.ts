import {
  Body,
  Controller,
  Delete,
  Get,
  Param,
  Patch,
  UseGuards,
} from "@nestjs/common";
import { ApiBearerAuth, ApiTags } from "@nestjs/swagger";
import { IsBoolean, IsEnum, IsOptional, IsString, MaxLength, MinLength } from "class-validator";
import { Role } from "@prisma/client";
import { JwtGuard } from "../auth/jwt.guard";
import { AdminGuard } from "./admin.guard";
import { UsersService } from "./users.service";

class UserUpdateDto {
  @IsOptional() @IsString() name?: string;
  @IsOptional() @IsEnum(Role) role?: Role;
  @IsOptional() @IsBoolean() active?: boolean;
  @IsOptional() @IsString() @MinLength(8) @MaxLength(72) password?: string;
}
class PasswordUpdateDto {
  @IsString() @MinLength(8) @MaxLength(72) password!: string;
}
@ApiTags("users")
@ApiBearerAuth()
@UseGuards(JwtGuard, AdminGuard)
@Controller("users")
export class UsersController {
  constructor(private readonly service: UsersService) {}
  @Get() list() {
    return this.service.list();
  }
  @Patch(":id") update(@Param("id") id: string, @Body() dto: UserUpdateDto) {
    return this.service.update(id, dto);
  }
  @Patch(":id/password") password(
    @Param("id") id: string,
    @Body() dto: PasswordUpdateDto,
  ) {
    return this.service.updatePassword(id, dto.password);
  }
  @Delete(":id") remove(@Param("id") id: string) {
    return this.service.remove(id);
  }
}
