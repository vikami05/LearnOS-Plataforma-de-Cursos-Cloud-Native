'use client';

import Link from 'next/link';
import { useEffect, useMemo, useState } from 'react';
import { useParams } from 'next/navigation';

import { getSession, type Session } from '@/lib/auth';
import {
  completeLesson,
  downloadCertificatePdf,
  issueCertificate,
  listAttempts,
  listCompletions,
  listCourses,
  listLessons,
  listMaterials,
  listModules,
  listQuizzes,
  type Certificate,
  type Course,
  type Lesson,
  type Material,
  type Module,
  type Quiz,
} from '@/lib/api';
import { runWithSession } from '@/lib/session-request';

type FlatLesson = {
  module: Module;
  lesson: Lesson;
};

function iconForMaterial(type: string) {
  switch (type) {
    case 'pdf':
      return '📄';
    case 'image':
      return '🖼️';
    case 'youtube':
      return '🎬';
    default:
      return '🔗';
  }
}

function labelForMaterial(type: string) {
  switch (type) {
    case 'pdf':
      return 'PDF';
    case 'image':
      return 'Imagen';
    case 'youtube':
      return 'YouTube';
    default:
      return 'Link';
  }
}

function safeError(error: unknown) {
  return error instanceof Error ? error.message : 'No se pudo cargar el curso';
}

