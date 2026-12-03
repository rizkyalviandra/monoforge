import { Injectable } from '@nestjs/common';

import type { Health } from '../domain/health';

@Injectable()
export class HealthService {
  /** Reports whether the API can serve requests. Add dependency checks here. */
  check(): Health {
    return { status: 'ok' };
  }
}
