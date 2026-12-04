import type { INestApplication } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import request from 'supertest';
import type { App } from 'supertest/types';

import { AppModule } from '../src/app.module';
import { expectMatchesContract } from './contract';

describe('API (e2e)', () => {
  let app: INestApplication<App>;

  beforeAll(async () => {
    const moduleRef = await Test.createTestingModule({ imports: [AppModule] }).compile();
    app = moduleRef.createNestApplication({ logger: false });
    await app.init();
  });

  afterAll(async () => {
    await app.close();
  });

  it('GET /healthz returns ok', async () => {
    const response = await request(app.getHttpServer())
      .get('/healthz')
      .expect(200)
      .expect('Content-Type', /application\/json/)
      .expect({ status: 'ok' });
    expectMatchesContract('get', '/healthz', response);
  });

  it('unknown routes return problem+json', async () => {
    const response = await request(app.getHttpServer())
      .get('/nope')
      .expect(404)
      .expect('Content-Type', /application\/problem\+json/)
      .expect({ type: 'about:blank', title: 'Not found', status: 404 });
    expectMatchesContract('get', '/nope', response);
  });
});
