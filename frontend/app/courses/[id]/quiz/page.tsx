'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';

import { getSession, type Session } from '@/lib/auth';
import {
  downloadCertificatePdf,
  issueCertificate,
  listAttempts,
  listOptions,
  listQuestions,
  listQuizzes,
  submitAttempt,
  type Certificate,
  type Quiz,
  type QuizAttempt,
  type QuizOption,
  type QuizQuestion,
} from '@/lib/api';
import { runWithSession } from '@/lib/session-request';

export default function QuizPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [session, setSession] = useState<Session | null>(null);

  const [quizzes, setQuizzes] = useState<Quiz[]>([]);
  const [questions, setQuestions] = useState<QuizQuestion[]>([]);
  const [options, setOptions] = useState<Record<string, QuizOption[]>>({});
  const [answers, setAnswers] = useState<Record<string, string[]>>({});
  const [currentIndex, setCurrentIndex] = useState(0);
  const [direction, setDirection] = useState<'next' | 'prev'>('next');
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<QuizAttempt | null>(null);
  const [alreadyPassed, setAlreadyPassed] = useState(false);
  const [error, setError] = useState('');
  const [certificate, setCertificate] = useState<Certificate | null>(null);
  const [certLoading, setCertLoading] = useState(false);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setSession(getSession());
    setReady(true);
  }, []);

  useEffect(() => {
    if (!ready) return;
    if (!session) return;
    if (!id) return;
    void loadQuiz();
  }, [ready, session, id]);

  async function loadQuiz() {
    try {
      setLoading(true);
      const courseQuizzes = await listQuizzes(id);
      const active = courseQuizzes.filter((q) => q.is_active);
      setQuizzes(active);

      if (active.length === 0) return;

      const quiz = active[0];

      if (session) {
        const attempts = await runWithSession(session, (token) =>
          listAttempts(token, quiz.id)
        );
        if (attempts.some((a) => a.passed)) {
          setAlreadyPassed(true);
          const last = attempts.find((a) => a.passed);
          if (last) setResult(last);
          setLoading(false);
          return;
        }
      }

      const qs = await runWithSession(session, (token) =>
        listQuestions(token, quiz.id)
      );
      setQuestions(qs);

      const optsMap: Record<string, QuizOption[]> = {};
      for (const q of qs) {
        const opts = await runWithSession(session, (token) =>
          listOptions(token, q.id)
        );
        optsMap[q.id] = opts;
      }
      setOptions(optsMap);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al cargar el quiz');
    } finally {
      setLoading(false);
    }
  }

  function handleSelect(questionId: string, optionId: string) {
    if (submitting) return;
    setAnswers((prev) => ({ ...prev, [questionId]: [optionId] }));
  }

  function goNext() {
    if (currentIndex < questions.length - 1) {
      setDirection('next');
      setCurrentIndex((i) => i + 1);
    }
  }

  function goPrev() {
    if (currentIndex > 0) {
      setDirection('prev');
      setCurrentIndex((i) => i - 1);
    }
  }

  function answeredCount() {
    return Object.keys(answers).length;
  }

  async function handleSubmit() {
    if (!session || quizzes.length === 0) return;
    setSubmitting(true);
    setError('');
    try {
      const quiz = quizzes[0];
      const result = await runWithSession(session, (token) =>
        submitAttempt(token, quiz.id, answers)
      );
      setResult(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al enviar respuestas');
    } finally {
      setSubmitting(false);
    }
  }

  useEffect(() => {
    if (!result?.passed || certificate || certLoading) return;
    setCertLoading(true);
    runWithSession(session, (token) => issueCertificate(token, id))
      .then(setCertificate)
      .catch(() => {})
      .finally(() => setCertLoading(false));
  }, [result]);

  if (!session) return null;

  if (alreadyPassed) {
    return (
      <div className="content">
        <div className="quiz-page">
          <div className="quiz-result-card fade-in">
            <div className="quiz-result-icon">🎉</div>
            <h2>¡Ya aprobaste este curso!</h2>
            <p className="hero-subtitle">
              Completaste el quiz exitosamente con un puntaje de{' '}
              {result ? Math.round(result.score) : 100}%.
            </p>
            <div className="hero-actions" style={{ justifyContent: 'center', marginTop: '1.5rem' }}>
              {certificate && (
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
              )}
              {certLoading && <p className="muted">Generando certificado...</p>}
              <Link className="ghost" href={`/courses/${id}`}>
                Volver al curso
              </Link>
            </div>
          </div>
        </div>
      </div>
    );
  }

  if (result) {
    const passed = result.passed;
    return (
      <div className="content">
        <div className="quiz-page">
          <div className={`quiz-result-card fade-in ${passed ? 'is-passed' : 'is-failed'}`}>
            <div className="quiz-result-icon">{passed ? '🎉' : '💪'}</div>
            <h2>{passed ? '¡Felicitaciones!' : 'No esta vez'}</h2>
            <p className="hero-subtitle">
              {passed
                ? 'Completaste el curso exitosamente.'
                : 'No alcanzaste el puntaje mínimo. Podés intentar de nuevo.'}
            </p>

            <div className="quiz-result-stats">
              <div className="quiz-result-stat">
                <strong>{Math.round(result.score)}%</strong>
                <span className="mini-note">Puntaje</span>
              </div>
              <div className="quiz-result-stat">
                <span className="chip">{passed ? 'Aprobado' : 'Desaprobado'}</span>
              </div>
              <div className="quiz-result-stat">
                <strong>#{result.attempt_number}</strong>
                <span className="mini-note">Intento</span>
              </div>
            </div>

            {quizzes.map((quiz) => {
              const qs = questions;
              return qs.length > 0 ? (
                <div key={quiz.id} className="quiz-review" style={{ marginTop: '2rem', width: '100%' }}>
                  <h3 style={{ marginBottom: '1rem' }}>Revisión de respuestas</h3>
                  {qs.map((q, i) => {
                    const opts = options[q.id] || [];
                    const selected = answers[q.id] || [];
                    const correct = opts.find((o) => o.is_correct);
                    const isCorrect = selected.length > 0 && opts.filter((o) => selected.includes(o.id)).every((o) => o.is_correct);
                    return (
                      <div key={q.id} className="quiz-review-item" style={{ animationDelay: `${i * 0.05}s` }}>
                        <div className="quiz-review-header">
                          <span className="chip">{i + 1}</span>
                          <span className={`chip ${isCorrect ? 'chip-green' : ''}`}>
                            {isCorrect ? 'Correcta' : 'Incorrecta'}
                          </span>
                        </div>
                        <p style={{ margin: '0.5rem 0' }}>{q.question}</p>
                        <div className="quiz-review-options">
                          {opts.map((opt) => {
                            const isSelected = selected.includes(opt.id);
                            return (
                              <div
                                key={opt.id}
                                className={`quiz-review-option ${opt.is_correct ? 'is-correct' : ''} ${isSelected && !opt.is_correct ? 'is-wrong' : ''}`}
                              >
                                <span>{opt.is_correct ? '✅' : isSelected ? '❌' : '○'}</span>
                                <span>{opt.option_text}</span>
                              </div>
                            );
                          })}
                        </div>
                      </div>
                    );
                  })}
                </div>
              ) : null;
            })}

            <div className="hero-actions" style={{ justifyContent: 'center', marginTop: '1.5rem' }}>
              {passed && certificate && (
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
              )}
              {!passed && (
                <button className="primary" type="button" onClick={() => { setResult(null); setAnswers({}); setCurrentIndex(0); }}>
                  Intentar de nuevo
                </button>
              )}
              <Link className="ghost" href={`/courses/${id}`}>
                Volver al curso
              </Link>
            </div>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="content">
      <div className="quiz-page">
        <div className="quiz-header">
          <Link className="ghost" href={`/courses/${id}`} style={{ marginBottom: '1rem', display: 'inline-flex' }}>
            ← Volver al curso
          </Link>

          {loading ? (
            <p className="muted">Cargando quiz...</p>
          ) : quizzes.length === 0 ? (
            <>
              <h2>No hay quizzes disponibles</h2>
              <p className="hero-subtitle">Este curso no tiene quizzes configurados.</p>
            </>
          ) : questions.length === 0 ? (
            <>
              <h2>{quizzes[0]?.title || 'Quiz'}</h2>
              <p className="hero-subtitle">{quizzes[0]?.description || 'No hay preguntas cargadas.'}</p>
              <div className="meta" style={{ marginTop: '0.75rem' }}>
                <span className="chip">Mínimo: {quizzes[0]?.passing_score}%</span>
                <span className="chip">Intentos: {quizzes[0]?.attempts_allowed}</span>
              </div>
            </>
          ) : (
            <>
              <div className="quiz-meta">
                <h2>{quizzes[0]?.title}</h2>
                <div className="meta">
                  <span className="chip">{questions.length} preguntas</span>
                  <span className="chip">Mínimo: {quizzes[0]?.passing_score}%</span>
                  <span className="chip">Respondidas: {answeredCount()}/{questions.length}</span>
                </div>
              </div>

              <div className="quiz-progress-bar">
                <div
                  className="quiz-progress-fill"
                  style={{ width: `${((currentIndex + 1) / questions.length) * 100}%` }}
                />
              </div>

              <div className="quiz-progress-dots">
                {questions.map((_, i) => (
                  <button
                    key={i}
                    type="button"
                    className={`quiz-dot ${i === currentIndex ? 'is-active' : ''} ${answers[questions[i]?.id] ? 'is-answered' : ''}`}
                    onClick={() => {
                      setDirection(i > currentIndex ? 'next' : 'prev');
                      setCurrentIndex(i);
                    }}
                    aria-label={`Ir a pregunta ${i + 1}`}
                  />
                ))}
              </div>
            </>
          )}
        </div>

        {!loading && questions.length > 0 && (
          <div className="quiz-cards-container">
            <div
              key={questions[currentIndex]?.id}
              className={`quiz-card ${direction === 'next' ? 'slide-in-right' : 'slide-in-left'}`}
            >
              <div className="quiz-card-header">
                <span className="badge">Pregunta {currentIndex + 1} de {questions.length}</span>
                <span className="chip">{questions[currentIndex]?.points} pt(s)</span>
              </div>

              <h3 className="quiz-card-question">{questions[currentIndex]?.question}</h3>

              <div className="quiz-card-options">
                {(options[questions[currentIndex]?.id] || []).map((opt) => {
                  const isSelected = (answers[questions[currentIndex]?.id] || []).includes(opt.id);
                  return (
                    <button
                      key={opt.id}
                      type="button"
                      className={`quiz-option ${isSelected ? 'is-selected' : ''}`}
                      onClick={() => handleSelect(questions[currentIndex]?.id, opt.id)}
                    >
                      <span className="quiz-option-radio">{isSelected ? '●' : '○'}</span>
                      <span>{opt.option_text}</span>
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="quiz-nav">
              <button
                type="button"
                className="ghost"
                onClick={goPrev}
                disabled={currentIndex === 0}
              >
                ← Anterior
              </button>

              <span className="muted" style={{ fontSize: '0.875rem' }}>
                {currentIndex + 1} / {questions.length}
              </span>

              {currentIndex < questions.length - 1 ? (
                <button
                  type="button"
                  className="primary"
                  onClick={goNext}
                >
                  Siguiente →
                </button>
              ) : (
                <button
                  type="button"
                  className="primary"
                  onClick={handleSubmit}
                  disabled={submitting || answeredCount() !== questions.length}
                >
                  {submitting ? 'Enviando...' : 'Enviar respuestas'}
                </button>
              )}
            </div>
          </div>
        )}

        {error && <div className="error" style={{ marginTop: '1rem' }}>{error}</div>}
      </div>
    </div>
  );
}
