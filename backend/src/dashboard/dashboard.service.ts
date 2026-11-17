import { Inject, Injectable } from "@nestjs/common";
import { FinancialService } from "../financial/financial.service";
import { PrismaService } from "../prisma.service";

const appraisalFromNotes = (notes?: string | null) => {
  const match = notes?.match(
    /Valor de avalia[çc][ãa]o:\s*R\$\s*([\d.]+(?:,\d+)?)/i,
  );
  return match ? Number(match[1].replace(/\./g, "").replace(",", ".")) : 0;
};

@Injectable()
export class DashboardService {
  constructor(
    @Inject(PrismaService) private readonly prisma: PrismaService,
    @Inject(FinancialService) private readonly financial: FinancialService,
  ) {}
  async summary() {
    const properties = await this.prisma.property.findMany({
      where: { status: { not: "CANCELADO" } },
      include: {
        auction: true,
        acquisition: true,
        expenses: true,
        renovations: true,
        sale: true,
      },
    });
    const rows = properties.map((property) => {
      const finances = this.financial.calculate(property);
      const purchase = Number(property.auction?.auctionValue ?? 0);
      const launchedExpenses = property.expenses.reduce(
        (sum, expense) => sum + Number(expense.amount ?? 0),
        0,
      );
      const expensePercent = purchase
        ? Number(((launchedExpenses / purchase) * 100).toFixed(2))
        : 0;
      const simulationInvestment =
        purchase + (purchase * expensePercent) / 100;
      const market =
        appraisalFromNotes(property.notes) ||
        Number(property.auction?.appraisalValue ?? 0);
      const projectedProfit = property.sale
        ? 0
        : market * 0.9 - simulationInvestment;
      return {
        propertyId: property.id,
        code: property.code,
        title: property.title,
        costTotal: finances.costTotal,
        sale: finances.sale,
        netProfit: finances.netProfit,
        roi: finances.roi,
        projectedProfit,
        saleDate: property.sale?.saleDate,
      };
    });
    const sold = rows.filter((row) => row.sale > 0);
    const totalInvested = rows.reduce((sum, row) => sum + row.costTotal, 0);
    const byStatus: Record<string, number> = {};
    for (const property of properties)
      byStatus[property.status] = (byStatus[property.status] ?? 0) + 1;
    return {
      totalInvested,
      totalSold: sold.reduce((sum, row) => sum + row.sale, 0),
      accumulatedProfit: sold.reduce((sum, row) => sum + row.netProfit, 0),
      projectedProfit: rows.reduce((sum, row) => sum + row.projectedProfit, 0),
      averageRoi: sold.length
        ? sold.reduce((sum, row) => sum + row.roi, 0) / sold.length
        : 0,
      propertyCount: properties.length,
      byStatus,
      operations: rows,
    };
  }
}
