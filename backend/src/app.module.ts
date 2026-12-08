import { Module } from "@nestjs/common";
import { ConfigModule } from "@nestjs/config";
import { ServeStaticModule } from "@nestjs/serve-static";
import { join } from "node:path";
import { PrismaService } from "./prisma.service";
import { AuthModule } from "./auth/auth.module";
import { PropertiesModule } from "./properties/properties.module";
import { OperationsModule } from "./operations/operations.module";
import { DashboardModule } from "./dashboard/dashboard.module";
import { ReportsModule } from "./reports/reports.module";
import { UsersModule } from "./users/users.module";
import { ChecklistsModule } from "./checklists/checklists.module";
import { PartnersModule } from "./partners/partners.module";
import { AcquisitionsModule } from "./acquisitions/acquisitions.module";
import { DocumentsModule } from "./documents/documents.module";
import { EventsModule } from "./events/events.module";
import { FinancialModule } from "./financial/financial.module";
import { PossessionModule } from "./possession/possession.module";
import { RegularizationModule } from "./regularization/regularization.module";
import { ScenariosModule } from "./scenarios/scenarios.module";

@Module({
  imports: [
    ConfigModule.forRoot({
      isGlobal: true,
      envFilePath:
        process.env.APP_ENV === "local"
          ? []
          : [
              join(
                __dirname,
                "..",
                process.env.APP_ENV === "hml" ? ".env.hml" : ".env.prd",
              ),
              join(__dirname, "..", ".env"),
            ],
      ignoreEnvFile: process.env.APP_ENV === "local",
    }),
    ServeStaticModule.forRoot({ rootPath: join(__dirname, "..", "public") }),
    AuthModule,
    PropertiesModule,
    OperationsModule,
    DashboardModule,
    ReportsModule,
    UsersModule,
    ChecklistsModule,
    PartnersModule,
    AcquisitionsModule,
    DocumentsModule,
    EventsModule,
    FinancialModule,
    PossessionModule,
    RegularizationModule,
    ScenariosModule,
  ],
  providers: [PrismaService],
})
export class AppModule {}
