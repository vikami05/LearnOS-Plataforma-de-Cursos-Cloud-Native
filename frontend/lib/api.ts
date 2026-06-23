import { authHeaders, type Session } from '@/lib/auth';

export function apiUrl(path: string) {
  return path.startsWith('/api') ? path : `/api${path}`;
}

type ApiError = Error & { status?: number };

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(apiUrl(path), {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
    cache: 'no-store',
  });

  if (!response.ok) {
    const message = await safeError(response);
    const error = new Error(message) as ApiError;
    error.status = response.status;
    throw error;
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

async function safeError(response: Response) {
  try {
    const data = await response.json();
    return data?.error || 'Request failed';
  } catch {
    return 'Request failed';
  }
}

export type AuthResponse = {
  user: Session['user'];
  access_token: string;
  refresh_token: string;
  token_type: string;
};

export type Course = {
  id: string;
  title: string;
  description: string;
  created_by: string;
  created_at: string;
  updated_at: string;
};

export async function login(email: string, password: string) {
  return request<AuthResponse>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function register(email: string, password: string, role?: string, firstName?: string, lastName?: string) {
  return request<AuthResponse>('/api/v1/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, role, first_name: firstName, last_name: lastName }),
  });
}

export async function refreshAuth(refreshToken: string) {
  return request<AuthResponse>('/api/v1/auth/refresh', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
}

export type UserDetail = Session['user'];

export async function getMe(token: string) {
  return request<{ user: UserDetail }>('/api/v1/me', {
    method: 'GET',
    headers: authHeaders(token),
  });
}

export async function getUser(token: string, userId: string) {
  return request<{ user: UserDetail }>(`/api/v1/users/${userId}`, {
    method: 'GET',
    headers: authHeaders(token),
  });
}

export async function listCourses() {
  return request<Course[]>('/api/v1/courses');
}

export async function createCourse(token: string, title: string, description: string) {
  return request<Course>('/api/v1/courses', {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description }),
  });
}

export async function updateCourse(token: string, id: string, title: string, description: string) {
  return request<Course>(`/api/v1/courses/${id}`, {
    method: 'PUT',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description }),
  });
}

export async function deleteCourse(token: string, id: string) {
  return request<void>(`/api/v1/courses/${id}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type Module = {
  id: string;
  course_id: string;
  title: string;
  description: string;
  position: number;
  is_published: boolean;
  created_at: string;
  updated_at: string;
};

export async function listModules(courseId: string) {
  return request<Module[]>(`/api/v1/courses/${courseId}/modules`);
}

export async function getModule(courseId: string, moduleId: string) {
  return request<Module>(`/api/v1/courses/${courseId}/modules/${moduleId}`);
}

export async function createModule(token: string, courseId: string, title: string, description: string, position: number) {
  return request<Module>(`/api/v1/courses/${courseId}/modules`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, position }),
  });
}

export async function updateModule(token: string, courseId: string, moduleId: string, title: string, description: string, position: number, is_published: boolean) {
  return request<Module>(`/api/v1/courses/${courseId}/modules/${moduleId}`, {
    method: 'PUT',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, position, is_published }),
  });
}

export async function deleteModule(token: string, courseId: string, moduleId: string) {
  return request<void>(`/api/v1/courses/${courseId}/modules/${moduleId}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type Lesson = {
  id: string;
  module_id: string;
  title: string;
  description: string;
  content: string;
  position: number;
  is_required: boolean;
  created_at: string;
  updated_at: string;
};

export async function listLessons(moduleId: string) {
  return request<Lesson[]>(`/api/v1/modules/${moduleId}/lessons`);
}

export async function getLesson(moduleId: string, lessonId: string) {
  return request<Lesson>(`/api/v1/modules/${moduleId}/lessons/${lessonId}`);
}

export async function createLesson(token: string, moduleId: string, title: string, description: string, content: string, position: number, is_required: boolean) {
  return request<Lesson>(`/api/v1/modules/${moduleId}/lessons`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, content, position, is_required }),
  });
}

export async function updateLesson(token: string, moduleId: string, lessonId: string, title: string, description: string, content: string, position: number, is_required: boolean) {
  return request<Lesson>(`/api/v1/modules/${moduleId}/lessons/${lessonId}`, {
    method: 'PUT',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, content, position, is_required }),
  });
}

