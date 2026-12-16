import { INestApplication, Module } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { ServeStaticModule } from "@nestjs/serve-static";
import { mkdir, mkdtemp, rm, symlink, writeFile } from "node:fs/promises";
import { AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";

describe("static publication isolation", () => {
  let directory: string;
  let app: INestApplication;
  let base: string;

  beforeAll(async () => {
    directory = await mkdtemp(join(tmpdir(), "controle-facil-static-test-"));
    const publicRoot = join(directory, "public");
    const uploads = join(directory, "uploads");
    await mkdir(publicRoot);
    await mkdir(uploads);
    await writeFile(join(publicRoot, "index.html"), "synthetic frontend");
    await writeFile(join(publicRoot, "public-document.pdf"), "synthetic public document");
    await writeFile(join(uploads, "linked-document.pdf"), "synthetic linked document");
    await symlink(uploads, join(publicRoot, "alias"), "junction");

    @Module({
      imports: [ServeStaticModule.forRoot({ rootPath: publicRoot })],
    })
    class StaticTestModule {}
    app = await NestFactory.create(StaticTestModule, { logger: false });
    await app.listen(0, "127.0.0.1");
    base = `http://127.0.0.1:${(app.getHttpServer().address() as AddressInfo).port}`;
  });

  afterAll(async () => {
    if (app) await app.close();
    if (directory) await rm(directory, { recursive: true, force: true });
  });

  it.each([
    ["/public-document.pdf", "synthetic public document"],
    ["/alias/linked-document.pdf", "synthetic linked document"],
  ])("exposes a synthetic file at %s without authentication", async (path, expected) => {
    const response = await fetch(base + path);
    const body = await response.text();
    expect({ status: response.status, body }).toEqual({ status: 200, body: expected });
  });
});
