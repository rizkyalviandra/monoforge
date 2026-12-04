import { randomUUID } from 'node:crypto';

import { Injectable, Logger, type NestMiddleware } from '@nestjs/common';
import type { NextFunction, Request, Response } from 'express';

export const REQUEST_ID_HEADER = 'X-Request-Id';

const MAX_LENGTH = 128;

/**
 * Propagates X-Request-Id, or creates one, returns it on the response and
 * logs one JSON line per request with it, like the other API slots.
 */
@Injectable()
export class RequestIdMiddleware implements NestMiddleware {
  private readonly logger = new Logger('HTTP');

  use(request: Request, response: Response, next: NextFunction): void {
    const incoming = request.get(REQUEST_ID_HEADER) ?? '';
    const id = incoming.length > 0 && incoming.length <= MAX_LENGTH ? incoming : randomUUID();
    response.setHeader(REQUEST_ID_HEADER, id);

    const started = performance.now();
    response.on('finish', () => {
      this.logger.log({
        msg: 'request',
        requestId: id,
        method: request.method,
        path: request.originalUrl,
        status: response.statusCode,
        durationMs: Math.round(performance.now() - started),
      });
    });
    next();
  }
}
