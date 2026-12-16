import {
  BadRequestException,
  Inject,
  Injectable,
} from "@nestjs/common";
import {
  ExpenseCategory,
  ExpenseStatus,
  FinancialCostCategory,
  PartnerType,
} from "@prisma/client";
import { PrismaService } from "../prisma.service";

@Injectable()
export class OperationsService {
  constructor(@Inject(PrismaService) private readonly prisma: PrismaService) {}
  listExpenses(propertyId?: string) {
    return this.prisma.expense.findMany({
      where: { propertyId },
      orderBy: { date: "desc" },
      include: { property: { select: { code: true, title: true } } },
    });
  }
  async createExpense(data: {
    propertyId: string;
    category: ExpenseCategory;
    status?: ExpenseStatus;
    financialCategory?: FinancialCostCategory;
    renovationId?: string;
    description: string;
    amount: number;
    date: string;
    receiptPath?: string;
    contractor?: string;
    contractorPartnerId?: string;
    notes?: string;
  }) {
    const contractor = await this.findPartner(
      data.contractorPartnerId,
      PartnerType.EMPREITEIRA,
    );
    return this.prisma.expense.create({
      data: {
        propertyId: data.propertyId,
        category: data.category,
        financialCategory: data.financialCategory,
        renovationId: data.renovationId,
        contractorPartnerId: data.contractorPartnerId,
        description: data.description,
        amount: data.amount,
        receiptPath: data.receiptPath,
        notes: data.notes,
        contractor: data.contractor ?? contractor?.name,
        status: data.status ?? ExpenseStatus.PENDENTE,
        date: new Date(data.date),
      },
    });
  }
  updateExpenseStatus(id: string, status: ExpenseStatus) {
    return this.prisma.expense.update({
      where: { id },
      data: { status },
    });
  }
  deleteExpense(id: string) {
    return this.prisma.expense.delete({ where: { id } });
  }
  listRenovations(propertyId?: string) {
    return this.prisma.renovation.findMany({
      where: { propertyId },
      orderBy: { startDate: "desc" },
    });
  }
  async createRenovation(data: any) {
    const supplier = await this.findPartner(
      data.supplierPartnerId,
      PartnerType.EMPREITEIRA,
    );
    return this.prisma.renovation.create({
      data: {
        propertyId: data.propertyId,
        description: data.description,
        supplierPartnerId: data.supplierPartnerId,
        plannedAmount: data.plannedAmount,
        contractedAmount: data.contractedAmount,
        actualAmount: data.actualAmount,
        status: data.status,
        supplier: data.supplier ?? supplier?.name,
        startDate: data.startDate ? new Date(data.startDate) : undefined,
        endDate: data.endDate ? new Date(data.endDate) : undefined,
      },
    });
  }
  listAuctions() {
    return this.prisma.auction.findMany({
      include: { property: true },
      orderBy: { auctionDate: "desc" },
    });
  }
  async createAuction(data: any, userId?: string) {
    const { propertyId } = data;
    const auctioneer = await this.findPartner(
      data.auctioneerPartnerId,
      PartnerType.LEILOEIRO,
    );
    const broker = await this.findPartner(
      data.brokerPartnerId,
      PartnerType.CORRETOR,
    );
    const normalizedData = {
      auctioneerPartnerId: data.auctioneerPartnerId,
      brokerPartnerId: data.brokerPartnerId,
      portal: data.portal,
      processNumber: data.processNumber,
      appraisalValue: data.appraisalValue,
      minimumValue: data.minimumValue,
      auctionValue: data.auctionValue,
      notes: data.notes,
      auctioneer: data.auctioneer ?? auctioneer?.name,
      broker: data.broker ?? broker?.name,
      auctionDate: new Date(data.auctionDate),
      acquisitionDate: data.acquisitionDate
        ? new Date(data.acquisitionDate)
        : undefined,
    };
    return this.prisma.$transaction(async (transaction) => {
      const auction = await transaction.auction.upsert({
        where: { propertyId },
        create: { propertyId, ...normalizedData },
        update: normalizedData,
      });
      const current = await transaction.property.findUnique({
        where: { id: propertyId },
        select: { status: true },
      });
      await transaction.property.update({
        where: { id: propertyId },
        data: { status: "ARREMATADO" },
      });
      if (current && current.status !== "ARREMATADO") {
        await transaction.propertyStatusHistory.create({
          data: {
            propertyId,
            fromStatus: current.status,
            toStatus: "ARREMATADO",
          },
        });
      }
      await transaction.propertyEvent.create({
        data: {
          propertyId,
          userId,
          type: "ARREMATACAO",
          title: "Arrematação registrada",
          occurredAt: normalizedData.auctionDate,
        },
      });
      return auction;
    });
  }
  listSales() {
    return this.prisma.sale.findMany({
      include: { property: true },
      orderBy: { saleDate: "desc" },
    });
  }
  async createSale(data: any, userId?: string) {
    const { propertyId } = data;
    const buyer = await this.findPartner(
      data.buyerPartnerId,
      PartnerType.COMPRADOR,
    );
    const normalizedData = {
      buyerPartnerId: data.buyerPartnerId,
      saleAmount: data.saleAmount,
      brokerage: data.brokerage,
      taxes: data.taxes,
      notes: data.notes,
      buyer: data.buyer ?? buyer?.name,
      saleDate: new Date(data.saleDate),
    };
    return this.prisma.$transaction(async (transaction) => {
      const sale = await transaction.sale.upsert({
        where: { propertyId },
        create: { propertyId, ...normalizedData },
        update: normalizedData,
      });
      const current = await transaction.property.findUnique({
        where: { id: propertyId },
        select: { status: true },
      });
      await transaction.property.update({
        where: { id: propertyId },
        data: { status: "VENDIDO" },
      });
      if (current && current.status !== "VENDIDO") {
        await transaction.propertyStatusHistory.create({
          data: {
            propertyId,
            fromStatus: current.status,
            toStatus: "VENDIDO",
          },
        });
      }
      await transaction.propertyEvent.create({
        data: {
          propertyId,
          userId,
          type: "VENDA",
          title: "Venda registrada",
          occurredAt: normalizedData.saleDate,
        },
      });
      return sale;
    });
  }

  private async findPartner(id: string | undefined, type: PartnerType) {
    if (!id) return undefined;
    const partner = await this.prisma.partner.findUnique({
      where: { id },
      select: { id: true, name: true, type: true },
    });
    if (!partner || partner.type !== type) {
      throw new BadRequestException("Parceiro inválido para esta operação");
    }
    return partner;
  }
}
