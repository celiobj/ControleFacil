import { describe, expect, it, jest } from "@jest/globals";
import { ConflictException, NotFoundException } from "@nestjs/common";
import { AcquisitionsService } from "./acquisitions.service";

describe("AcquisitionsService", () => {
  it("translates duplicate properties to ConflictException", async () => {
    const prisma = {
      acquisition: {
        create: jest.fn<() => Promise<unknown>>().mockRejectedValue({ code: "P2002" }),
      },
    } as any;
    const service = new AcquisitionsService(prisma);

    await expect(
      service.create({ propertyId: "property-1" }),
    ).rejects.toBeInstanceOf(ConflictException);
  });

  it("returns 404 semantics when an acquisition does not exist", async () => {
    const prisma = {
      acquisition: {
        findUnique: jest.fn<() => Promise<unknown>>().mockResolvedValue(null),
      },
    } as any;
    const service = new AcquisitionsService(prisma);

    await expect(service.findOne("missing")).rejects.toBeInstanceOf(
      NotFoundException,
    );
  });

  it("preserves omitted fields during updates", async () => {
    const update = jest.fn<() => Promise<unknown>>().mockResolvedValue({ id: "a1" });
    const prisma = { acquisition: { update } } as any;
    const service = new AcquisitionsService(prisma);

    await service.update("a1", { notes: null });

    expect(update).toHaveBeenCalledWith(
      expect.objectContaining({
        where: { id: "a1" },
        data: { notes: null },
      }),
    );
  });

  it("persists funding and payment details submitted by the acquisition form", async () => {
    const create = jest.fn<() => Promise<unknown>>().mockResolvedValue({ id: "a1" });
    const prisma = { acquisition: { create } } as any;
    const service = new AcquisitionsService(prisma);

    await service.create({
      propertyId: "property-1",
      purchasePrice: 100000,
      auctioneerCommission: 5000,
      ownResourcesAmount: 40000,
      fgtsAmount: 10000,
      financingAmount: 55000,
      otherResourcesAmount: 0,
      acquisitionDate: new Date("2026-11-17"),
      paymentDate: new Date("2026-11-18"),
      paymentMethod: "MIXED",
    });

    expect(create).toHaveBeenCalledWith(
      expect.objectContaining({
        data: expect.objectContaining({
          purchasePrice: 100000,
          auctioneerCommission: 5000,
          ownResourcesAmount: 40000,
          fgtsAmount: 10000,
          financingAmount: 55000,
          otherResourcesAmount: 0,
          acquisitionDate: new Date("2026-11-17"),
          paymentDate: new Date("2026-11-18"),
          paymentMethod: "MIXED",
        }),
      }),
    );
  });
});
