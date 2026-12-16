import { INestApplication } from "@nestjs/common";
import { JwtModule, JwtService } from "@nestjs/jwt";
import { Test } from "@nestjs/testing";
import { AddressInfo } from "node:net";
import * as fs from "node:fs/promises";
import { PrismaService } from "../prisma.service";
import { PropertiesController } from "../properties/properties.controller";
import { PropertiesService } from "../properties/properties.service";
import { DocumentsModule } from "./documents.module";
import { DocumentsService } from "./documents.service";
import { CreateDocumentDto, UpdateDocumentDto } from "./dto/document.dto";

jest.mock("node:fs/promises", () => ({
  ...jest.requireActual("node:fs/promises"),
  lstat: jest.fn(),
  mkdir: jest.fn(),
  rm: jest.fn(),
  writeFile: jest.fn(),
}));

describe("document containment", () => {
  const routes = [
    ["GET", "/properties/613d9d8b-4009-42e5-9d8c-d7846dbd51aa/documents"],
    ["POST", "/properties/613d9d8b-4009-42e5-9d8c-d7846dbd51aa/documents"],
    ["GET", "/documents/example/download"],
    ["PATCH", "/documents/example"],
    ["DELETE", "/documents/example"],
  ] as const;
  const prisma = {
    user: { findUnique: jest.fn() },
    property: { findUnique: jest.fn() },
    propertyDocument: {
      findMany: jest.fn(),
      findUnique: jest.fn(),
      create: jest.fn(),
      update: jest.fn(),
      delete: jest.fn(),
    },
  };
  const properties = { findAll: jest.fn().mockResolvedValue({ data: [] }) };
  const jwt = new JwtService({ secret: "isolated-test-key" });
  let app: INestApplication;
  let service: DocumentsService;
  let base: string;
  let token: string;

  beforeAll(async () => {
    const module = await Test.createTestingModule({
      imports: [DocumentsModule, JwtModule.register({})],
      controllers: [PropertiesController],
      providers: [
        { provide: PrismaService, useValue: prisma },
        { provide: PropertiesService, useValue: properties },
      ],
    })
      .overrideProvider(PrismaService).useValue(prisma)
      .overrideProvider(JwtService).useValue(jwt)
      .compile();
    service = module.get(DocumentsService);
    app = module.createNestApplication();
    await app.listen(0, "127.0.0.1");
    base = `http://127.0.0.1:${(app.getHttpServer().address() as AddressInfo).port}`;
    token = await jwt.signAsync({ sub: "test-user", session_version: 1 }, { expiresIn: "5m" });
  });

  beforeEach(() => {
    jest.clearAllMocks();
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "INVESTIDOR", sessionVersion: 1 });
  });

  afterAll(async () => {
    await app.close();
  });

  it.each(routes)("returns 503 before handling authenticated %s %s", async (method, path) => {
    const response = await fetch(base + path, {
      method,
      headers: {
        Authorization: `Bearer ${token}`,
        ...(method === "POST" ? { "Content-Type": "multipart/form-data; boundary=broken" } : {}),
      },
      ...(method === "POST" ? { body: "invalid multipart" } : {}),
    });
    expect(response.status).toBe(503);
    expect(await response.json()).toMatchObject({
      message: "Documentos temporariamente indisponíveis neste backend",
    });
    expect(fs.lstat).not.toHaveBeenCalled();
    expect(fs.mkdir).not.toHaveBeenCalled();
    expect(fs.rm).not.toHaveBeenCalled();
    expect(fs.writeFile).not.toHaveBeenCalled();
    expect(prisma.property.findUnique).not.toHaveBeenCalled();
    for (const operation of Object.values(prisma.propertyDocument)) {
      expect(operation).not.toHaveBeenCalled();
    }
  });

  it.each(routes)("requires authentication for %s %s", async (method, path) => {
    const response = await fetch(base + path, { method });
    expect(response.status).toBe(401);
    expect(prisma.user.findUnique).not.toHaveBeenCalled();
  });

  it.each(routes)("also blocks ADMIN for %s %s", async (method, path) => {
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "ADMIN", sessionVersion: 1 });
    const response = await fetch(base + path, {
      method,
      headers: { Authorization: `Bearer ${token}` },
    });
    expect(response.status).toBe(503);
  });

  it("preserves CONSULTA restrictions before the availability guard", async () => {
    prisma.user.findUnique.mockResolvedValue({ active: true, role: "CONSULTA", sessionVersion: 1 });
    const read = await fetch(base + routes[0][1], {
      headers: { Authorization: `Bearer ${token}` },
    });
    expect(read.status).toBe(503);
    const write = await fetch(base + routes[1][1], {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    });
    expect(write.status).toBe(403);
  });

  it("blocks every service entry before filesystem or document database access", async () => {
    const operations = [
      () => service.findForProperty("example"),
      () => service.create("example", new CreateDocumentDto()),
      () => service.getDownload("example"),
      () => service.update("example", new UpdateDocumentDto()),
      () => service.delete("example"),
    ];
    for (const operation of operations) {
      await expect(operation()).rejects.toMatchObject({ status: 503 });
    }
    for (const [method, args] of [
      ["ensureSafeDirectories", ["example", ["properties"]]],
      ["assertNoSymlinks", ["example", "example/file"]],
    ] as const) {
      await expect(Reflect.apply(Reflect.get(service, method), service, args))
        .rejects.toMatchObject({ status: 503 });
    }
    expect(fs.lstat).not.toHaveBeenCalled();
    expect(fs.mkdir).not.toHaveBeenCalled();
    expect(fs.rm).not.toHaveBeenCalled();
    expect(fs.writeFile).not.toHaveBeenCalled();
    expect(prisma.property.findUnique).not.toHaveBeenCalled();
    for (const operation of Object.values(prisma.propertyDocument)) {
      expect(operation).not.toHaveBeenCalled();
    }
  });

  it.each([undefined, "true"])("does not enable documents with DOCUMENTS_ENABLED=%s in production", async (value) => {
    const previousEnvironment = process.env.APP_ENV;
    const previousFlag = process.env.DOCUMENTS_ENABLED;
    try {
      process.env.APP_ENV = "prd";
      if (value === undefined) delete process.env.DOCUMENTS_ENABLED;
      else process.env.DOCUMENTS_ENABLED = value;
      await expect(service.findForProperty("example")).rejects.toMatchObject({ status: 503 });
    } finally {
      if (previousEnvironment === undefined) delete process.env.APP_ENV;
      else process.env.APP_ENV = previousEnvironment;
      if (previousFlag === undefined) delete process.env.DOCUMENTS_ENABLED;
      else process.env.DOCUMENTS_ENABLED = previousFlag;
    }
  });

  it("keeps an unrelated authenticated property route available", async () => {
    const response = await fetch(base + "/properties", {
      headers: { Authorization: `Bearer ${token}` },
    });
    expect(response.status).toBe(200);
    expect(await response.json()).toEqual({ data: [] });
    expect(properties.findAll).toHaveBeenCalledTimes(1);
  });
});
