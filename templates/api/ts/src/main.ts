import 'reflect-metadata';

import { ConsoleLogger } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import type { NestExpressApplication } from '@nestjs/platform-express';

import { AppModule } from './app.module';
import { levelsFrom, loadConfig } from './platform/config/config';

async function bootstrap(): Promise<void> {
  const config = loadConfig(process.env);
  const app = await NestFactory.create<NestExpressApplication>(AppModule, {
    logger: new ConsoleLogger({ json: true, logLevels: levelsFrom(config.logLevel) }),
  });
  app.disable('x-powered-by');
  app.enableShutdownHooks();
  await app.listen(config.port);
}

void bootstrap();
