import { Module } from "@nestjs/common";
import { PrismaService } from "../prisma.service";
import { FinancialService } from "./financial.service";

@Module({
  providers: [PrismaService, FinancialService],
  exports: [FinancialService],
})
export class FinancialModule {}
