import {
  BadRequestException,
  Inject,
  Injectable,
  NotFoundException,
  PayloadTooLargeException,
} from "@nestjs/common";
import { Prisma } from "@prisma/client";
import { randomUUID } from "node:crypto";
import { lstat, mkdir, rm, writeFile } from "node:fs/promises";
import { basename, extname, isAbsolute, relative, resolve, sep } from "node:path";
import { PrismaService } from "../prisma.service";
import { assertDocumentsAvailable } from "./documents-availability";
import { CreateDocumentDto, UpdateDocumentDto } from "./dto/document.dto";

@Injectable()
export class DocumentsService {
  constructor(@Inject(PrismaService) private readonly prisma: PrismaService) {}

  async findForProperty(propertyId: string) {
    assertDocumentsAvailable();
    await this.ensurePropertyExists(propertyId);
    return this.prisma.propertyDocument.findMany({
      where: { propertyId },
      orderBy: { uploadedAt: "desc" },
    });
  }

  async create(
    propertyId: string,
    dto: CreateDocumentDto,
    file?: Express.Multer.File,
  ) {
    assertDocumentsAvailable();
    if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(propertyId)) {
      throw new BadRequestException("Identificador de imóvel inválido");
    }
    await this.ensurePropertyExists(propertyId);
    if (!file) throw new BadRequestException("Selecione um arquivo");

