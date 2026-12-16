import { ValidationPipe } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { DocumentBuilder, SwaggerModule } from "@nestjs/swagger";
import { AppModule } from "./app.module";
import { Express } from "express";
import { corsOptions, securityHeaders, trustedProxies } from "./http-security";

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  const express: Express = app.getHttpAdapter().getInstance();
  express.set("trust proxy", trustedProxies(process.env.TRUSTED_PROXIES));
  app.use(securityHeaders(process.env.APP_ENV === "prd"));
  app.enableCors(corsOptions(process.env.APP_ENV, process.env.CORS_ADDITIONAL_ORIGINS));
  app.useGlobalPipes(new ValidationPipe({ whitelist: true, transform: true }));
  const config = new DocumentBuilder()
    .setTitle("Controle Fácil API")
    .setDescription("Gestão de operações imobiliárias de leilão")
    .setVersion("1.0")
    .addBearerAuth()
    .build();
  SwaggerModule.setup("docs", app, SwaggerModule.createDocument(app, config));
  await app.listen(process.env.PORT ?? 3000);
}
bootstrap();
