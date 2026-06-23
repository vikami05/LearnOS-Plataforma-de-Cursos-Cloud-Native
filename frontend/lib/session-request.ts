import { refreshAuth } from '@/lib/api';
import { getSession, saveSession, type Session } from '@/lib/auth';

type SessionRequest<T> = (token: string) => Promise<T>;

function isUnauthorized(error: unknown) {
  return typeof error === 'object' && error !== null && 'status' in error && (error as { status?: number }).status === 401;
}

export async function runWithSession<T>(session: Session | null, request: SessionRequest<T>) {
  const current = session ?? getSession();
  if (!current?.accessToken) {
    throw new Error('Sesión no disponible');
  }

  try {
    return await request(current.accessToken);
  } catch (error) {
    if (!current.refreshToken || !isUnauthorized(error)) {
      throw error;
    }

    const refreshed = await refreshAuth(current.refreshToken);
    const nextSession: Session = {
      accessToken: refreshed.access_token,
      refreshToken: refreshed.refresh_token,
      user: refreshed.user,
    };

    saveSession(nextSession);
    return request(refreshed.access_token);
  }
}
