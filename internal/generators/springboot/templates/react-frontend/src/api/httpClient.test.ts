import { http, HttpError } from './httpClient';
import { authStore } from '../services/authStore';

function jsonResponse(status: number, body?: unknown): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('httpClient', () => {
  const fetchMock = vi.fn<typeof fetch>();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
    authStore.clear();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('attaches the bearer token when authenticated', async () => {
    authStore.setAuthData({ name: 'Jane', email: 'jane@example.com', role: 'ROLE_USER' }, 'abc');
    fetchMock.mockResolvedValueOnce(jsonResponse(200, { ok: true }));

    await http.get('/api/users/me');

    const headers = fetchMock.mock.calls[0][1]!.headers as Headers;
    expect(headers.get('Authorization')).toBe('Bearer abc');
  });

  it('clears the local session when the access token expires', async () => {
    authStore.setAuthData({ name: 'Jane', email: 'jane@example.com', role: 'ROLE_USER' }, 'old');
    const onExpired = vi.fn();
    const unsubscribe = authStore.onSessionExpired(onExpired);
    fetchMock.mockResolvedValueOnce(jsonResponse(401));

    await expect(http.get('/api/users/me')).rejects.toBeInstanceOf(HttpError);

    expect(authStore.isAuthenticated()).toBe(false);
    expect(onExpired).toHaveBeenCalledOnce();
    expect(fetchMock).toHaveBeenCalledOnce();
    unsubscribe();
  });

  it('maps network failures to status 0', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));

    await expect(http.get('/api/anything')).rejects.toMatchObject({ status: 0 });
  });
});
