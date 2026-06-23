describe('API: Health checks', () => {
  it('API Gateway responde health check', () => {
    cy.request({
      url: 'http://localhost:8080/healthz',
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(200);
    });
  });
});

describe('API: Auth', () => {
  const testUser = {
    email: `test-${Date.now()}@example.com`,
    password: 'Test1234!',
    first_name: 'Test',
    last_name: 'User',
  };

  let accessToken: string;
  let refreshToken: string;
  let userId: string;

  it('POST /api/v1/auth/register - registra un usuario nuevo', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: testUser,
    }).then((res) => {
      expect(res.status).to.eq(201);
      expect(res.body).to.have.property('access_token');
      expect(res.body).to.have.property('refresh_token');
      expect(res.body.user).to.have.property('id');
      expect(res.body.user.email).to.eq(testUser.email);
      accessToken = res.body.access_token;
      refreshToken = res.body.refresh_token;
      userId = res.body.user.id;
    });
  });

  it('POST /api/v1/auth/register - rechaza email duplicado (409)', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: testUser,
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(409);
    });
  });

  it('POST /api/v1/auth/register - rechaza datos inválidos (400)', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: { email: 'not-an-email' },
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(400);
    });
  });

  it('POST /api/v1/auth/login - inicia sesión correctamente', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/login',
      body: {
        email: testUser.email,
        password: testUser.password,
      },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.have.property('access_token');
      expect(res.body).to.have.property('refresh_token');
      accessToken = res.body.access_token;
      refreshToken = res.body.refresh_token;
    });
  });

  it('POST /api/v1/auth/login - rechaza credenciales inválidas (401)', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/login',
      body: {
        email: testUser.email,
        password: 'wrong-password',
      },
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(401);
    });
  });

  it('POST /api/v1/auth/refresh - refresca el token', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/refresh',
      body: { refresh_token: refreshToken },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.have.property('access_token');
      accessToken = res.body.access_token;
    });
  });

  it('GET /api/v1/me - devuelve el usuario autenticado', () => {
    cy.request({
      method: 'GET',
      url: '/api/v1/me',
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body.user.email).to.eq(testUser.email);
      expect(res.body.user.first_name).to.eq(testUser.first_name);
    });
  });

  it('GET /api/v1/me - rechaza sin token (401)', () => {
    cy.request({
      method: 'GET',
      url: '/api/v1/me',
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(401);
    });
  });

  it('GET /api/v1/users/:id - devuelve usuario por ID', () => {
    cy.request({
      method: 'GET',
      url: `/api/v1/users/${userId}`,
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body.user.id).to.eq(userId);
    });
  });
});

describe('API: Courses', () => {
  let courseId: string;
  let accessToken: string;

  before(() => {
    const email = `course-test-${Date.now()}@example.com`;
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: {
        email,
        password: 'Test1234!',
        first_name: 'Course',
        last_name: 'Tester',
        role: 'instructor',
      },
    }).then((res) => {
      accessToken = res.body.access_token;
    });
  });

  it('GET /api/v1/courses - lista cursos (público)', () => {
    cy.request('/api/v1/courses').then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });

  it('POST /api/v1/courses - crea un curso (autenticado)', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/courses',
      headers: { Authorization: `Bearer ${accessToken}` },
      body: {
        title: `Curso de prueba ${Date.now()}`,
        description: 'Descripción del curso de prueba',
        category: 'testing',
        image_url: 'https://example.com/image.jpg',
        difficulty: 'beginner',
      },
    }).then((res) => {
      expect(res.status).to.eq(201);
      expect(res.body).to.have.property('id');
      expect(res.body.title).to.include('Curso de prueba');
      courseId = res.body.id;
    });
  });

  it('POST /api/v1/courses - rechaza sin autenticación (401)', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/courses',
      body: { title: 'Test' },
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(401);
    });
  });

  it('POST /api/v1/courses - rechaza como student (403)', () => {
    const email = `student-${Date.now()}@example.com`;
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: {
        email,
        password: 'Test1234!',
        first_name: 'Student',
        last_name: 'User',
        role: 'student',
      },
    }).then((reg) => {
      cy.request({
        method: 'POST',
        url: '/api/v1/courses',
        headers: { Authorization: `Bearer ${reg.body.access_token}` },
        body: { title: 'Test' },
        failOnStatusCode: false,
      }).then((res) => {
        expect(res.status).to.eq(403);
      });
    });
  });

  it('GET /api/v1/courses/:id - obtiene curso por ID', () => {
    cy.request(`/api/v1/courses/${courseId}`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body.id).to.eq(courseId);
    });
  });

  it('GET /api/v1/courses/:id - 404 para curso inexistente', () => {
    cy.request({
      url: '/api/v1/courses/00000000-0000-0000-0000-000000000000',
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(404);
    });
  });

  it('PUT /api/v1/courses/:id - actualiza curso', () => {
    cy.request({
      method: 'PUT',
      url: `/api/v1/courses/${courseId}`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: { title: `Curso actualizado ${Date.now()}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
    });
  });

  it('GET /api/v1/courses/:id/modules - lista módulos del curso', () => {
    cy.request(`/api/v1/courses/${courseId}/modules`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });

  it('POST /api/v1/courses/:id/modules - crea módulo en el curso', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/courses/${courseId}/modules`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: {
        title: `Módulo ${Date.now()}`,
        description: 'Descripción del módulo',
        order: 1,
      },
    }).then((res) => {
      expect(res.status).to.eq(201);
      expect(res.body).to.have.property('id');
    });
  });

  it('DELETE /api/v1/courses/:id - elimina curso', () => {
    cy.request({
      method: 'DELETE',
      url: `/api/v1/courses/${courseId}`,
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(204);
    });
  });
});

