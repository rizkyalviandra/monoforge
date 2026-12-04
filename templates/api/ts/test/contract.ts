import { existsSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

import Ajv2020 from 'ajv/dist/2020';
import type { Response } from 'supertest';
import { parse } from 'yaml';

/**
 * Checks HTTP responses against the OpenAPI contract in
 * packages/contracts/openapi.yaml, so the API cannot drift from it unnoticed.
 */

type Obj = Record<string, unknown>;

const SPEC_PATH = join('packages', 'contracts', 'openapi.yaml');

let cached: Obj | undefined;

function spec(): Obj {
  cached ??= parse(readFileSync(findUp(SPEC_PATH), 'utf8')) as Obj;
  return cached;
}

function findUp(rel: string): string {
  let dir = process.cwd();
  for (;;) {
    const candidate = join(dir, rel);
    if (existsSync(candidate)) {
      return candidate;
    }
    const parent = dirname(dir);
    if (parent === dir) {
      throw new Error(`${rel} not found above ${process.cwd()}`);
    }
    dir = parent;
  }
}

function isObj(value: unknown): value is Obj {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function child(value: unknown, key: string): unknown {
  return isObj(value) ? value[key] : undefined;
}

/** Matches a concrete path such as /notes/42 to a template such as /notes/{id}. */
function matches(template: string, path: string): boolean {
  const want = template.replace(/^\/|\/$/g, '').split('/');
  const got = path.replace(/^\/|\/$/g, '').split('/');
  return (
    want.length === got.length && want.every((seg, i) => seg.startsWith('{') || seg === got[i])
  );
}

function operation(method: string, path: string): Obj | undefined {
  const paths = child(spec(), 'paths');
  if (!isObj(paths)) {
    return undefined;
  }
  for (const [template, item] of Object.entries(paths)) {
    if (matches(template, path)) {
      const op = child(item, method);
      return isObj(op) ? op : undefined;
    }
  }
  return undefined;
}

function responseSchema(method: string, path: string, status: number, mediaType: string): unknown {
  const op = operation(method, path);
  if (op === undefined) {
    if (mediaType !== 'application/problem+json') {
      throw new Error('route is not in the contract, so it must answer application/problem+json');
    }
    return { $ref: '#/components/schemas/Problem' };
  }
  const responses = child(op, 'responses');
  const code = String(status);
  const response =
    child(responses, code) ??
    child(responses, `${code.charAt(0)}XX`) ??
    child(responses, 'default');
  if (response === undefined) {
    throw new Error(`status ${code} is not documented`);
  }
  const media = child(child(response, 'content'), mediaType);
  if (media === undefined) {
    throw new Error(`content type "${mediaType}" is not documented for status ${code}`);
  }
  return child(media, 'schema');
}

/**
 * Fails when a response is not described by the contract: an undocumented
 * status or content type, or a body that does not match the schema. Routes
 * the contract does not define must answer with the Problem schema.
 */
export function expectMatchesContract(method: string, path: string, response: Response): void {
  const mediaType = response.get('Content-Type')?.split(';')[0]?.trim() ?? '';
  const where = `${method.toUpperCase()} ${path} -> ${String(response.status)} ${mediaType}`;

  let schema: unknown;
  try {
    schema = responseSchema(method.toLowerCase(), path, response.status, mediaType);
  } catch (error) {
    throw new Error(`contract: ${where}: ${(error as Error).message}`, { cause: error });
  }

  // OpenAPI 3.1 schemas are JSON Schema 2020-12; components.schemas become $defs.
  const root = JSON.parse(
    JSON.stringify({
      ...(isObj(schema) ? schema : {}),
      $defs: child(child(spec(), 'components'), 'schemas'),
    }).replaceAll('#/components/schemas/', '#/$defs/'),
  ) as Obj;
  const ajv = new Ajv2020({ strict: false, allErrors: true, validateFormats: false });
  const validate = ajv.compile(root);
  if (!validate(JSON.parse(response.text))) {
    throw new Error(
      `contract: ${where} body does not match the contract:\n${ajv.errorsText(validate.errors, { separator: '\n' })}`,
    );
  }
}
