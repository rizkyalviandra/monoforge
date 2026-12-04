import { Body, Controller, type INestApplication, Post } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import { IsString, MaxLength, MinLength } from 'class-validator';
import request from 'supertest';
import type { App } from 'supertest/types';

import { AppModule } from '../src/app.module';

// The pattern for request bodies: a DTO class with class-validator rules,
// declared in src/<feature>/transport/ next to its controller.
class CreateNoteDto {
  @IsString()
  @MinLength(1)
  @MaxLength(200)
  title!: string;
}

@Controller('notes')
class NotesController {
  @Post()
  create(@Body() dto: CreateNoteDto): CreateNoteDto {
    return dto;
  }
}

describe('request validation (e2e)', () => {
  let app: INestApplication<App>;

  beforeAll(async () => {
    const moduleRef = await Test.createTestingModule({
      imports: [AppModule],
      controllers: [NotesController],
    }).compile();
    app = moduleRef.createNestApplication({ logger: false });
    await app.init();
  });

  afterAll(async () => {
    await app.close();
  });

  it('accepts a valid body', async () => {
    await request(app.getHttpServer()).post('/notes').send({ title: 'Hello' }).expect(201).expect({
      title: 'Hello',
    });
  });

  it.each([
    ['missing field', {}, 'title must be a string'],
    ['unknown field', { title: 'Hello', extra: true }, 'property extra should not exist'],
  ])('rejects %s with problem+json', async (_name, body, detail) => {
    const response = await request(app.getHttpServer())
      .post('/notes')
      .send(body)
      .expect(400)
      .expect('Content-Type', /application\/problem\+json/);
    expect(response.body).toMatchObject({ type: 'about:blank', title: 'Bad request', status: 400 });
    expect(response.body).toHaveProperty('detail', expect.stringContaining(detail));
  });
});
