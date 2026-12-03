import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { HealthStatus } from './HealthStatus';

function renderWithClient() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <HealthStatus />
    </QueryClientProvider>,
  );
}

function jsonResponse(body: unknown, status: number, contentType = 'application/json') {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': contentType } });
}

describe('HealthStatus', () => {
  it('shows a loading state, then the API status', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.resolve(jsonResponse({ status: 'ok' }, 200))),
    );
    renderWithClient();

    expect(screen.getByRole('status')).toHaveTextContent('Checking the API…');
    expect(await screen.findByText('The API is up.')).toBeInTheDocument();
  });

  it('shows an error with a retry button when the API fails', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        jsonResponse(
          { type: 'about:blank', title: 'Service unavailable', status: 503 },
          503,
          'application/problem+json',
        ),
      )
      .mockResolvedValueOnce(jsonResponse({ status: 'ok' }, 200));
    vi.stubGlobal('fetch', fetchMock);
    renderWithClient();

    expect(await screen.findByText("We couldn't reach the API.")).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('The API is up.')).toBeInTheDocument();
  });
});
