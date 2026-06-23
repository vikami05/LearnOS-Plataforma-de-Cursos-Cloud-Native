'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';

import { getSession, type Session } from '@/lib/auth';
import { listCourses, createCourse, deleteCourse, downloadCertificatePdf, listCertificates, type Certificate, type Course } from '@/lib/api';
import { runWithSession } from '@/lib/session-request';
import { coverForTitle } from '@/lib/covers';

export default function DashboardPage() {
  const router = useRouter();
  const [session, setSession] = useState<Session | null>(null);
  const [courses, setCourses] = useState<Course[]>([]);
  const [loading, setLoading] = useState(true);
  const [showCreate, setShowCreate] = useState(false);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState('');
  const [certificates, setCertificates] = useState<Certificate[]>([]);

  useEffect(() => {
    const s = getSession();
    if (!s) {
      router.replace('/login');
      return;
    }
    setSession(s);
    loadCourses();
    loadCertificates();
  }, []);

  async function loadCertificates() {
    const s = getSession();
    if (!s) return;
    try {
      const data = await runWithSession(s, (token) => listCertificates(token));
      setCertificates(data);
    } catch { /* silent */ }
  }

  async function handleDownload(id: string) {
    if (!session) return;
    try {
      const blob = await runWithSession(session, (t) => downloadCertificatePdf(t, id));
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `certificado_${id}.pdf`;
      a.click();
      URL.revokeObjectURL(url);
    } catch { /* silent */ }
  }

  async function loadCourses() {
    try {
      const data = await listCourses();
      setCourses(data);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!session || !title.trim()) return;
    setCreating(true);
    setError('');
    try {
      await runWithSession(session, (token) => createCourse(token, title.trim(), description.trim()));
      setTitle('');
      setDescription('');
      setShowCreate(false);
      await loadCourses();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al crear curso');
    } finally {
      setCreating(false);
    }
  }

  async function handleDelete(courseId: string) {
    if (!session || !confirm('¿Eliminar este curso?')) return;
    try {
      await runWithSession(session, (token) => deleteCourse(token, courseId));
      await loadCourses();
    } catch {
      // silent
    }
  }

  if (!session) return null;

  const canWrite = session.user.role === 'instructor' || session.user.role === 'admin';
  const managedCourses = courses.filter((course) => course.created_by === session.user.id).length;

  return (
    <div className="content">
      <header className="hero surface-soft">
        <div className="hero-grid home-hero-grid">
          <div className="hero-copy">
            <div className="hero-title">
              <span className="badge hero-badge">Dashboard</span>
              <h1>Gestionar cursos con una interfaz <em>limpia</em></h1>
              <p className="hero-subtitle">
                Armá nuevas cursadas, revisá el catálogo y abrí el editor premium para estructurar módulos, lecciones y materiales.
              </p>
            </div>

            <div className="meta">
              <span className="chip">{courses.length} cursos</span>
              <span className="chip chip-cyan">{managedCourses} tuyos</span>
              <span className="chip chip-green">Rol {session.user.role}</span>
            </div>

            <div className="hero-actions">
              <Link className="primary" href="/courses">Ver catálogo</Link>
              {canWrite && (
                <button className="ghost" type="button" onClick={() => setShowCreate(!showCreate)}>
                  {showCreate ? 'Cerrar creador' : 'Nuevo curso'}
                </button>
              )}
            </div>
          </div>

          <div className="hero-panel">
            {canWrite && showCreate ? (
              <form className="form" onSubmit={handleCreate}>
                <div className="panel-title">
                  <span className="badge">Crear curso</span>
                  <h3>Nuevo curso</h3>
                  <p className="muted">Arrancá con una base clara. Después lo abrís en el editor completo.</p>
                </div>
                <label>
                  Título
                  <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Nombre del curso" required />
                </label>
                <label>
                  Descripción
                  <textarea value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Descripción del curso" rows={4} />
                </label>
                {error && <div className="error">{error}</div>}
                <button className="primary" type="submit" disabled={creating}>
                  {creating ? 'Creando...' : 'Crear curso'}
                </button>
              </form>
            ) : (
              <div className="preview-grid">
                <div className="preview-card">
                  <strong>Inicio rápido</strong>
                  <p>Creá una cursada nueva desde este panel o abrí una ya existente para organizar su contenido.</p>
                </div>
                <div className="stats">
                  <div className="stat">
                    <strong>{courses.length}</strong>
                    <span className="muted">Cursos visibles</span>
                  </div>
                  <div className="stat">
                    <strong>{managedCourses}</strong>
                    <span className="muted">Cursos tuyos</span>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </header>

      <section className="panel section surface-soft">
        <div className="course-title">
          <h2>Mis cursos</h2>
        </div>

        {loading ? (
          <p className="muted">Cargando...</p>
        ) : courses.length === 0 ? (
          <p className="muted">No hay cursos disponibles.</p>
        ) : (
          <div className="course-grid" style={{ marginTop: '1rem' }}>
            {courses.map((course) => (
              <article className="card" key={course.id}>
                {coverForTitle(course.title) && (
                  <div className="course-cover">
                    <img src={coverForTitle(course.title)!} alt={course.title} />
                  </div>
                )}
                <div className="course-body">
                  <div className="course-footer">
                    <h3>{course.title}</h3>
                    <span className="chip chip-green">{course.created_by === session.user.id ? 'Tuyo' : 'Otro'}</span>
                  </div>
                  <p className="muted">{course.description || 'Sin descripción'}</p>
                  <div className="hero-actions" style={{ marginTop: '0.75rem' }}>
                    <Link className="ghost" href={`/courses/${course.id}`} style={{ fontSize: '0.85rem' }}>Ver</Link>
                    {canWrite && (course.created_by === session.user.id || session.user.role === 'admin') && (
                      <>
                        <Link className="ghost" href={`/courses/${course.id}/edit`} style={{ fontSize: '0.85rem' }}>Editar</Link>
                        <button className="ghost" type="button" onClick={() => handleDelete(course.id)} style={{ fontSize: '0.85rem', color: 'var(--danger)' }}>Eliminar</button>
                      </>
                    )}
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}
      </section>

      {certificates.length > 0 && (
        <section className="panel section surface-soft" style={{ marginTop: '1.5rem' }}>
          <div className="course-title">
            <h2>Mis certificados</h2>
          </div>
          <div className="course-grid" style={{ marginTop: '1rem' }}>
            {certificates.map((cert) => (
              <article className="card" key={cert.id}>
                <div className="course-body">
                  <div className="course-footer">
                    <h3>{cert.course_title || `Curso ${cert.course_id}`}</h3>
                    <span className="chip chip-green">Certificado</span>
                  </div>
                  <p className="muted">Emitido el {new Date(cert.issued_at).toLocaleDateString('es-AR')}</p>
                  <div className="hero-actions" style={{ marginTop: '0.75rem' }}>
                    <button className="primary" type="button" onClick={() => handleDownload(cert.course_id)} style={{ fontSize: '0.85rem' }}>
                      Descargar PDF
                    </button>
                  </div>
                </div>
              </article>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
