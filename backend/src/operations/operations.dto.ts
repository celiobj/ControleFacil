import { applyDecorators } from "@nestjs/common";
import { ExpenseCategory, ExpenseStatus, FinancialCostCategory, RenovationStatus } from "@prisma/client";
import { Transform, TransformFnParams } from "class-transformer";
import { IsDateString, IsEnum, IsNotEmpty, IsNumber, IsOptional, IsString, IsUUID, Max, MaxLength, Min } from "class-validator";

const optionalId = ({ value }: TransformFnParams) => value === "" ? undefined : value;
const toMoney = ({ value }: TransformFnParams) =>
  typeof value === "string" && /^\d+(\.\d{1,2})?$/.test(value) ? Number(value) : value;
const Money = () => applyDecorators(
  Transform(toMoney),
  IsNumber({ maxDecimalPlaces: 2 }),
  Min(0),
  Max(999999999999.99),
);

export class CreateExpenseDto {
  @IsUUID() propertyId!: string;
  @IsEnum(ExpenseCategory) category!: ExpenseCategory;
  @IsOptional() @IsEnum(ExpenseStatus) status?: ExpenseStatus;
  @IsOptional() @IsEnum(FinancialCostCategory) financialCategory?: FinancialCostCategory;
  @IsOptional() @Transform(optionalId) @IsUUID() renovationId?: string;
  @IsOptional() @Transform(optionalId) @IsUUID() contractorPartnerId?: string;
  @IsString() @IsNotEmpty() @MaxLength(2000) description!: string;
  @Money() amount!: number;
  @IsDateString({ strict: true }) date!: string;
  @IsOptional() @IsString() @MaxLength(2000) receiptPath?: string;
  @IsOptional() @IsString() @MaxLength(255) contractor?: string;
  @IsOptional() @IsString() @MaxLength(2000) notes?: string;
}

export class CreateRenovationDto {
  @IsUUID() propertyId!: string;
  @IsString() @IsNotEmpty() @MaxLength(2000) description!: string;
  @IsOptional() @IsString() @MaxLength(255) supplier?: string;
  @IsOptional() @Transform(optionalId) @IsUUID() supplierPartnerId?: string;
  @IsOptional() @Money() plannedAmount?: number;
  @IsOptional() @Money() contractedAmount?: number;
  @IsOptional() @Money() actualAmount?: number;
  @IsOptional() @IsDateString({ strict: true }) startDate?: string;
  @IsOptional() @IsDateString({ strict: true }) endDate?: string;
  @IsOptional() @IsEnum(RenovationStatus) status?: RenovationStatus;
}

export class CreateAuctionDto {
  @IsUUID() propertyId!: string;
  @IsOptional() @Transform(optionalId) @IsUUID() auctioneerPartnerId?: string;
  @IsOptional() @Transform(optionalId) @IsUUID() brokerPartnerId?: string;
  @IsString() @IsNotEmpty() @MaxLength(255) auctioneer!: string;
  @IsOptional() @IsString() @MaxLength(255) broker?: string;
  @IsOptional() @IsString() @MaxLength(255) portal?: string;
  @IsOptional() @IsString() @MaxLength(255) processNumber?: string;
  @IsOptional() @Money() appraisalValue?: number;
  @IsOptional() @Money() minimumValue?: number;
  @Money() auctionValue!: number;
  @IsDateString({ strict: true }) auctionDate!: string;
  @IsOptional() @IsDateString({ strict: true }) acquisitionDate?: string;
  @IsOptional() @IsString() @MaxLength(2000) notes?: string;
}

export class CreateSaleDto {
  @IsUUID() propertyId!: string;
  @IsOptional() @Transform(optionalId) @IsUUID() buyerPartnerId?: string;
  @IsString() @IsNotEmpty() @MaxLength(255) buyer!: string;
  @Money() saleAmount!: number;
  @IsDateString({ strict: true }) saleDate!: string;
  @IsOptional() @Money() brokerage?: number;
  @IsOptional() @Money() taxes?: number;
  @IsOptional() @IsString() @MaxLength(2000) notes?: string;
}