    const fileName = this.safeOriginalName(file.originalname);
    const extension = extname(fileName).toLowerCase();
    if (file.buffer.length >= 25 * 1024 * 1024) throw new PayloadTooLargeException("File too large");
    const expected = new Map([
      [".pdf", "application/pdf"], [".jpg", "image/jpeg"],
      [".jpeg", "image/jpeg"], [".png", "image/png"],
    ]).get(extension);
    const head = file.buffer;
    const detected = head.subarray(0, 5).equals(Buffer.from("%PDF-")) ? "application/pdf"
      : head.subarray(0, 8).equals(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])) ? "image/png"
      : head.length >= 3 && head[0] === 0xff && head[1] === 0xd8 && head[2] === 0xff ? "image/jpeg"
      : undefined;
    if (!expected || detected !== expected || file.mimetype !== expected) {
      throw new BadRequestException("Tipo de arquivo inválido");
    }
    const diskName = `${randomUUID()}${/^\.[a-z0-9]{1,10}$/.test(extension) ? extension : ""}`;
    const uploadDirectory = this.uploadDirectory();
    const propertyDirectory = this.safeResolve(
      uploadDirectory,
      "properties",
      propertyId,
      "documents",
    );
    const absolutePath = this.safeResolve(propertyDirectory, diskName);

    await this.ensureSafeDirectories(uploadDirectory, ["properties", propertyId, "documents"]);
    await writeFile(absolutePath, file.buffer, { flag: "wx" });
    try {
      return await this.prisma.propertyDocument.create({
        data: {
          propertyId,
          type: dto.type,
          title: dto.title,
          status: dto.status,
          documentDate: dto.documentDate,
          notes: dto.description,
          fileName,
          filePath: relative(uploadDirectory, absolutePath).split(sep).join("/"),
          mimeType: expected,
          fileSize: file.buffer.length,
        },
      });
    } catch (error) {
      await rm(absolutePath, { force: true });
      throw error;
    }
  }

  async update(id: string, dto: UpdateDocumentDto) {
    assertDocumentsAvailable();
    try {
      return await this.prisma.propertyDocument.update({
        where: { id },
        data: {
          type: dto.type,
          title: dto.title,
          status: dto.status,
          documentDate: dto.documentDate,
          notes: dto.description,
        },
      });
    } catch (error) {
      if (this.isPrismaError(error, "P2025")) {
        throw new NotFoundException("Documento não encontrado");
      }
      throw error;
    }
  }

  async getDownload(id: string) {
    assertDocumentsAvailable();
    const document = await this.prisma.propertyDocument.findUnique({
      where: { id },
    });
    if (!document?.filePath) throw new NotFoundException("Arquivo não encontrado");
    const absolutePath = this.documentPath(document.propertyId, document.filePath);
    try {
      await this.assertNoSymlinks(this.uploadDirectory(), absolutePath);
    } catch (error) {
      if (this.isMissingFile(error)) throw new NotFoundException("Arquivo não encontrado no armazenamento");
      throw error;
    }
    return {
      path: absolutePath,
      fileName: document.fileName ?? document.title,
      mimeType: this.safeDownloadMIME(document.fileName ?? document.title, document.mimeType),
    };
  }

  async delete(id: string) {
    assertDocumentsAvailable();
    const document = await this.prisma.propertyDocument.findUnique({ where: { id } });
    if (!document) throw new NotFoundException("Documento não encontrado");
    if (document.filePath) {
      const absolutePath = this.documentPath(document.propertyId, document.filePath);
      try {
        await this.assertNoSymlinks(this.uploadDirectory(), absolutePath);
      } catch (error) {
        if (!this.isMissingFile(error)) throw error;
      }
      await rm(absolutePath, { force: true });
    }
    await this.prisma.propertyDocument.delete({ where: { id } });
    return { deleted: true };
  }

  private uploadDirectory() {
    const root = resolve(process.env.UPLOAD_DIR ?? "./uploads");
    const publicRoot = resolve(__dirname, "..", "..", "public");
    const fromPublic = relative(publicRoot, root);
    if (!fromPublic || (!fromPublic.startsWith(`..${sep}`) && fromPublic !== ".." && !isAbsolute(fromPublic))) {
      throw new Error("UPLOAD_DIR must not be within the public static directory");
    }
    return root;
  }

  private safeResolve(root: string, ...segments: string[]) {
    const target = resolve(root, ...segments);
    const rel = relative(root, target);
    if (!rel || rel.startsWith(`..${sep}`) || rel === ".." || isAbsolute(rel)) {
      throw new BadRequestException("Caminho de arquivo inválido");
    }
    return target;
  }

  private documentPath(propertyId: string, filePath: string) {
    const parts = filePath.replace(/\\/g, "/").split("/");
    if (parts.length !== 4 || parts[0] !== "properties" || parts[1] !== propertyId ||
        parts[2] !== "documents" || !parts[3] || parts[3] === "." || parts[3] === "..") {
      throw new BadRequestException("Caminho de arquivo inválido");
    }
    return this.safeResolve(this.uploadDirectory(), ...parts);
  }

  private async ensureSafeDirectories(root: string, segments: string[]) {
    assertDocumentsAvailable();
    await mkdir(root, { recursive: true });
    let current = root;
    for (const segment of segments) {
      current = this.safeResolve(current, segment);
      try {
        await mkdir(current);
      } catch (error) {
        if (!this.isFileError(error, "EEXIST")) throw error;
      }
      const info = await lstat(current);
      if (info.isSymbolicLink() || !info.isDirectory()) {
        throw new BadRequestException("Caminho de arquivo inválido");
      }
    }
  }

  private async assertNoSymlinks(root: string, target: string) {
    assertDocumentsAvailable();
    const parts = relative(root, target).split(sep);
    let current = root;
    for (const [index, part] of parts.entries()) {
      current = this.safeResolve(current, part);
      const info = await lstat(current);
      if (info.isSymbolicLink() || (index < parts.length - 1 ? !info.isDirectory() : !info.isFile())) {
        throw new BadRequestException("Caminho de arquivo inválido");
      }
    }
  }

  private isFileError(error: unknown, code: string): boolean {
    return typeof error === "object" && error !== null && "code" in error && error.code === code;
  }

  private isMissingFile(error: unknown): boolean {
    return this.isFileError(error, "ENOENT");
  }

  private safeOriginalName(name: string) {
    const leaf = basename(name.replace(/\\/g, "/"));
    const safe = leaf.replace(/[<>:"|?*\u0000-\u001f]/g, "_").trim();
    return safe.slice(0, 255) || "documento";
  }

  private safeDownloadMIME(name: string, mimeType: string | null) {
    const expected = new Map([
      [".pdf", "application/pdf"], [".jpg", "image/jpeg"],
      [".jpeg", "image/jpeg"], [".png", "image/png"],
    ]).get(extname(this.safeOriginalName(name)).toLowerCase());
    return expected && expected === mimeType ? expected : "application/octet-stream";
  }

  private async ensurePropertyExists(propertyId: string) {
    const property = await this.prisma.property.findUnique({
      where: { id: propertyId },
      select: { id: true },
    });
    if (!property) throw new NotFoundException("Imóvel não encontrado");
  }

  private isPrismaError(
    error: unknown,
    code: string,
  ): error is Prisma.PrismaClientKnownRequestError {
    return (
      (error instanceof Prisma.PrismaClientKnownRequestError ||
        (typeof error === "object" && error !== null && "code" in error)) &&
      (error as { code?: string }).code === code
    );
  }
}