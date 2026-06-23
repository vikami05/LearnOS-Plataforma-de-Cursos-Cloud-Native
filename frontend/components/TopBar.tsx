'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';

import { clearSession, getSession, type Session } from '@/lib/auth';

export function TopBar() {
  const [session, setSession] = useState<Session | null>(null);

  useEffect(() => {
    setSession(getSession());
  }, []);

  function handleLogout() {
    clearSession();
    setSession(null);
    window.location.href = '/';
  }

  return (
    <header className="topbar">
      <Link href="/" className="brand">
        <span className="brand-logo">L</span>
        <div>
          <strong>LearnOS</strong>
          <span>Plataforma de cursos</span>
        </div>
      </Link>

      <nav className="nav">
        <Link href="/courses">Catálogo</Link>

        {session ? (
          <>
            <Link href="/dashboard">Dashboard</Link>
            <span className="chip">{session.user.role}</span>
            <button type="button" onClick={handleLogout} className="ghost">
              Cerrar sesión
            </button>
          </>
        ) : (
          <>
            <Link href="/login">Iniciar sesión</Link>
            <Link href="/register" className="primary">
              Registrarse
            </Link>
          </>
        )}
      </nav>
    </header>
  );
}
