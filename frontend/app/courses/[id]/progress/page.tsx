'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';

import { getSession } from '@/lib/auth';
import {
  getUser,
  listAllProgress,
  listCourses,
  listLessons,
  listModules,
  type Course,
  type CourseStudentProgress,
  type UserDetail,
} from '@/lib/api';
import { runWithSession } from '@/lib/session-request';

function safeError(error: unknown) {
  return error instanceof Error ? error.message : 'Error al cargar progreso';
}

export default function CourseProgressPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const session = getSession();

  const [course, setCourse] = useState<Course | null>(null);
  const [students, setStudents] = useState<CourseStudentProgress[]>([]);
  const [userNames, setUserNames] = useState<Record<string, UserDetail>>({});
  const [totalLessons, setTotalLessons] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!session) {
      router.replace('/login');
      return;
    }
    if (session.user.role !== 'instructor' && session.user.role !== 'admin') {
      router.replace('/courses');
      return;
    }
    if (!id) return;
    void loadData();
  }, [id]);

  async function loadData() {
    try {
      setLoading(true);
      setError('');

      const [courseList, moduleList, studentProgress] = await Promise.all([
        listCourses(),
        listModules(id),
        runWithSession(session!, (token) => listAllProgress(token, id)),
      ]);

      const currentCourse = courseList.find((item) => item.id === id) ?? null;
      setCourse(currentCourse);
      setStudents(studentProgress);

      const lessonEntries = await Promise.all(
        moduleList.map(async (module) => listLessons(module.id)),
      );
      setTotalLessons(lessonEntries.reduce((sum, lessons) => sum + lessons.length, 0));

      const names: Record<string, UserDetail> = {};
      await Promise.all(
        studentProgress.map(async (s) => {
          try {
            const { user } = await runWithSession(session!, (token) => getUser(token, s.user_id));
            names[s.user_id] = user;
          } catch {
            names[s.user_id] = { id: s.user_id, email: '', role: '', first_name: s.user_id.slice(0, 8), last_name: '' };
          }
        }),
      );
      setUserNames(names);
    } catch (err) {
      setError(safeError(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="content">
      <header className="hero surface-soft">
        <div className="hero-grid">
          <div className="hero-copy">
            <div className="hero-title">
              <span className="badge hero-badge">Progreso</span>
              <h1>{course?.title || 'Progreso de alumnos'}</h1>
              <p className="hero-subtitle">
                {course?.description || 'Visualización del progreso de cada alumno en el curso.'}
              </p>
            </div>

            <div className="meta">
              <span className="chip chip-cyan">{students.length} alumnos</span>
              <span className="chip chip-green">{totalLessons} lecciones</span>
            </div>

            <div className="hero-actions">
              <Link className="ghost" href={`/courses/${id}`}>← Volver al curso</Link>
              <Link className="ghost" href={`/courses/${id}/edit`}>Editar curso</Link>
            </div>
          </div>
        </div>
      </header>

      {loading ? (
        <p className="muted">Cargando progreso...</p>
      ) : error ? (
        <div className="error">{error}</div>
      ) : students.length === 0 ? (
        <section className="panel section surface-soft" style={{ textAlign: 'center' }}>
          <h2>Todavía no hay alumnos cursando</h2>
          <p className="muted" style={{ marginTop: '0.5rem' }}>El progreso aparecerá cuando los alumnos comiencen a cursar.</p>
        </section>
      ) : (
        <section className="panel">
          <div className="panel-title">
            <h3>Alumnos inscriptos</h3>
            <p className="muted">Progreso general y lecciones completadas por alumno.</p>
          </div>

          <div className="table-wrapper" style={{ overflowX: 'auto' }}>
            <table className="progress-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border)' }}>
                  <th style={{ textAlign: 'left', padding: '0.75rem 0.5rem' }}>Usuario</th>
                  <th style={{ textAlign: 'left', padding: '0.75rem 0.5rem' }}>Progreso</th>
                  <th style={{ textAlign: 'left', padding: '0.75rem 0.5rem' }}>Lecciones</th>
                  <th style={{ textAlign: 'left', padding: '0.75rem 0.5rem' }}>Estado</th>
                  <th style={{ textAlign: 'left', padding: '0.75rem 0.5rem' }}>Última actividad</th>
                </tr>
              </thead>
              <tbody>
                  {students.map((student) => {
                  const pct = Math.round(student.progress_percent);
                  const user = userNames[student.user_id];
                  const displayName = user
                    ? [user.first_name, user.last_name].filter(Boolean).join(' ') || user.email
                    : student.user_id.slice(0, 8);
                  return (
                    <tr key={student.user_id} style={{ borderBottom: '1px solid var(--border)' }}>
                      <td style={{ padding: '0.75rem 0.5rem' }}>
                        <span style={{ fontWeight: 500 }}>{displayName}</span>
                      </td>
                      <td style={{ padding: '0.75rem 0.5rem' }}>
                        <div className="progress-track" style={{ width: '120px', height: '6px' }}>
                          <div className="progress-fill" style={{ width: `${pct}%` }} />
                        </div>
                      </td>
                      <td style={{ padding: '0.75rem 0.5rem' }}>
                        <span className="chip">{student.completed_lessons}/{totalLessons || 0}</span>
                      </td>
                      <td style={{ padding: '0.75rem 0.5rem' }}>
                        <span className={`chip ${student.is_completed ? 'chip-green' : ''}`}>
                          {student.is_completed ? 'Completo' : 'En curso'}
                        </span>
                      </td>
                      <td style={{ padding: '0.75rem 0.5rem' }}>
                        <span className="chip">{new Date(student.last_activity).toLocaleDateString()}</span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </div>
  );
}
