import { INestApplication, ValidationPipe } from "@nestjs/common";
import { Test } from "@nestjs/testing";
import { AddressInfo } from "node:net";
import { JwtGuard } from "../auth/jwt.guard";
import { OperationsController } from "./operations.controller";
import { OperationsService } from "./operations.service";

describe("operation input validation", () => {
  let app: INestApplication;
  let base: string;
  const service = { createExpense: jest.fn().mockResolvedValue({ ok: true }) };
  const valid = {
    propertyId: "613d9d8b-4009-42e5-9d8c-d7846dbd51aa",
    category: "OUTROS", description: "Test", amount: 25.5, date: "2026-01-01",
  };
  beforeAll(async () => {
    const module = await Test.createTestingModule({
      controllers: [OperationsController],
      providers: [{ provide: OperationsService, useValue: service }],
    }).overrideGuard(JwtGuard).useValue({ canActivate: () => true }).compile();
    app = module.createNestApplication();
    app.useGlobalPipes(new ValidationPipe({ whitelist: true, transform: true }));
    await app.listen(0, "127.0.0.1");
    const address = app.getHttpServer().address() as AddressInfo;
    base = `http://127.0.0.1:${address.port}`;
  });
  afterAll(async () => { await app.close(); });
  beforeEach(() => service.createExpense.mockClear());

  async function post(data: unknown) {
    return fetch(`${base}/expenses`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
    });
  }

  it("strips fields that could manipulate other records", async () => {
    const response = await post({ ...valid, id: "injected", property: { delete: true }, createdAt: "2000-01-01" });
    expect(response.status).toBe(201);
    expect(service.createExpense).toHaveBeenCalledWith(expect.objectContaining(valid));
    const argument = service.createExpense.mock.calls[0][0];
    expect(argument).not.toHaveProperty("id");
    expect(argument).not.toHaveProperty("property");
    expect(argument).not.toHaveProperty("createdAt");
  });

  it.each([
    ["SQL-like identifier", { propertyId: "' OR 1=1 --" }],
    ["negative value", { amount: -1 }],
    ["invalid value type", { amount: true }],
    ["invalid date", { date: "2026-02-31" }],
    ["missing required field", { description: undefined }],
  ])("rejects %s", async (_label, invalid) => {
    const response = await post({ ...valid, ...invalid });
    expect(response.status).toBe(400);
    expect(service.createExpense).not.toHaveBeenCalled();
  });

  it("rejects malformed JSON", async () => {
    const response = await fetch(`${base}/expenses`, {
      method: "POST", headers: { "Content-Type": "application/json" }, body: "{invalid",
    });
    expect(response.status).toBe(400);
    expect(service.createExpense).not.toHaveBeenCalled();
  });
});
