import {
  type ArgumentsHost,
  BadRequestException,
  Catch,
  type ExceptionFilter,
  HttpException,
  HttpStatus,
  Logger,
  NotFoundException,
} from '@nestjs/common';
import { HttpAdapterHost } from '@nestjs/core';
import type { Request, Response } from 'express';

/** RFC 9457 problem details, matching Problem.yaml in packages/contracts. */
export interface Problem {
  type: string;
  title: string;
  status: number;
  detail?: string;
}

const titles: Partial<Record<number, string>> = {
  [HttpStatus.BAD_REQUEST]: 'Bad request',
  [HttpStatus.NOT_FOUND]: 'Not found',
  [HttpStatus.METHOD_NOT_ALLOWED]: 'Method not allowed',
  [HttpStatus.INTERNAL_SERVER_ERROR]: 'Internal server error',
};

/** The parts of an Express router layer used to find the methods of a path. */
interface RouterLayer {
  route?: { methods: Record<string, boolean | undefined> };
  match(path: string): boolean;
}

/** Turns every error into application/problem+json without leaking internals. */
@Catch()
export class ProblemFilter implements ExceptionFilter {
  private readonly logger = new Logger(ProblemFilter.name);

  constructor(private readonly adapterHost: HttpAdapterHost) {}

  catch(exception: unknown, host: ArgumentsHost): void {
    const http = host.switchToHttp();
    const request = http.getRequest<Request>();
    const response = http.getResponse<Response>();

    let status =
      exception instanceof HttpException ? exception.getStatus() : HttpStatus.INTERNAL_SERVER_ERROR;
    if (status >= 500) {
      this.logger.error(exception instanceof Error ? exception.stack : String(exception));
    }

    // A known path with another method is 405, like the other API slots.
    if (exception instanceof NotFoundException) {
      const allowed = this.allowedMethods(request.path);
      if (allowed.length > 0 && !allowed.includes(request.method)) {
        status = HttpStatus.METHOD_NOT_ALLOWED;
        response.setHeader('Allow', allowed.join(', '));
      }
    }

    const problem: Problem = {
      type: 'about:blank',
      title: titles[status] ?? (exception instanceof HttpException ? exception.message : 'Error'),
      status,
    };
    const detail =
      exception instanceof BadRequestException ? validationDetail(exception) : undefined;
    if (detail !== undefined) {
      problem.detail = detail;
    }
    response.status(status).type('application/problem+json').send(JSON.stringify(problem));
  }

  /** Methods with a route for this path, read from the Express router. */
  private allowedMethods(path: string): string[] {
    const app = this.adapterHost.httpAdapter.getInstance<{ router?: { stack: RouterLayer[] } }>();
    const methods = new Set<string>();
    for (const layer of app.router?.stack ?? []) {
      if (layer.route !== undefined && layer.match(path)) {
        for (const [method, enabled] of Object.entries(layer.route.methods)) {
          if (enabled === true && method !== '_all') {
            methods.add(method.toUpperCase());
          }
        }
      }
    }
    return [...methods];
  }
}

/** Joins ValidationPipe messages (user-safe: they name fields and rules only). */
function validationDetail(exception: BadRequestException): string | undefined {
  const body = exception.getResponse();
  if (typeof body === 'object' && 'message' in body && Array.isArray(body.message)) {
    return body.message.map(String).join('; ');
  }
  return undefined;
}
