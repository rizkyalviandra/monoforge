import { InvalidConfigError, levelsFrom, loadConfig } from './config';

describe('loadConfig', () => {
  it.each([
    ['defaults', {}, { port: 8080, logLevel: 'log' }],
    ['custom port', { API_PORT: '9000' }, { port: 9000, logLevel: 'log' }],
    ['debug level', { LOG_LEVEL: 'DEBUG' }, { port: 8080, logLevel: 'debug' }],
    ['error level', { LOG_LEVEL: 'error' }, { port: 8080, logLevel: 'error' }],
  ])('%s', (_name, env, want) => {
    expect(loadConfig(env)).toEqual(want);
  });

  it.each([
    ['non-numeric port', { API_PORT: 'abc' }],
    ['port zero', { API_PORT: '0' }],
    ['port too large', { API_PORT: '70000' }],
    ['unknown level', { LOG_LEVEL: 'loud' }],
  ])('rejects %s', (_name, env) => {
    expect(() => loadConfig(env)).toThrow(InvalidConfigError);
  });
});

describe('levelsFrom', () => {
  it('includes the level and everything more severe', () => {
    expect(levelsFrom('warn')).toEqual(['fatal', 'error', 'warn']);
  });
});
