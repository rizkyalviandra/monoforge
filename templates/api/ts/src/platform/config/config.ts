import type { LogLevel } from '@nestjs/common';

export interface Config {
  port: number;
  logLevel: LogLevel;
}

/** Thrown when an environment variable has an invalid value. */
export class InvalidConfigError extends Error {
  override readonly name = 'InvalidConfigError';
}

const logLevels = ['fatal', 'error', 'warn', 'log', 'debug', 'verbose'] as const;
// LOG_LEVEL follows the other API slots (debug|info|warn|error).
const levelAliases: Record<string, LogLevel> = { info: 'log' };

/** Reads configuration from environment variables, with defaults. */
export function loadConfig(env: Record<string, string | undefined>): Config {
  const rawPort = env.API_PORT ?? '8080';
  const port = Number(rawPort);
  if (!/^\d+$/.test(rawPort) || port < 1 || port > 65535) {
    throw new InvalidConfigError(`API_PORT must be 1-65535, got "${rawPort}"`);
  }

  const rawLevel = (env.LOG_LEVEL ?? 'info').toLowerCase();
  const logLevel = levelAliases[rawLevel] ?? rawLevel;
  if (!(logLevels as readonly string[]).includes(logLevel)) {
    throw new InvalidConfigError(`LOG_LEVEL must be debug, info, warn or error, got "${rawLevel}"`);
  }

  return { port, logLevel: logLevel as LogLevel };
}

/** Log levels at or above the given level, as Nest expects them. */
export function levelsFrom(level: LogLevel): LogLevel[] {
  return logLevels.slice(0, logLevels.indexOf(level) + 1);
}
