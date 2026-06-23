'use client';

import Link from 'next/link';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { login, register } from '@/lib/api';
import { saveSession } from '@/lib/auth';

type Props = {
  mode: 'login' | 'register';
};

export function AuthForm({ mode }: Props) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [role, setRole] = useState('student');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const isLogin = mode === 'login';

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError('');

    try {
      const result = isLogin
        ? await login(email, password)
        : await register(email, password, role, firstName, lastName);
      saveSession({ accessToken: result.access_token, refreshToken: result.refresh_token, user: result.user });
      window.location.href = '/dashboard';
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al procesar la solicitud');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="content auth-grid">
      <section className="hero">
        <div className="section-heading" style={{ marginBottom: '0.5rem' }}>
          <span className="badge">{isLogin ? 'Bienvenido de vuelta' : 'Creá tu cuenta'}</span>
          <h1 style={{ fontSize: 'clamp(1.8rem, 4vw, 2.6rem)', letterSpacing: '-0.04em', fontWeight: 800 }}>
            {isLogin ? <>Iniciá <em>sesión</em></> : <>Registrate <em>gratis</em></>}
          </h1>
          <p className="muted">
            {isLogin
              ? 'Accedé a tu espacio de aprendizaje y gestión de cursos.'
              : 'Creá una cuenta para explorar el catálogo y más.'}
          </p>
        </div>

        <form className="form" onSubmit={handleSubmit}>
          <label>
            Email
            <input
              type="email"
              name="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="tu@email.com"
              required
              autoComplete="email"
            />
          </label>

          <label>
            Contraseña
            <input
              type="password"
              name="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              required
              autoComplete={isLogin ? 'current-password' : 'new-password'}
              minLength={8}
            />
          </label>

          {!isLogin && (
            <>
              <label>
                Nombre
                <input
                  type="text"
                  name="first_name"
                  value={firstName}
                  onChange={(e) => setFirstName(e.target.value)}
                  placeholder="Tu nombre"
                  required
                  autoComplete="given-name"
                  maxLength={100}
                />
              </label>
              <label>
                Apellido
                <input
                  type="text"
                  name="last_name"
                  value={lastName}
                  onChange={(e) => setLastName(e.target.value)}
                  placeholder="Tu apellido"
                  required
                  autoComplete="family-name"
                  maxLength={100}
                />
              </label>
            </>
          )}

          {!isLogin && (
            <label>
              Rol
              <select
                value={role}
                onChange={(e) => setRole(e.target.value)}
                style={{
                  width: '100%',
                  background: 'var(--surface-2)',
                  border: '1px solid var(--border-2)',
                  borderRadius: 'var(--radius)',
                  padding: '0.85rem 1.1rem',
                  color: 'var(--text)',
                  outline: 'none',
                  appearance: 'none',
                  cursor: 'pointer',
                }}
              >
                <option value="student">Alumno</option>
                <option value="instructor">Instructor</option>
              </select>
            </label>
          )}

          {error && <div className="error">{error}</div>}

          <button className="primary" type="submit" disabled={loading} style={{ marginTop: '0.25rem' }}>
            {loading ? (isLogin ? 'Iniciando sesión...' : 'Creando cuenta...') : isLogin ? 'Iniciar sesión' : 'Crear cuenta'}
          </button>
        </form>

        <p className="muted" style={{ textAlign: 'center', marginTop: '0.5rem', fontSize: '0.9rem' }}>
          {isLogin ? (
            <>
              ¿No tenés cuenta? <Link href="/register" style={{ color: 'var(--accent)', fontWeight: 600 }}>Registrate</Link>
            </>
          ) : (
            <>
              ¿Ya tenés cuenta? <Link href="/login" style={{ color: 'var(--accent)', fontWeight: 600 }}>Iniciá sesión</Link>
            </>
          )}
        </p>
      </section>
    </div>
  );
}
