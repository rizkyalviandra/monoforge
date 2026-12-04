import {
  type ArgumentsHost,
  BadRequestException,
  Catch,
  type ExceptionFilter,
  HttpException,
  HttpStatus,
  Logger,
} from '@nestjs/common';
import type { Response } from 'express';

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

/** Turns every error into application/problem+json without leaking internals. */
@Catch()
export class ProblemFilter implements ExceptionFilter {
  private readonly logger = new Logger(ProblemFilter.name);

  catch(exception: unknown, host: ArgumentsHost): void {
    const status =
      exception instanceof HttpException ? exception.getStatus() : HttpStatus.INTERNAL_SERVER_ERROR;
    if (status >= 500) {
      this.logger.error(exception instanceof Error ? exception.stack : String(exception));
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
    host
      .switchToHttp()
      .getResponse<Response>()
      .status(status)
      .type('application/problem+json')
      .send(JSON.stringify(problem));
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
