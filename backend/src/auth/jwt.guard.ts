import {
  CanActivate,
  ExecutionContext,
  ForbiddenException,
  Inject,
  Injectable,
  UnauthorizedException,
} from "@nestjs/common";
import { JwtService } from "@nestjs/jwt";
import { PrismaService } from "../prisma.service";

@Injectable()
export class JwtGuard implements CanActivate {
  constructor(
    @Inject(JwtService) private readonly jwt: JwtService,
    @Inject(PrismaService) private readonly prisma: PrismaService,
  ) {}
  async canActivate(context: ExecutionContext) {
    const request = context.switchToHttp().getRequest();
    const header = request.headers.authorization;
    if (typeof header !== "string" || !header.startsWith("Bearer ")) {
      throw new UnauthorizedException("Token ausente");
    }
    let claims: { sub?: unknown; exp?: unknown; session_version?: unknown } | null;
    try {
      claims = await this.jwt.verifyAsync(header.slice(7), { algorithms: ["HS256"] });
    } catch {
      throw new UnauthorizedException("Token inválido");
    }
    if (!claims || typeof claims !== "object" || typeof claims.sub !== "string" ||
        !claims.sub || typeof claims.exp !== "number" ||
        typeof claims.session_version !== "number" ||
        !Number.isSafeInteger(claims.session_version) || claims.session_version < 1) {
      throw new UnauthorizedException("Token inválido");
    }
    const user = await this.prisma.user.findUnique({
      where: { id: claims.sub },
      select: { active: true, role: true, sessionVersion: true },
    });
    if (!user || !user.active || user.sessionVersion !== claims.session_version) {
      throw new UnauthorizedException("Token inválido");
    }
    if (user.role === "CONSULTA" && request.method !== "GET") {
      throw new ForbiddenException("Acesso negado");
    }
    request.user = { ...claims, role: user.role };
    return true;
  }
}
