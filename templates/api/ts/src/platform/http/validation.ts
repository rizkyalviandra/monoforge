import { ValidationPipe } from '@nestjs/common';

/**
 * Validates request DTOs (class-validator decorators) for every route.
 * Unknown fields are rejected, and payloads become DTO instances.
 * Failures reach ProblemFilter as 400 problem+json with a `detail`.
 */
export function createValidationPipe(): ValidationPipe {
  return new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true, transform: true });
}
