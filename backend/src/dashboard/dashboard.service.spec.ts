import { DashboardService } from "./dashboard.service";
import { FinancialService } from "../financial/financial.service";

describe("DashboardService", () => {
  it("calculates total cost, net profit and ROI from an operation", async () => {
    const prisma = {
      property: {
        findMany: jest.fn().mockResolvedValue([
          {
            id: "p1",
            code: "CF-1",
            title: "Casa",
            status: "VENDIDO",
            auction: { auctionValue: 100 },
            expenses: [{ amount: 20 }],
            renovations: [{ actualAmount: 30, plannedAmount: 35 }],
            sale: {
              saleAmount: 200,
              brokerage: 10,
              taxes: 5,
              saleDate: new Date(),
            },
            saleScenarios: [],
          },
        ]),
      },
    } as any;
    const result = await new DashboardService(
      prisma,
      new FinancialService(prisma),
    ).summary();
    expect(result.totalInvested).toBe(150);
    expect(result.accumulatedProfit).toBe(35);
    expect(result.averageRoi).toBeCloseTo(23.333, 2);
  });

  it("calculates the conservative simulation profit for unsold properties", async () => {
    const prisma = {
      property: {
        findMany: jest.fn().mockResolvedValue([
          {
            id: "p1",
            code: "CF-1",
            title: "Casa",
            status: "ARREMATADO",
            notes: "Valor de avaliação: R$ 200,00",
            auction: { auctionValue: 100, appraisalValue: 999 },
            expenses: [{ amount: 20 }],
            renovations: [{ actualAmount: 30, plannedAmount: 35 }],
            sale: null,
          },
          {
            id: "p2",
            code: "CF-2",
            title: "Apartamento",
            status: "VENDIDO",
            auction: { auctionValue: 100, appraisalValue: 400 },
            expenses: [],
            renovations: [],
            sale: {
              saleAmount: 200,
              brokerage: 0,
              taxes: 0,
              saleDate: new Date(),
            },
          },
        ]),
      },
    } as any;

    const result = await new DashboardService(
      prisma,
      new FinancialService(prisma),
    ).summary();

    expect(result.projectedProfit).toBe(60);
    expect(result.accumulatedProfit).toBe(100);
  });
});
