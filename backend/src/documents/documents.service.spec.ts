import { BadRequestException } from "@nestjs/common";
import { mkdir, mkdtemp, readFile, readdir, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { resolve } from "node:path";
import * as documentsAvailability from "./documents-availability";
import { DocumentsService } from "./documents.service";

describe("DocumentsService", () => {
  const propertyId = "613d9d8b-4009-42e5-9d8c-d7846dbd51aa";
  beforeEach(() => {
    jest.spyOn(documentsAvailability, "assertDocumentsAvailable").mockImplementation(() => {});
  });
  afterEach(() => jest.restoreAllMocks());
  it("stores uploads under UPLOAD_DIR using a generated disk name", async () => {
    const uploadDirectory = await mkdtemp(resolve(tmpdir(), "controle-facil-"));
    const previousUploadDirectory = process.env.UPLOAD_DIR;
    process.env.UPLOAD_DIR = uploadDirectory;
    const create = jest.fn(({ data }) => Promise.resolve(data));
    const prisma = {
      property: { findUnique: jest.fn().mockResolvedValue({ id: propertyId }) },
      propertyDocument: { create },
    } as any;
    const service = new DocumentsService(prisma);

    try {
      const result = await service.create(
        propertyId,
        { type: "OTHER", title: "Matrícula" } as any,
        {
          originalname: "..\\outside.pdf",
          mimetype: "application/pdf",
          size: 14,
          buffer: Buffer.from("%PDF-1.7\n%%EOF"),
        } as Express.Multer.File,
      );

      expect(result.fileName).toBe("outside.pdf");
      expect(result.filePath).toMatch(new RegExp(`^properties/${propertyId}/documents/`));
      expect(result.filePath).not.toContain("outside.pdf");
      if (!result.filePath) throw new Error("Arquivo não foi persistido");
      const savedPath = resolve(uploadDirectory, ...result.filePath.split("/"));
      await expect(readFile(savedPath)).resolves.toEqual(Buffer.from("%PDF-1.7\n%%EOF"));
    } finally {
      if (previousUploadDirectory === undefined) delete process.env.UPLOAD_DIR;
      else process.env.UPLOAD_DIR = previousUploadDirectory;
      await rm(uploadDirectory, { recursive: true, force: true });
    }
  });

  it("rejects a property path traversal before persisting an upload", async () => {
    const create = jest.fn();
    const prisma = {
      property: { findUnique: jest.fn().mockResolvedValue({ id: "../../outside" }) },
      propertyDocument: { create },
    } as any;
    const service = new DocumentsService(prisma);

    await expect(
      service.create(
        "../../outside",
        { type: "OTHER", title: "Documento" } as any,
        {
          originalname: "documento.pdf",
          mimetype: "application/pdf",
          size: 1,
          buffer: Buffer.from("x"),
        } as Express.Multer.File,
      ),
    ).rejects.toBeInstanceOf(BadRequestException);

    expect(create).not.toHaveBeenCalled();
  });

  it.each([
    ["executable extension", "file.exe", "application/pdf", Buffer.from("%PDF-1.7\n%%EOF")],
    ["mismatched content", "file.pdf", "application/pdf", Buffer.from("<script>alert(1)</script>")],
    ["mismatched MIME", "file.pdf", "image/png", Buffer.from("%PDF-1.7\n%%EOF")],
  ])("rejects %s before persisting", async (_label, originalname, mimetype, buffer) => {
    const create = jest.fn();
    const prisma = {
      property: { findUnique: jest.fn().mockResolvedValue({ id: propertyId }) },
      propertyDocument: { create },
    } as any;
    const service = new DocumentsService(prisma);
    await expect(service.create(propertyId, { type: "OTHER", title: "Test" } as any,
      { originalname, mimetype, buffer, size: buffer.length } as Express.Multer.File,
    )).rejects.toBeInstanceOf(BadRequestException);
    expect(create).not.toHaveBeenCalled();
  });

  it("rejects oversized uploads before persisting", async () => {
    const create = jest.fn();
    const prisma = {
      property: { findUnique: jest.fn().mockResolvedValue({ id: propertyId }) },
      propertyDocument: { create },
    } as any;
    const buffer = Buffer.alloc(25 * 1024 * 1024);
    buffer.write("%PDF-1.7");
    const service = new DocumentsService(prisma);
    await expect(service.create(propertyId, { type: "OTHER", title: "Test" } as any,
      { originalname: "file.pdf", mimetype: "application/pdf", buffer, size: buffer.length } as Express.Multer.File,
    )).rejects.toMatchObject({ status: 413 });
    expect(create).not.toHaveBeenCalled();
  });

  it("rejects paths belonging to a different property", async () => {
    const prisma = {
      propertyDocument: { findUnique: jest.fn().mockResolvedValue({
        propertyId, filePath: "properties/another-property/documents/file.pdf",
      }) },
    } as any;
    const service = new DocumentsService(prisma);
    await expect(service.getDownload("doc")).rejects.toBeInstanceOf(BadRequestException);
    await expect(service.delete("doc")).rejects.toBeInstanceOf(BadRequestException);
  });

  it("rejects a symlinked document directory without writing outside storage", async () => {
    const root = await mkdtemp(resolve(tmpdir(), "controle-facil-root-"));
    const outside = await mkdtemp(resolve(tmpdir(), "controle-facil-outside-"));
    const previous = process.env.UPLOAD_DIR;
    process.env.UPLOAD_DIR = root;
    try {
      const propertyDirectory = resolve(root, "properties", propertyId);
      await mkdir(propertyDirectory, { recursive: true });
      await symlink(outside, resolve(propertyDirectory, "documents"), "junction");
      const create = jest.fn();
      const prisma = {
        property: { findUnique: jest.fn().mockResolvedValue({ id: propertyId }) },
        propertyDocument: { create },
      } as any;
      const service = new DocumentsService(prisma);
      const buffer = Buffer.from("%PDF-1.7\n%%EOF");
      await expect(service.create(propertyId, { type: "OTHER", title: "Test" } as any,
        { originalname: "file.pdf", mimetype: "application/pdf", buffer, size: buffer.length } as Express.Multer.File,
      )).rejects.toBeInstanceOf(BadRequestException);
      expect(create).not.toHaveBeenCalled();
      expect(await readdir(outside)).toEqual([]);
    } finally {
      if (previous === undefined) delete process.env.UPLOAD_DIR;
      else process.env.UPLOAD_DIR = previous;
      await rm(root, { recursive: true, force: true });
      await rm(outside, { recursive: true, force: true });
    }
  });

  it("serves legacy active content as a binary download", async () => {
    const root = await mkdtemp(resolve(tmpdir(), "controle-facil-legacy-"));
    const previous = process.env.UPLOAD_DIR;
    process.env.UPLOAD_DIR = root;
    try {
      const directory = resolve(root, "properties", propertyId, "documents");
      await mkdir(directory, { recursive: true });
      await writeFile(resolve(directory, "legacy.html"), "<script>alert(1)</script>");
      const prisma = { propertyDocument: { findUnique: jest.fn().mockResolvedValue({
        propertyId, filePath: `properties/${propertyId}/documents/legacy.html`,
        fileName: "legacy.html", mimeType: "text/html", title: "Test",
      }) } } as any;
      const result = await new DocumentsService(prisma).getDownload("doc");
      expect(result.mimeType).toBe("application/octet-stream");
    } finally {
      if (previous === undefined) delete process.env.UPLOAD_DIR;
      else process.env.UPLOAD_DIR = previous;
      await rm(root, { recursive: true, force: true });
    }
  });
});