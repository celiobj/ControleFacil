import { PropertyEventType } from "@prisma/client";
import { Transform } from "class-transformer";
import { IsDate, IsEnum, IsOptional, IsString, MaxLength } from "class-validator";
import { toDate } from "../../validation-transforms";

export class CreateEventDto {
  @IsEnum(PropertyEventType)
  type!: PropertyEventType;

  @IsString()
  @MaxLength(200)
  title!: string;

  @IsOptional()
  @IsString()
  @MaxLength(2000)
  description?: string | null;

  @IsOptional()
  @Transform(toDate)
  @IsDate()
  eventDate?: Date;
}