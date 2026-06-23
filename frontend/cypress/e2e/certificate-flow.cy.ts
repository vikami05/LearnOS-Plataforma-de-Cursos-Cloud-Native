const PASSWORD = 'TestPass123!';

function uid(): string {
  return Date.now().toString(36) + Math.random().toString(36).slice(2, 6);
}

describe('Flujo completo: registro, cursada, quiz y certificado', () => {
  const email = `cert-test-${uid()}@test.com`;
  let courseId: string;

  it('Flujo E2E completo', () => {
    // ── 1. Registro vía UI ──
    cy.register(email, PASSWORD, 'Test', 'Alumno', 'student');
    cy.url().should('include', '/dashboard');
    cy.contains('Dashboard').should('be.visible');

    // ── 2. Buscar curso Python ──
    cy.visit('/courses');
    cy.contains('Cursos').should('be.visible');
    cy.contains('Curso de Python', { timeout: 10000 }).should('be.visible');

    cy.contains('Curso de Python')
      .should('be.visible')
      .then(($el: JQuery<HTMLElement>) => {
        const $a = $el.closest('a');
        courseId = $a.attr('href')!.split('/courses/')[1];
        cy.log('courseId:', courseId);
        cy.wrap($a).click();
      });

    cy.url().should('match', /\/courses\//);

    // ── 3. Completar lecciones vía API ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;

        return cy
          .request({ method: 'GET', url: `/api/v1/courses/${courseId}/modules` })
          .then((modResp) => {
            const modules = modResp.body as { id: string }[];
            const lessonIds: string[] = [];
            // fetch lessons sequentially to avoid Cypress.Promise.all issues
            const fetchNextLesson = (idx: number): Cypress.Chainable => {
              if (idx >= modules.length) return cy.then(() => lessonIds);
              return cy
                .request({ method: 'GET', url: `/api/v1/modules/${modules[idx].id}/lessons` })
                .then((lessonsResp) => {
                  const lessons = lessonsResp.body as { id: string }[];
                  lessons.forEach((l) => lessonIds.push(l.id));
                  return fetchNextLesson(idx + 1);
                });
            };
            return fetchNextLesson(0);
          })
          .then((lessonIds: string[]) => {
            expect(lessonIds.length).to.be.greaterThan(0);
            const completeNext = (idx: number): Cypress.Chainable => {
              if (idx >= lessonIds.length) return cy.then(() => {});
              return cy
                .request({
                  method: 'POST',
                  url: `/api/v1/progress/${courseId}/lessons/${lessonIds[idx]}/complete`,
                  headers: { Authorization: `Bearer ${token}` },
                })
                .then(() => completeNext(idx + 1));
            };
            return completeNext(0);
          });
      });

    // ── 4. Verificar progreso 100% vía API ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;

        return cy
          .request({
            method: 'GET',
            url: `/api/v1/progress/${courseId}`,
            headers: { Authorization: `Bearer ${token}` },
          })
          .then((progResp) => {
            const prog = progResp.body as { progress_percent: number; is_completed: boolean };
            expect(prog.progress_percent).to.eq(100);
            expect(prog.is_completed).to.be.true;
          });
      });

    // ── 4b. Verificar en UI ──
    cy.then(() => { cy.visit(`/courses/${courseId}`); });
    cy.contains('Curso de Python', { timeout: 15000 }).should('be.visible');

    // ── 5. Responder quiz vía API ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;
        let quizId: string;

        return cy
          .request({ method: 'GET', url: `/api/v1/courses/${courseId}/quizzes` })
          .then((quizResp) => {
            const quizzes = quizResp.body as { id: string; is_active: boolean }[];
            const activeQuiz = quizzes.find((q) => q.is_active);
            expect(activeQuiz).to.not.be.undefined;
            quizId = activeQuiz!.id;

            return cy.request({
              method: 'GET',
              url: `/api/v1/quizzes/${quizId}/questions`,
              headers: { Authorization: `Bearer ${token}` },
            });
          })
          .then((qResp) => {
            const questions = qResp.body as { id: string }[];
            expect(questions.length).to.be.greaterThan(0);

            // fetch options sequentially
            const answers: Record<string, string[]> = {};
            const fetchNextOpt = (idx: number): Cypress.Chainable => {
              if (idx >= questions.length) {
                return cy
                  .request({
                    method: 'POST',
                    url: `/api/v1/quizzes/${quizId}/attempts`,
                    headers: { Authorization: `Bearer ${token}` },
                    body: { answers },
                  });
              }
              return cy
                .request({
                  method: 'GET',
                  url: `/api/v1/questions/${questions[idx].id}/options`,
                  headers: { Authorization: `Bearer ${token}` },
                })
                .then((optResp) => {
                  const opts = optResp.body as { id: string; is_correct: boolean }[];
                  const correctOpt = opts.find((o) => o.is_correct);
                  if (correctOpt) {
                    answers[questions[idx].id] = [correctOpt.id];
                  }
                  return fetchNextOpt(idx + 1);
                });
            };
            return fetchNextOpt(0);
          })
          .then((attemptResp) => {
            expect(attemptResp.status).to.eq(201);
            expect(attemptResp.body).to.have.property('passed', true);
          });
      });

    // ── 6. Verificar completado (quiz pasado) vía API ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;

        return cy
          .request({
            method: 'GET',
            url: `/api/v1/courses/${courseId}/quizzes`,
          })
          .then((quizResp) => {
            const quizzes = quizResp.body as { id: string }[];
            expect(quizzes.length).to.be.greaterThan(0);
            const quizId = quizzes[0].id;

            return cy.request({
              method: 'GET',
              url: `/api/v1/quizzes/${quizId}/attempts`,
              headers: { Authorization: `Bearer ${token}` },
            });
          })
          .then((attemptsResp) => {
            const attempts = attemptsResp.body as { passed: boolean }[];
            expect(attempts.some((a) => a.passed)).to.be.true;
          });
      });

    // ── 7. Emitir certificado ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;

        return cy
          .request({
            method: 'POST',
            url: `/api/v1/certificates/courses/${courseId}`,
            headers: { Authorization: `Bearer ${token}` },
          })
          .then((certResp) => {
            expect(certResp.status).to.eq(201);
            expect(certResp.body).to.have.property('id');
            expect(certResp.body).to.have.property('certificate_url');
            expect(certResp.body).to.have.property('user_id');
            expect(certResp.body).to.have.property('course_title');
          });
      });

    // ── 8. Verificar listado ──
    cy.window()
      .its('localStorage')
      .invoke('getItem', 'auth_session')
      .then((raw: string | null) => {
        if (!raw) throw new Error('no session');
        const session = JSON.parse(raw);
        const token = session.accessToken;

        return cy
          .request({
            method: 'GET',
            url: '/api/v1/certificates',
            headers: { Authorization: `Bearer ${token}` },
          })
          .then((listResp) => {
            expect(listResp.status).to.eq(200);
            const certs = listResp.body as { course_id: string }[];
            expect(certs.some((c) => c.course_id === courseId)).to.be.true;
          });
      });
  });
});