describe('API: Lessons & Materials', () => {
  let courseId: string;
  let moduleId: string;
  let lessonId: string;
  let accessToken: string;

  before(() => {
    const email = `lesson-test-${Date.now()}@example.com`;
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: {
        email,
        password: 'Test1234!',
        first_name: 'Lesson',
        last_name: 'Tester',
        role: 'instructor',
      },
    }).then((reg) => {
      accessToken = reg.body.access_token;
      cy.request({
        method: 'POST',
        url: '/api/v1/courses',
        headers: { Authorization: `Bearer ${accessToken}` },
        body: {
          title: `Curso Lessons ${Date.now()}`,
          description: 'Test lessons',
          category: 'testing',
        },
      }).then((course) => {
        courseId = course.body.id;
      });
    });
  });

  it('POST /api/v1/courses/:id/modules - crea módulo', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/courses/${courseId}/modules`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: { title: 'Módulo principal', description: 'Desc', order: 1 },
    }).then((res) => {
      expect(res.status).to.eq(201);
      moduleId = res.body.id;
    });
  });

  it('POST /api/v1/modules/:id/lessons - crea lección', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/modules/${moduleId}/lessons`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: {
        title: `Lección ${Date.now()}`,
        content: '# Contenido de la lección',
        content_type: 'markdown',
        order: 1,
        duration_minutes: 10,
      },
    }).then((res) => {
      expect(res.status).to.eq(201);
      lessonId = res.body.id;
    });
  });

  it('GET /api/v1/modules/:id/lessons - lista lecciones (público)', () => {
    cy.request(`/api/v1/modules/${moduleId}/lessons`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });

  it('GET /api/v1/modules/:id/lessons/:lessonId - obtiene lección', () => {
    cy.request(`/api/v1/modules/${moduleId}/lessons/${lessonId}`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body.id).to.eq(lessonId);
    });
  });

  it('POST /api/v1/lessons/:id/materials - crea material', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/lessons/${lessonId}/materials`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: {
        title: 'Material de apoyo',
        type: 'pdf',
        url: 'https://example.com/material.pdf',
      },
    }).then((res) => {
      expect(res.status).to.eq(201);
    });
  });

  it('GET /api/v1/lessons/:id/materials - lista materiales (público)', () => {
    cy.request(`/api/v1/lessons/${lessonId}/materials`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });
});

describe('API: Progress & Quizzes', () => {
  let courseId: string;
  let lessonId: string;
  let accessToken: string;

  before(() => {
    const email = `progress-test-${Date.now()}@example.com`;
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: {
        email,
        password: 'Test1234!',
        first_name: 'Progress',
        last_name: 'Tester',
        role: 'instructor',
      },
    }).then((reg) => {
      accessToken = reg.body.access_token;
      cy.request({
        method: 'POST',
        url: '/api/v1/courses',
        headers: { Authorization: `Bearer ${accessToken}` },
        body: { title: `Curso Progress ${Date.now()}`, description: 'Test progress', category: 'testing' },
      }).then((course) => {
        courseId = course.body.id;
        cy.request({
          method: 'POST',
          url: `/api/v1/courses/${courseId}/modules`,
          headers: { Authorization: `Bearer ${accessToken}` },
          body: { title: 'Módulo progress', description: 'Desc', order: 1 },
        }).then((mod) => {
          const moduleId = mod.body.id;
          cy.request({
            method: 'POST',
            url: `/api/v1/modules/${moduleId}/lessons`,
            headers: { Authorization: `Bearer ${accessToken}` },
            body: { title: 'Lección progress', content: 'Content', content_type: 'markdown', order: 1, duration_minutes: 5 },
          }).then((lesson) => {
            lessonId = lesson.body.id;
          });
        });
      });
    });
  });

  it('POST /api/v1/progress/:courseId/lessons/:lessonId/complete - completa lección', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/progress/${courseId}/lessons/${lessonId}/complete`,
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
    });
  });

  it('GET /api/v1/progress/:courseId - obtiene progreso', () => {
    cy.request({
      method: 'GET',
      url: `/api/v1/progress/${courseId}`,
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.have.property('progress_percent');
    });
  });

  it('GET /api/v1/progress/:courseId/completions - lista lecciones completadas', () => {
    cy.request({
      method: 'GET',
      url: `/api/v1/progress/${courseId}/completions`,
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });

  it('POST /api/v1/courses/:courseId/quizzes - crea quiz', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/courses/${courseId}/quizzes`,
      headers: { Authorization: `Bearer ${accessToken}` },
      body: {
        title: 'Quiz de prueba',
        description: 'Test quiz',
        passing_score: 70,
        max_attempts: 3,
      },
    }).then((res) => {
      expect(res.status).to.eq(201);
      expect(res.body).to.have.property('id');
    });
  });

  it('GET /api/v1/courses/:courseId/quizzes - lista quizzes (público)', () => {
    cy.request(`/api/v1/courses/${courseId}/quizzes`).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });
});

describe('API: Certificates', () => {
  let courseId: string;
  let accessToken: string;

  before(() => {
    const email = `cert-test-${Date.now()}@example.com`;
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/register',
      body: {
        email,
        password: 'Test1234!',
        first_name: 'Cert',
        last_name: 'Tester',
        role: 'instructor',
      },
    }).then((reg) => {
      accessToken = reg.body.access_token;
      cy.request({
        method: 'POST',
        url: '/api/v1/courses',
        headers: { Authorization: `Bearer ${accessToken}` },
        body: { title: `Curso Cert ${Date.now()}`, description: 'Test cert', category: 'testing' },
      }).then((course) => {
        courseId = course.body.id;
        cy.request({
          method: 'POST',
          url: `/api/v1/courses/${courseId}/modules`,
          headers: { Authorization: `Bearer ${accessToken}` },
          body: { title: 'Módulo cert', description: 'Desc', order: 1 },
        }).then((mod) => {
          const moduleId = mod.body.id;
          cy.request({
            method: 'POST',
            url: `/api/v1/modules/${moduleId}/lessons`,
            headers: { Authorization: `Bearer ${accessToken}` },
            body: { title: 'Lección cert', content: 'Content', content_type: 'markdown', order: 1, duration_minutes: 5 },
          }).then((lesson) => {
            cy.request({
              method: 'POST',
              url: `/api/v1/progress/${courseId}/lessons/${lesson.body.id}/complete`,
              headers: { Authorization: `Bearer ${accessToken}` },
            });
          });
        });
      });
    });
  });

  it('GET /api/v1/certificates - lista certificados del usuario', () => {
    cy.request({
      method: 'GET',
      url: '/api/v1/certificates',
      headers: { Authorization: `Bearer ${accessToken}` },
    }).then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });

  it('POST /api/v1/certificates/courses/:courseId - emite certificado', () => {
    cy.request({
      method: 'POST',
      url: `/api/v1/certificates/courses/${courseId}`,
      headers: { Authorization: `Bearer ${accessToken}` },
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(201);
      expect(res.body).to.have.property('id');
      expect(res.body).to.have.property('certificate_url');
    });
  });
});
