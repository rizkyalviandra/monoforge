import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, userEvent } from '@testing-library/react-native';

import { HealthStatus } from './HealthStatus';

async function renderWithClient() {
  // gcTime: Infinity schedules no cache-GC timer, so Jest can exit right away.
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: Infinity } },
  });
  await render(
    <QueryClientProvider client={client}>
      <HealthStatus />
    </QueryClientProvider>,
  );
}

function jsonResponse(body: unknown, status: number, contentType = 'application/json') {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': contentType } });
}

afterEach(() => {
  jest.restoreAllMocks();
});

describe('HealthStatus', () => {
  it('shows a loading state, then the API status', async () => {
    jest.spyOn(globalThis, 'fetch').mockResolvedValue(jsonResponse({ status: 'ok' }, 200));
    await renderWithClient();

    expect(screen.getByTestId('health-status')).toHaveTextContent('Checking the API…');
    expect(await screen.findByText('The API is up.')).toBeOnTheScreen();
  });

  it('shows an error with a retry button when the API fails', async () => {
    jest
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        jsonResponse(
          { type: 'about:blank', title: 'Service unavailable', status: 503 },
          503,
          'application/problem+json',
        ),
      )
      .mockResolvedValueOnce(jsonResponse({ status: 'ok' }, 200));
    await renderWithClient();

    expect(await screen.findByText("We couldn't reach the API.")).toBeOnTheScreen();
    await userEvent.press(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('The API is up.')).toBeOnTheScreen();
  });
});
