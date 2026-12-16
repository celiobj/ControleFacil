import { BadRequestException, Injectable, NotFoundException } from "@nestjs/common";
import { PrismaService } from "../prisma.service";
import * as bcrypt from "bcryptjs";

@Injectable()
export class UsersService {
  constructor(private readonly prisma: PrismaService) {}
  list() {
    return this.prisma.user.findMany({
      select: {
        id: true,
        name: true,
        email: true,
        role: true,
        active: true,
        createdAt: true,
        updatedAt: true,
      },
      orderBy: { name: "asc" },
    });
  }
  authorizationUser(id: string) {
    return this.prisma.user.findUnique({
      where: { id },
      select: { active: true, role: true },
    });
  }
  async update(
    id: string,
    data: { name?: string; role?: any; active?: boolean; password?: string },
  ) {
    if (data.password !== undefined &&
        (typeof data.password !== "string" || Array.from(data.password).length < 8 ||
         Buffer.byteLength(data.password, "utf8") > 72)) {
      throw new BadRequestException("Senha inválida");
    }
    if (!(await this.prisma.user.findUnique({ where: { id } })))
      throw new NotFoundException("Usuário não encontrado");
    const { password, ...rest } = data;
    return this.prisma.user.update({
      where: { id },
      data: {
        ...rest,
        ...(password ? { passwordHash: await bcrypt.hash(password, 10) } : {}),
      },
      select: { id: true, name: true, email: true, role: true, active: true },
    });
  }
  updatePassword(id: string, password: string) {
    if (typeof password !== "string" || Array.from(password).length < 8 ||
        Buffer.byteLength(password, "utf8") > 72) {
      throw new BadRequestException("Senha inválida");
    }
    return this.update(id, { password });
  }
  async remove(id: string) {
    return this.update(id, { active: false });
  }
}
