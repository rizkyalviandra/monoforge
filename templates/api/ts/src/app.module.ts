import { Module } from '@nestjs/common';
import { APP_FILTER } from '@nestjs/core';

import { HealthModule } from './health/health.module';
import { ProblemFilter } from './platform/http/problem.filter';

@Module({
  imports: [HealthModule],
  providers: [{ provide: APP_FILTER, useClass: ProblemFilter }],
})
export class AppModule {}
