import { PartialType } from "@nestjs/swagger";
import { PropertyDocumentStatus, PropertyDocumentType } from "@prisma/client";
import { Transform } from "class-transformer";
import {
  IsDate,
  IsEnum,
  IsOptional,
  IsString,
  MaxLength,
} from "class-validator";
import { toDate } from "../../validation-transforms";

export class CreateDocumentDto {
  @IsEnum(PropertyDocumentType)
  type!: PropertyDocumentType;

  @IsString()
  @MaxLength(200)
  title!: string;

  @IsOptional()
  @IsEnum(PropertyDocumentStatus)
  status?: PropertyDocumentStatus;

  @IsOptional()
  @Transform(toDate)
  @IsDate()
  documentDate?: Date | null;

  @IsOptional()
  @IsString()
  @MaxLength(2000)
  description?: string | null;
}

export class UpdateDocumentDto extends PartialType(CreateDocumentDto) {}