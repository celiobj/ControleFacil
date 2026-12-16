import {
  Body,
  Controller,
  Delete,
  Get,
  Inject,
  Param,
  Patch,
  Post,
  Query,
  Req,
  UseGuards,
} from "@nestjs/common";
import { ApiBearerAuth, ApiTags } from "@nestjs/swagger";
import { ExpenseStatus } from "@prisma/client";
import { IsEnum } from "class-validator";
import { Request } from "express";
import { JwtGuard } from "../auth/jwt.guard";
import { OperationsService } from "./operations.service";
import { CreateAuctionDto, CreateExpenseDto, CreateRenovationDto, CreateSaleDto } from "./operations.dto";

type AuthenticatedRequest = Request & { user?: { sub?: string } };

class ExpenseStatusDto {
  @IsEnum(ExpenseStatus)
  status!: ExpenseStatus;
}

@ApiTags("operations")
@ApiBearerAuth()
@UseGuards(JwtGuard)
@Controller()
export class OperationsController {
  constructor(
    @Inject(OperationsService) private readonly service: OperationsService,
  ) {}
  @Get("expenses") expenses(@Query("propertyId") propertyId?: string) {
    return this.service.listExpenses(propertyId);
  }
  @Post("expenses") expense(@Body() body: CreateExpenseDto) {
    return this.service.createExpense(body);
  }
  @Patch("expenses/:id/status") updateExpenseStatus(
    @Param("id") id: string,
    @Body() body: ExpenseStatusDto,
  ) {
    return this.service.updateExpenseStatus(id, body.status);
  }
  @Delete("expenses/:id") removeExpense(@Param("id") id: string) {
    return this.service.deleteExpense(id);
  }
  @Get("renovations") renovations(@Query("propertyId") propertyId?: string) {
    return this.service.listRenovations(propertyId);
  }
  @Post("renovations") renovation(@Body() body: CreateRenovationDto) {
    return this.service.createRenovation(body);
  }
  @Get("auctions") auctions() {
    return this.service.listAuctions();
  }
  @Post("auctions") auction(
    @Body() body: CreateAuctionDto,
    @Req() request: AuthenticatedRequest,
  ) {
    return this.service.createAuction(body, request.user?.sub);
  }
  @Get("sales") sales() {
    return this.service.listSales();
  }
  @Post("sales") sale(
    @Body() body: CreateSaleDto,
    @Req() request: AuthenticatedRequest,
  ) {
    return this.service.createSale(body, request.user?.sub);
  }
}