export default function CourseDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [session, setSession] = useState<Session | null>(null);
  const [course, setCourse] = useState<Course | null>(null);
  const [modules, setModules] = useState<Module[]>([]);
  const [lessons, setLessons] = useState<Record<string, Lesson[]>>({});
  const [materials, setMaterials] = useState<Record<string, Material[]>>({});
  const [completedLessonIds, setCompletedLessonIds] = useState<Set<string>>(new Set());
  const [selectedModuleId, setSelectedModuleId] = useState<string | null>(null);
  const [selectedLessonId, setSelectedLessonId] = useState<string | null>(null);
  const [expandedModuleId, setExpandedModuleId] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [busyLessonId, setBusyLessonId] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const [quizzes, setQuizzes] = useState<Quiz[]>([]);
  const [courseCompleted, setCourseCompleted] = useState(false);
  const [certificate, setCertificate] = useState<Certificate | null>(null);
  const [certLoading, setCertLoading] = useState(false);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setSession(getSession());
    setReady(true);
  }, []);

  useEffect(() => {
    if (!ready) return;
    if (!id) return;
    void loadCourse();
  }, [id, session, ready]);

  useEffect(() => {
    if (!courseCompleted || !session || certificate || certLoading) return;
    setCertLoading(true);
    runWithSession(session, (token) => issueCertificate(token, id))
      .then(setCertificate)
      .catch(() => {})
      .finally(() => setCertLoading(false));
  }, [courseCompleted]);

  const flatLessons = useMemo<FlatLesson[]>(() => {
    return modules.flatMap((module) => (lessons[module.id] || []).map((lesson) => ({ module, lesson })));
  }, [modules, lessons]);

  const totalLessons = flatLessons.length;
  const completedLessons = flatLessons.filter(({ lesson }) => completedLessonIds.has(lesson.id)).length;
  const completedModules = modules.filter((module) => {
    const moduleLessons = lessons[module.id] || [];
    return moduleLessons.length > 0 && moduleLessons.every((lesson) => completedLessonIds.has(lesson.id));
  }).length;
  const progressPercent = totalLessons > 0 ? Math.round((completedLessons / totalLessons) * 100) : 0;
  const quizUnlocked = totalLessons > 0 && completedLessons === totalLessons;

  const selectedModule = modules.find((module) => module.id === selectedModuleId) ?? null;
  const selectedLesson = selectedModule ? (lessons[selectedModule.id] || []).find((lesson) => lesson.id === selectedLessonId) ?? null : null;
  const selectedLessonMaterials = selectedLesson ? materials[selectedLesson.id] || [] : [];

  const nextLesson = useMemo(() => {
    if (!selectedLesson) return null;
    const index = flatLessons.findIndex(({ lesson }) => lesson.id === selectedLesson.id);
    return index >= 0 ? flatLessons[index + 1] ?? null : null;
  }, [flatLessons, selectedLesson]);

  const canWrite = !!session && (session.user.role === 'instructor' || session.user.role === 'admin');

  async function loadCourse() {
    try {
      setLoading(true);
      setError('');
      setMessage('');

      const [courseList, moduleList] = await Promise.all([listCourses(), listModules(id)]);
      const currentCourse = courseList.find((item) => item.id === id) ?? null;
      setCourse(currentCourse);
      setModules(moduleList);

      if (session?.user?.id) {
        try {
          const completions = await runWithSession(session, (token) => listCompletions(token, id));
          setCompletedLessonIds(new Set(completions.map((c) => c.lesson_id)));
        } catch {
          setCompletedLessonIds(new Set());
        }
      } else {
        setCompletedLessonIds(new Set());
      }

      const lessonEntries = await Promise.all(
        moduleList.map(async (module) => [module.id, await listLessons(module.id)] as const),
      );

      const nextLessons: Record<string, Lesson[]> = {};
      let firstModuleId: string | null = null;
      let firstLessonId: string | null = null;

      lessonEntries.forEach(([moduleId, moduleLessons]) => {
        nextLessons[moduleId] = moduleLessons;
        if (!firstModuleId && moduleLessons.length > 0) {
          firstModuleId = moduleId;
          firstLessonId = moduleLessons[0].id;
        }
      });

      setLessons(nextLessons);
      setSelectedModuleId(firstModuleId ?? moduleList[0]?.id ?? null);
      setExpandedModuleId(firstModuleId ?? moduleList[0]?.id ?? null);
      setSelectedLessonId(firstLessonId);

      try {
        const courseQuizzes = await listQuizzes(id);
        setQuizzes(courseQuizzes.filter((q) => q.is_active));
        if (session?.user?.id) {
          for (const q of courseQuizzes) {
            const attempts = await runWithSession(session, (token) => listAttempts(token, q.id));
            if (attempts.some((a) => a.passed)) {
              setCourseCompleted(true);
              break;
            }
          }
        }
      } catch {
        // silent
      }

      if (firstLessonId) {
        await loadMaterials(firstLessonId, true);
      }
    } catch (err) {
      setError(safeError(err));
    } finally {
      setLoading(false);
    }
  }

  async function loadMaterials(lessonId: string, force = false) {
    if (!force && materials[lessonId]) return;
    try {
      const data = await listMaterials(lessonId);
      setMaterials((prev) => ({ ...prev, [lessonId]: data }));
    } catch {
      // silent
    }
  }

  async function selectModule(moduleId: string) {
    setExpandedModuleId(moduleId);
    setSelectedModuleId(moduleId);
    const moduleLessons = lessons[moduleId] || [];
    if (moduleLessons[0]) {
      setSelectedLessonId(moduleLessons[0].id);
      await loadMaterials(moduleLessons[0].id);
    } else {
      setSelectedLessonId(null);
    }
  }

  async function selectLesson(moduleId: string, lessonId: string) {
    setSelectedModuleId(moduleId);
    setExpandedModuleId(moduleId);
    setSelectedLessonId(lessonId);
    await loadMaterials(lessonId);
  }

  async function markAsCompleted() {
    if (!session || !selectedLesson) return;
    setBusyLessonId(selectedLesson.id);
    setError('');
    setMessage('');

    try {
      await runWithSession(session, (token) => completeLesson(token, id, selectedLesson.id));
      setCompletedLessonIds((prev) => {
        const next = new Set(prev);
        next.add(selectedLesson.id);
        return next;
      });
      setMessage('Lección marcada como vista.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusyLessonId(null);
    }
  }

  return (
    <div className="content">
      <header className="hero surface-soft">
        <div className="hero-grid course-hero-grid">
          <div className="hero-copy">
            <div className="hero-title">
              <span className="badge hero-badge">Curso</span>
              <h1>{course?.title || 'Contenido del curso'}</h1>
              <p className="hero-subtitle">
                {course?.description || 'Explorá la cursada por módulos, lecciones y materiales con una navegación más clara y abierta.'}
              </p>
            </div>

            <div className="meta">
              <span className="chip chip-cyan">{modules.length} módulos</span>
              <span className="chip chip-green">{totalLessons} lecciones</span>
              <span className="chip">{progressPercent}% progreso</span>
              {quizUnlocked ? <span className="chip chip-green">Quiz desbloqueado</span> : <span className="chip">Quiz bloqueado</span>}
            </div>

            <div className="hero-actions">
              <Link className="ghost" href="/courses">← Volver al catálogo</Link>
              {canWrite && <Link className="ghost" href={`/courses/${id}/edit`}>Editar curso</Link>}
              {canWrite && <Link className="ghost" href={`/courses/${id}/progress`}>Progreso</Link>}
            </div>
          </div>

          <div className="hero-panel">
            <div className="progress-metrics">
              <div className="progress-track" aria-hidden="true">
                <div className="progress-fill" style={{ width: `${progressPercent}%` }} />
              </div>

              <div className="progress-metric">
                <div>
                  <strong>{completedLessons}/{totalLessons || 0}</strong>
                  <div className="mini-note">Lecciones completadas</div>
                </div>
                <span className="chip">{progressPercent}%</span>
              </div>

              <div className="progress-metric">
                <div>
                  <strong>{completedModules}/{modules.length || 0}</strong>
                  <div className="mini-note">Módulos completos</div>
                </div>
                <span className="chip chip-cyan">Estado</span>
              </div>
            </div>

            <div className={`quiz-callout ${quizUnlocked ? '' : 'is-locked'}`}>
              <div className="panel-title">
                <span className="badge">Próximo paso</span>
                <h3>{quizUnlocked ? 'Quiz listo para desbloquear' : 'Quiz bloqueado'}</h3>
                <p className="muted">
                  {quizUnlocked
                    ? 'Ya completaste toda la cursada visible. El siguiente paso será el quiz.'
                    : `Te faltan ${Math.max(totalLessons - completedLessons, 0)} lecciones para habilitar el quiz.`}
                </p>
              </div>
              {quizUnlocked && quizzes.length > 0 ? (
                <Link className="primary" href={`/courses/${id}/quiz`}>Ir al quiz</Link>
              ) : (
                <button className="primary" type="button" disabled>
                  {quizUnlocked ? 'Sin quizzes' : 'Completar curso primero'}
                </button>
              )}
            </div>
          </div>
        </div>
      </header>

      {!session ? (
        <section className="panel section surface-soft" style={{ textAlign: 'center', padding: '3rem 2rem' }}>
          <div style={{ fontSize: '3rem', marginBottom: '0.5rem' }}>🔒</div>
          <h2>¿Querés comenzar este curso?</h2>
          <p className="hero-subtitle" style={{ maxWidth: 480, margin: '0.5rem auto 0' }}>
            Para acceder al contenido completo y guardar tu progreso, necesitás registrarte o iniciar sesión.
          </p>
          <div className="hero-actions" style={{ justifyContent: 'center', marginTop: '1.5rem' }}>
            <Link className="primary" href="/register">Crear cuenta gratis</Link>
            <Link className="ghost" href="/login">Ya tengo cuenta</Link>
          </div>
        </section>
      ) : loading ? (
        <p className="muted">Cargando contenido...</p>
      ) : modules.length === 0 ? (
        <section className="panel section surface-soft" style={{ textAlign: 'center' }}>
          <h2>Este curso no tiene módulos todavía</h2>
          <p className="muted" style={{ marginTop: '0.5rem' }}>El instructor está preparando el contenido.</p>
        </section>
      ) : (
        <div className="course-detail-layout">
          <aside className="course-detail-sidebar">
            <section className="panel course-outline">
              <div className="panel-title">
                <span className="badge">Ruta de estudio</span>
                <h3>Módulos y lecciones</h3>
                <p className="muted">La jerarquía completa del curso en un recorrido legible.</p>
              </div>

              <div className="stack">
                {modules.map((module) => {
                  const moduleLessons = lessons[module.id] || [];
                  const completedInModule = moduleLessons.filter((lesson) => completedLessonIds.has(lesson.id)).length;
                  const moduleCompleted = moduleLessons.length > 0 && completedInModule === moduleLessons.length;
                  const isActive = expandedModuleId === module.id;

                  return (
                    <article key={module.id} className={`module-card ${isActive ? 'is-active' : ''}`}>
                      <button type="button" className="module-card-header" onClick={() => void selectModule(module.id)}>
                        <div>
                          <h3>{module.title}</h3>
                          {module.description && <p>{module.description}</p>}
                        </div>
                        <span className={`chip ${moduleCompleted ? 'chip-green' : ''}`}>{moduleCompleted ? 'Completo' : module.is_published ? 'Publicado' : 'Borrador'}</span>
                      </button>

                      <div className="module-meta">
                        <span className="chip chip-cyan">{moduleLessons.length} lecciones</span>
                        <span className="chip">{completedInModule}/{moduleLessons.length || 0}</span>
                      </div>

                      {isActive && (
                        <div className="lesson-list">
                          {moduleLessons.length === 0 ? (
                            <div className="empty-state">Este módulo todavía no tiene lecciones.</div>
                          ) : (
                            moduleLessons.map((lesson) => {
                              const isCompleted = completedLessonIds.has(lesson.id);
                              const isSelected = selectedLessonId === lesson.id;

                              return (
                                <button
                                  key={lesson.id}
                                  type="button"
                                  className={`lesson-row ${isSelected ? 'is-active' : ''} ${isCompleted ? 'is-completed' : ''}`}
                                  onClick={() => void selectLesson(module.id, lesson.id)}
                                >
                                  <div className="lesson-row-top">
                                    <strong>{lesson.title}</strong>
                                    <span className="chip" style={{ fontSize: '0.75rem' }}>{isCompleted ? 'Vista' : lesson.is_required ? 'Obligatoria' : 'Opcional'}</span>
                                  </div>
                                  <small>{lesson.description || 'Sin descripción'}</small>
                                </button>
                              );
                            })
                          )}
                        </div>
                      )}
                    </article>
                  );
                })}
              </div>
            </section>
          </aside>

          <main className="course-workspace">
            {message && <div className="success">{message}</div>}
            {error && <div className="error">{error}</div>}

            <section className="panel content-card">
              <div className="content-card-header">
                <div className="panel-title">
                  <span className="badge">Lección actual</span>
                  <h2>{selectedLesson?.title || 'Elegí una lección'}</h2>
                  <div className="content-breadcrumb">
                    {selectedModule && <span className="chip chip-cyan">{selectedModule.title}</span>}
                    {selectedLesson && <span className="chip">{selectedLesson.is_required ? 'Obligatoria' : 'Opcional'}</span>}
                    {selectedLesson && <span className="chip">{selectedLessonMaterials.length} materiales</span>}
                  </div>
                </div>

                {selectedLesson && (
                  <div className="hero-actions">
                    {session ? (
                      <button className="primary" type="button" onClick={markAsCompleted} disabled={busyLessonId === selectedLesson.id || completedLessonIds.has(selectedLesson.id)}>
                        {completedLessonIds.has(selectedLesson.id) ? 'Lección vista' : busyLessonId === selectedLesson.id ? 'Marcando...' : 'Marcar como vista'}
                      </button>
                    ) : (
                      <Link className="primary" href="/login">Iniciá sesión para guardar progreso</Link>
                    )}
                  </div>
                )}
              </div>

              {!selectedLesson ? (
                <div className="empty-state">Seleccioná una lección para ver el contenido, los materiales y el avance.</div>
              ) : (
                <article className="content-article">
                  {selectedLesson.description && <p>{selectedLesson.description}</p>}
                  {selectedLesson.content && <div className="content-copy">{selectedLesson.content}</div>}

                  <div className="divider" />

                  <div className="panel-title">
                    <h3>Materiales</h3>
                    <p className="muted">Cada recurso debería sentirse como una pieza clara, no como una lista comprimida.</p>
                  </div>

                  {selectedLessonMaterials.length === 0 ? (
                    <div className="empty-state">Todavía no hay materiales en esta lección.</div>
                  ) : (
                    <div className="material-grid">
                      {selectedLessonMaterials.map((material) => (
                        <article key={material.id} className="material-card">
                          <div className="course-footer">
                            <div>
                              <strong>{material.title}</strong>
                              <div className="mini-note">{labelForMaterial(material.material_type)}</div>
                            </div>
                            <span className="chip">{iconForMaterial(material.material_type)}</span>
                          </div>
                          {material.description && <p>{material.description}</p>}
                          {material.url && (
                            <a href={material.url} target="_blank" rel="noopener noreferrer" className="ghost" style={{ width: 'fit-content' }}>
                              Abrir recurso
                            </a>
                          )}
                        </article>
                      ))}
                    </div>
                  )}

                  {nextLesson && (
                    <div className="preview-card">
                      <strong>Siguiente paso</strong>
                      <p>Al terminar esta lección, avanzás a <em>{nextLesson.lesson.title}</em>.</p>
                    </div>
                  )}
                </article>
              )}
            </section>

            <section id="quiz-preview" className={`panel ${quizUnlocked ? '' : 'is-locked'}`}>
              <div className="panel-title">
                <span className="badge">Quiz</span>
                <h3>{courseCompleted ? '¡Curso completado!' : quizUnlocked ? 'Evaluación del curso' : 'Test bloqueado hasta completar la cursada'}</h3>
                <p className="muted">
                  {courseCompleted
                    ? 'Ya aprobaste el quiz. Felicitaciones.'
                    : quizUnlocked
                    ? 'Completaste todas las lecciones. Ahora podés rendir el quiz.'
                    : `Te faltan ${Math.max(totalLessons - completedLessons, 0)} lecciones para habilitar el quiz.`}
                </p>
              </div>

              {courseCompleted ? (
                <div className="panel surface-soft" style={{ textAlign: 'center', padding: '2rem' }}>
                  <div style={{ fontSize: '3rem', marginBottom: '0.5rem' }}>🎉</div>
                  <h2>¡Felicitaciones!</h2>
                  <p className="hero-subtitle">Completaste el curso exitosamente.</p>
                  <div className="meta" style={{ justifyContent: 'center', marginTop: '1rem' }}>
                    <span className="chip chip-green">Curso completado</span>
                  </div>
                  {certificate && (
                    <div className="hero-actions" style={{ justifyContent: 'center', marginTop: '1rem' }}>
                      <button className="primary" type="button" onClick={async () => {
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
                      }}>
                        Descargar certificado
                      </button>
                    </div>
                  )}
                  {certLoading && <p className="muted" style={{ marginTop: '0.75rem' }}>Generando certificado...</p>}
                </div>
              ) : quizUnlocked && quizzes.length > 0 ? (
                <div className="hero-actions">
                  <Link className="primary" href={`/courses/${id}/quiz`}>Comenzar quiz</Link>
                  <span className="chip">{completedLessons}/{totalLessons || 0} completadas</span>
                </div>
              ) : (
                <div className="hero-actions">
                  <button className="primary" type="button" disabled>
                    {quizzes.length === 0 ? 'Sin quizzes' : 'Comenzar quiz'}
                  </button>
                  <span className="chip">{completedLessons}/{totalLessons || 0} completadas</span>
                </div>
              )}
            </section>
          </main>

          <aside className="course-detail-rail">
            <section className="panel course-progress-panel">
              <div className="panel-title">
                <span className="badge">Progreso</span>
                <h3>Tu avance</h3>
              </div>

              <div className="progress-track" aria-hidden="true">
                <div className="progress-fill" style={{ width: `${progressPercent}%` }} />
              </div>

              <div className="progress-metrics">
                <div className="progress-metric">
                  <div>
                    <strong>{progressPercent}%</strong>
                    <div className="mini-note">Progreso general</div>
                  </div>
                  <span className="chip chip-green">{quizUnlocked ? 'Listo' : 'En curso'}</span>
                </div>
                <div className="progress-metric">
                  <div>
                    <strong>{completedLessons}</strong>
                    <div className="mini-note">Lecciones vistas</div>
                  </div>
                  <span className="chip">de {totalLessons || 0}</span>
                </div>
                <div className="progress-metric">
                  <div>
                    <strong>{completedModules}</strong>
                    <div className="mini-note">Módulos completos</div>
                  </div>
                  <span className="chip chip-cyan">de {modules.length || 0}</span>
                </div>
              </div>
            </section>

            <section className="panel course-quiz-panel">
              <div className="panel-title">
                <span className="badge">Checklist</span>
                <h3>Para desbloquear el test</h3>
              </div>

              <div className="checklist">
                <div className="check-item">
                  <span className={`check-dot ${completedLessons >= 1 ? '' : ''}`} />
                  <div>
                    <strong>Completar módulos</strong>
                    <p className="mini-note">{quizUnlocked ? 'Todo el contenido quedó marcado como visto.' : 'Faltan lecciones por completar.'}</p>
                  </div>
                </div>
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Revisar materiales</strong>
                    <p className="mini-note">Abrí cada recurso antes de pasar al test.</p>
                  </div>
                </div>
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Preparar quiz</strong>
                    <p className="mini-note">Completá todas las lecciones para rendir la evaluación.</p>
                  </div>
                </div>
              </div>

              <div className="divider" />

              {courseCompleted ? (
                <div className="preview-card" style={{ textAlign: 'center' }}>
                  <strong>✅ Curso completado</strong>
                  <p>Felicitaciones, aprobaste el quiz.</p>
                </div>
              ) : quizUnlocked && quizzes.length > 0 ? (
                <Link className="primary" href={`/courses/${id}/quiz`} style={{ display: 'flex', justifyContent: 'center', marginTop: '0.75rem' }}>
                  Ir al quiz
                </Link>
              ) : (
                <div className="preview-card">
                  <strong>{quizUnlocked ? 'Quiz habilitado' : 'Quiz pendiente'}</strong>
                  <p>
                    {quizUnlocked
                      ? 'Ya podés avanzar al bloque de evaluación.'
                      : `Te faltan ${Math.max(totalLessons - completedLessons, 0)} lecciones para habilitarlo.`}
                  </p>
                </div>
              )}
            </section>
          </aside>
        </div>
      )}
    </div>
  );
}
