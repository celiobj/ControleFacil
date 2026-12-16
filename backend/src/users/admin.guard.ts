import {
  CanActivate,
  ExecutionContext,
  ForbiddenException,
  Injectable,
  UnauthorizedException,
} from "@nestjs/common";
import { UsersService } from "./users.service";

@Injectable()
export class AdminGuard implements CanActivate {
  constructor(private readonly users: UsersService) {}

  async canActivate(context: ExecutionContext) {
    const request = context.switchToHttp().getRequest();
    const userId = request.user?.sub;
    if (typeof userId !== "string" || userId.length === 0) {
      throw new UnauthorizedException("Token inválido");
    }

    const user = await this.users.authorizationUser(userId);
    if (!user || !user.active) {
      throw new UnauthorizedException("Token inválido");
    }
    if (user.role !== "ADMIN") {
      throw new ForbiddenException("Acesso negado");
    }
    return true;
  }
}