export async function deleteLesson(token: string, moduleId: string, lessonId: string) {
  return request<void>(`/api/v1/modules/${moduleId}/lessons/${lessonId}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type Material = {
  id: string;
  lesson_id: string;
  material_type: string;
  title: string;
  description: string;
  url: string;
  storage_key: string;
  position: number;
  created_at: string;
  updated_at: string;
};

export async function listMaterials(lessonId: string) {
  return request<Material[]>(`/api/v1/lessons/${lessonId}/materials`);
}

export async function getMaterial(lessonId: string, materialId: string) {
  return request<Material>(`/api/v1/lessons/${lessonId}/materials/${materialId}`);
}

export async function createMaterial(token: string, lessonId: string, title: string, materialType: string, url: string, description: string, position: number) {
  return request<Material>(`/api/v1/lessons/${lessonId}/materials`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ title, material_type: materialType, url, description, position, storage_key: '' }),
  });
}

export async function updateMaterial(token: string, lessonId: string, materialId: string, title: string, materialType: string, url: string, description: string, position: number, storageKey: string) {
  return request<Material>(`/api/v1/lessons/${lessonId}/materials/${materialId}`, {
    method: 'PUT',
    headers: authHeaders(token),
    body: JSON.stringify({ title, material_type: materialType, url, description, position, storage_key: storageKey }),
  });
}

export async function deleteMaterial(token: string, lessonId: string, materialId: string) {
  return request<void>(`/api/v1/lessons/${lessonId}/materials/${materialId}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type StudentProgress = {
  id: string;
  user_id: string;
  course_id: string;
  current_module_id: string | null;
  current_lesson_id: string | null;
  progress_percent: number;
  is_completed: boolean;
  completed_at: string | null;
  created_at: string;
  updated_at: string;
};

export type LessonCompletion = {
  id: string;
  user_id: string;
  lesson_id: string;
  completed_at: string;
};

export type CourseStudentProgress = {
  user_id: string;
  progress_percent: number;
  is_completed: boolean;
  completed_at: string | null;
  last_activity: string;
  completed_lessons: number;
};

export async function getProgress(token: string, courseId: string) {
  return request<StudentProgress>(`/api/v1/progress/${courseId}`, {
    headers: authHeaders(token),
  });
}

export async function completeLesson(token: string, courseId: string, lessonId: string) {
  return request<void>(`/api/v1/progress/${courseId}/lessons/${lessonId}/complete`, {
    method: 'POST',
    headers: authHeaders(token),
  });
}

export async function listAllProgress(token: string, courseId: string) {
  return request<CourseStudentProgress[]>(`/api/v1/instructor/courses/${courseId}/progress`, {
    headers: authHeaders(token),
  });
}

export async function listCompletions(token: string, courseId: string) {
  return request<LessonCompletion[]>(`/api/v1/progress/${courseId}/completions`, {
    headers: authHeaders(token),
  });
}

export type Quiz = {
  id: string;
  course_id: string;
  module_id: string | null;
  title: string;
  description: string;
  passing_score: number;
  attempts_allowed: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export async function listQuizzes(courseId: string) {
  return request<Quiz[]>(`/api/v1/courses/${courseId}/quizzes`);
}

export async function getQuiz(quizId: string) {
  return request<Quiz>(`/api/v1/quizzes/${quizId}`);
}

export async function createQuiz(token: string, courseId: string, title: string, description: string, passingScore: number, attemptsAllowed: number, moduleId?: string) {
  return request<Quiz>(`/api/v1/courses/${courseId}/quizzes`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, passing_score: passingScore, attempts_allowed: attemptsAllowed, module_id: moduleId }),
  });
}

export async function updateQuiz(token: string, quizId: string, title: string, description: string, passingScore: number, attemptsAllowed: number, isActive: boolean) {
  return request<Quiz>(`/api/v1/quizzes/${quizId}`, {
    method: 'PUT',
    headers: authHeaders(token),
    body: JSON.stringify({ title, description, passing_score: passingScore, attempts_allowed: attemptsAllowed, is_active: isActive }),
  });
}

export async function deleteQuiz(token: string, quizId: string) {
  return request<void>(`/api/v1/quizzes/${quizId}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type QuizQuestion = {
  id: string;
  quiz_id: string;
  question: string;
  question_type: string;
  position: number;
  points: number;
  created_at: string;
  updated_at: string;
};

export async function listQuestions(token: string, quizId: string) {
  return request<QuizQuestion[]>(`/api/v1/quizzes/${quizId}/questions`, {
    headers: authHeaders(token),
  });
}

export async function createQuestion(token: string, quizId: string, question: string, questionType: string, position: number, points: number) {
  return request<QuizQuestion>(`/api/v1/quizzes/${quizId}/questions`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ question, question_type: questionType, position, points }),
  });
}

export async function deleteQuestion(token: string, questionId: string) {
  return request<void>(`/api/v1/questions/${questionId}`, {
    method: 'DELETE',
    headers: authHeaders(token),
  });
}

export type QuizOption = {
  id: string;
  question_id: string;
  option_text: string;
  is_correct: boolean;
  position: number;
  created_at: string;
  updated_at: string;
};

export async function listOptions(token: string, questionId: string) {
  return request<QuizOption[]>(`/api/v1/questions/${questionId}/options`, {
    headers: authHeaders(token),
  });
}

export async function createOption(token: string, questionId: string, optionText: string, isCorrect: boolean, position: number) {
  return request<QuizOption>(`/api/v1/questions/${questionId}/options`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ option_text: optionText, is_correct: isCorrect, position }),
  });
}

export type QuizAttempt = {
  id: string;
  user_id: string;
  quiz_id: string;
  score: number;
  passed: boolean;
  started_at: string;
  submitted_at: string | null;
  attempt_number: number;
};

export async function submitAttempt(token: string, quizId: string, answers: Record<string, string[]>) {
  return request<QuizAttempt>(`/api/v1/quizzes/${quizId}/attempts`, {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify({ answers }),
  });
}

export async function listAttempts(token: string, quizId: string) {
  return request<QuizAttempt[]>(`/api/v1/quizzes/${quizId}/attempts`, {
    headers: authHeaders(token),
  });
}

export type Certificate = {
  id: string;
  user_id: string;
  course_id: string;
  course_title: string;
  user_name: string;
  issued_at: string;
  certificate_url: string;
};

export async function issueCertificate(token: string, courseId: string) {
  return request<Certificate>(`/api/v1/certificates/courses/${courseId}`, {
    method: 'POST',
    headers: authHeaders(token),
  });
}

export async function listCertificates(token: string) {
  return request<Certificate[]>('/api/v1/certificates', {
    headers: authHeaders(token),
  });
}

export async function downloadCertificatePdf(token: string, courseId: string): Promise<Blob> {
  const response = await fetch(apiUrl(`/api/v1/certificates/courses/${courseId}/download`), {
    headers: authHeaders(token),
    cache: 'no-store',
  });
  if (!response.ok) throw new Error('Error al descargar el certificado');
  return response.blob();
}
