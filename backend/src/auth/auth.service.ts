import {
  ConflictException,
  BadRequestException,
  Inject,
  Injectable,
  UnauthorizedException,
} from "@nestjs/common";
import { Prisma } from "@prisma/client";
import { JwtService } from "@nestjs/jwt";
import { PrismaService } from "../prisma.service";
import * as bcrypt from "bcryptjs";

const dummyPasswordHash = bcrypt.hashSync("dummy-login-password", 10);

@Injectable()
export class AuthService {
  constructor(
    @Inject(PrismaService) private readonly prisma: PrismaService,
    @Inject(JwtService) private readonly jwt: JwtService,
  ) {}
  async login(email: string, password: string) {
    const normalizedEmail = email.trim().toLowerCase();
    const user = await this.prisma.user.findUnique({
      where: { email: normalizedEmail },
    });
    const passwordMatches = await bcrypt.compare(password, user?.passwordHash ?? dummyPasswordHash);
    if (!user || !user.active || !passwordMatches)
      throw new UnauthorizedException("Credenciais inválidas");
    const accessToken = await this.jwt.signAsync({
      sub: user.id,
      email: user.email,
      role: user.role,
      session_version: user.sessionVersion,
    });
    return {
      accessToken,
      user: {
        id: user.id,
        name: user.name,
        email: user.email,
        role: user.role,
      },
    };
  }
  async register(data: {
    name: string;
    email: string;
    password: string;
  }) {
    if (Array.from(data.password).length < 8 || Buffer.byteLength(data.password, "utf8") > 72) {
      throw new BadRequestException("Senha inválida");
    }
    const passwordHash = await bcrypt.hash(data.password, 10);
    try {
      return await this.prisma.user.create({
        data: {
          name: data.name.trim(),
          email: data.email.trim().toLowerCase(),
          passwordHash,
        },
        select: { id: true, name: true, email: true, role: true, active: true },
      });
    } catch (error) {
      if (
        error instanceof Prisma.PrismaClientKnownRequestError &&
        error.code === "P2002"
      ) {
        throw new ConflictException("E-mail já cadastrado");
      }
      throw error;
    }
  }
}
