import { Controller, Get } from '@nestjs/common';

import { HealthService } from '../application/health.service';
import type { Health } from '../domain/health';

@Controller('healthz')
export class HealthController {
  constructor(private readonly health: HealthService) {}

  @Get()
  get(): Health {
    return this.health.check();
  }
}
