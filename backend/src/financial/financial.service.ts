import { Inject, Injectable, NotFoundException } from "@nestjs/common";
import { PrismaService } from "../prisma.service";

const money = (value: unknown) => Number(value ?? 0);

export interface FinancialResult {
  purchaseCost: number;
  expenses: number;
  renovations: number;
  pendingExpenses: number;
  costTotal: number;
  plannedCostTotal: number;
  sale: number;
  saleCosts: number;
  netProfit: number;
  roi: number;
}

@Injectable()
export class FinancialService {
  constructor(@Inject(PrismaService) private readonly prisma: PrismaService) {}

  calculate(property: {
    acquisition?: { purchasePrice: unknown } | null;
    auction?: { auctionValue: unknown } | null;
    expenses: Array<{ amount: unknown }>;
    renovations: Array<{
      actualAmount: unknown;
      plannedAmount: unknown;
      status?: string;
    }>;
    sale?: { saleAmount: unknown; brokerage: unknown; taxes: unknown } | null;
  }): FinancialResult {
    const purchaseCost =
      property.acquisition?.purchasePrice != null
        ? money(property.acquisition.purchasePrice)
        : money(property.auction?.auctionValue);
    const expenses = property.expenses.reduce(
      (sum, item) => sum + money(item.amount),
      0,
    );
    const renovations = property.renovations.reduce(
      (sum, item) => sum + money(item.actualAmount),
      0,
    );
    const pendingExpenses = property.renovations
      .filter((item) => item.status === "PLANEJADA")
      .reduce((sum, item) => sum + money(item.plannedAmount), 0);
    const costTotal = purchaseCost + expenses + renovations;
    const plannedCostTotal = costTotal + pendingExpenses;
    const sale = money(property.sale?.saleAmount);
    const saleCosts =
      money(property.sale?.brokerage) + money(property.sale?.taxes);
    const netProfit = sale - costTotal - saleCosts;

    return {
      purchaseCost,
      expenses,
      renovations,
      pendingExpenses,
      costTotal,
      plannedCostTotal,
      sale,
      saleCosts,
      netProfit,
      roi: costTotal > 0 ? (netProfit / costTotal) * 100 : 0,
    };
  }

  async forProperty(propertyId: string) {
    const property = await this.prisma.property.findUnique({
      where: { id: propertyId },
      include: {
        acquisition: true,
        auction: true,
        expenses: true,
        renovations: true,
        sale: true,
      },
    });
    if (!property) throw new NotFoundException("Imóvel não encontrado");
    return this.calculate(property);
  }
}
