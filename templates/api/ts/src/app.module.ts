import { type MiddlewareConsumer, Module, type NestModule } from '@nestjs/common';
import { APP_FILTER, APP_PIPE } from '@nestjs/core';

import { HealthModule } from './health/health.module';
import { ProblemFilter } from './platform/http/problem.filter';
import { RequestIdMiddleware } from './platform/http/request-id.middleware';
import { createValidationPipe } from './platform/http/validation';

@Module({
  imports: [HealthModule],
  providers: [
    { provide: APP_FILTER, useClass: ProblemFilter },
    { provide: APP_PIPE, useFactory: createValidationPipe },
  ],
})
export class AppModule implements NestModule {
  configure(consumer: MiddlewareConsumer): void {
    consumer.apply(RequestIdMiddleware).forRoutes('{*path}');
  }
}
