import { FinancialService } from "./financial.service";

describe("FinancialService", () => {
  const service = new FinancialService({} as any);

  it("prefers acquisition purchase price over the V1 auction value", () => {
    const result = service.calculate({
      acquisition: { purchasePrice: "120" },
      auction: { auctionValue: "999" },
      expenses: [{ amount: "20" }],
      renovations: [
        { actualAmount: null, plannedAmount: "30", status: "PLANEJADA" },
      ],
      sale: { saleAmount: "250", brokerage: "10", taxes: "5" },
    });

    expect(result.purchaseCost).toBe(120);
    expect(result.renovations).toBe(0);
    expect(result.pendingExpenses).toBe(30);
    expect(result.costTotal).toBe(140);
    expect(result.plannedCostTotal).toBe(170);
    expect(result.saleCosts).toBe(15);
    expect(result.netProfit).toBe(95);
    expect(result.roi).toBeCloseTo(67.857, 2);
  });

  it("counts completed renovation costs as realized instead of pending", () => {
    const result = service.calculate({
      acquisition: { purchasePrice: 100 },
      expenses: [],
      renovations: [
        { actualAmount: "25", plannedAmount: "40", status: "CONCLUIDA" },
      ],
      sale: null,
    });

    expect(result.renovations).toBe(25);
    expect(result.pendingExpenses).toBe(0);
    expect(result.costTotal).toBe(125);
    expect(result.plannedCostTotal).toBe(125);
  });

  it("falls back to auction value for V1 properties without an acquisition", () => {
    const result = service.calculate({
      acquisition: null,
      auction: { auctionValue: 100 },
      expenses: [],
      renovations: [],
      sale: null,
    });

    expect(result.purchaseCost).toBe(100);
    expect(result.costTotal).toBe(100);
    expect(result.netProfit).toBe(-100);
    expect(result.roi).toBe(-100);
  });
});
