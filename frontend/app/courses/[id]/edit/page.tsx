'use client';

import Link from 'next/link';
import { useEffect, useMemo, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';

import { getSession } from '@/lib/auth';
import {
  createLesson,
  createMaterial,
  createModule,
  createOption,
  createQuestion,
  createQuiz,
  deleteLesson,
  deleteMaterial,
  deleteModule,
  deleteQuestion,
  deleteQuiz,
  listCourses,
  listLessons,
  listMaterials,
  listModules,
  listOptions,
  listQuestions,
  listQuizzes,
  updateCourse,
  updateLesson,
  updateMaterial,
  updateModule,
  updateQuiz,
  type Course,
  type Lesson,
  type Material,
  type Module,
  type Quiz,
  type QuizQuestion,
  type QuizOption,
} from '@/lib/api';
import { runWithSession } from '@/lib/session-request';

type Selection =
  | { kind: 'course' }
  | { kind: 'module'; moduleId: string }
  | { kind: 'lesson'; moduleId: string; lessonId: string }
  | { kind: 'material'; moduleId: string; lessonId: string; materialId: string };

type CourseForm = {
  title: string;
  description: string;
};

type ModuleForm = {
  title: string;
  description: string;
  position: number;
  isPublished: boolean;
};

type LessonForm = {
  title: string;
  description: string;
  content: string;
  position: number;
  isRequired: boolean;
};

type MaterialForm = {
  title: string;
  description: string;
  url: string;
  materialType: string;
  position: number;
  storageKey: string;
};

type Draft = {
  title: string;
  description: string;
  content?: string;
  url?: string;
  materialType?: string;
  isRequired?: boolean;
};

function itemLabel(kind: Selection['kind']) {
  switch (kind) {
    case 'course':
      return 'Curso';
    case 'module':
      return 'Módulo';
    case 'lesson':
      return 'Lección';
    case 'material':
      return 'Material';
  }
}

function safeError(error: unknown) {
  return error instanceof Error ? error.message : 'Error al guardar los cambios';
}

export default function EditCoursePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const session = getSession();

  const [course, setCourse] = useState<Course | null>(null);
  const [modules, setModules] = useState<Module[]>([]);
  const [lessons, setLessons] = useState<Record<string, Lesson[]>>({});
  const [materials, setMaterials] = useState<Record<string, Material[]>>({});
  const [selection, setSelection] = useState<Selection>({ kind: 'course' });
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  const [courseForm, setCourseForm] = useState<CourseForm>({ title: '', description: '' });
  const [moduleForm, setModuleForm] = useState<ModuleForm>({ title: '', description: '', position: 1, isPublished: false });
  const [lessonForm, setLessonForm] = useState<LessonForm>({ title: '', description: '', content: '', position: 1, isRequired: true });
  const [materialForm, setMaterialForm] = useState<MaterialForm>({
    title: '',
    description: '',
    url: '',
    materialType: 'link',
    position: 1,
    storageKey: '',
  });

  const [moduleDraft, setModuleDraft] = useState<Draft>({ title: '', description: '' });
  const [lessonDraft, setLessonDraft] = useState<Draft>({ title: '', description: '', content: '', isRequired: true });
  const [materialDraft, setMaterialDraft] = useState<Draft>({ title: '', description: '', url: '', materialType: 'link' });

  const [quizzes, setQuizzes] = useState<Quiz[]>([]);
  const [editingQuiz, setEditingQuiz] = useState<Quiz | null>(null);
  const [quizForm, setQuizForm] = useState({ title: '', description: '', passingScore: 70, attemptsAllowed: 3 });
  const [questions, setQuestions] = useState<Record<string, QuizQuestion[]>>({});
  const [options, setOptions] = useState<Record<string, QuizOption[]>>({});
  const [newQuestionText, setNewQuestionText] = useState('');
  const [newOptionText, setNewOptionText] = useState('');
  const [newOptionIsCorrect, setNewOptionIsCorrect] = useState(false);
  const [addingQuestionForQuiz, setAddingQuestionForQuiz] = useState<string | null>(null);
  const [addingOptionForQuestion, setAddingOptionForQuestion] = useState<string | null>(null);
  const [expandedQuizId, setExpandedQuizId] = useState<string | null>(null);

  useEffect(() => {
    if (!session) {
      router.replace('/login');
      return;
    }
    if (!id) return;
    void loadAll();
  }, [id]);

  useEffect(() => {
    if (course) {
      setCourseForm({ title: course.title, description: course.description });
    }
  }, [course]);

  const selectedModule = useMemo(() => {
    if (selection.kind === 'module' || selection.kind === 'lesson' || selection.kind === 'material') {
      return modules.find((module) => module.id === selection.moduleId) ?? null;
    }
    return null;
  }, [modules, selection]);

  const selectedLesson = useMemo(() => {
    if (selection.kind === 'lesson') {
      return lessons[selection.moduleId]?.find((lesson) => lesson.id === selection.lessonId) ?? null;
    }
    if (selection.kind === 'material') {
      return lessons[selection.moduleId]?.find((lesson) => lesson.id === selection.lessonId) ?? null;
    }
    return null;
  }, [lessons, selection]);

  const selectedMaterial = useMemo(() => {
    if (selection.kind === 'material') {
      return materials[selection.lessonId]?.find((material) => material.id === selection.materialId) ?? null;
    }
    return null;
  }, [materials, selection]);

  const lessonCount = useMemo(() => Object.values(lessons).reduce((acc, items) => acc + items.length, 0), [lessons]);
  const materialCount = useMemo(() => Object.values(materials).reduce((acc, items) => acc + items.length, 0), [materials]);

  useEffect(() => {
    if (selectedModule) {
      setModuleForm({
        title: selectedModule.title,
        description: selectedModule.description,
        position: selectedModule.position,
        isPublished: selectedModule.is_published,
      });
    }
  }, [selectedModule]);

  useEffect(() => {
    if (selectedLesson) {
      setLessonForm({
        title: selectedLesson.title,
        description: selectedLesson.description,
        content: selectedLesson.content,
        position: selectedLesson.position,
        isRequired: selectedLesson.is_required,
      });
    }
  }, [selectedLesson]);

  useEffect(() => {
    if (selectedMaterial) {
      setMaterialForm({
        title: selectedMaterial.title,
        description: selectedMaterial.description,
        url: selectedMaterial.url,
        materialType: selectedMaterial.material_type,
        position: selectedMaterial.position,
        storageKey: selectedMaterial.storage_key,
      });
    }
  }, [selectedMaterial]);

  async function loadAll() {
    try {
      setError('');
      setMessage('');
      const [courses, courseModules] = await Promise.all([listCourses(), listModules(id)]);
      const current = courses.find((item) => item.id === id) ?? null;
      setCourse(current);
      setModules(courseModules);

      const nextLessons: Record<string, Lesson[]> = {};
      const nextMaterials: Record<string, Material[]> = {};

      for (const module of courseModules) {
        const moduleLessons = await listLessons(module.id);
        nextLessons[module.id] = moduleLessons;

        for (const lesson of moduleLessons) {
          nextMaterials[lesson.id] = await listMaterials(lesson.id);
        }
      }

      setLessons(nextLessons);
      setMaterials(nextMaterials);

      if (current) {
        const courseQuizzes = await listQuizzes(id);
        setQuizzes(courseQuizzes);
      }

      if (current) {
        setSelection({ kind: 'course' });
      }
    } catch (err) {
      setError(safeError(err));
    } finally {
      setLoading(false);
    }
  }

  async function loadQuizQuestions(quizId: string) {
    if (!session) return;
    try {
      const qs = await runWithSession(session, (token) => listQuestions(token, quizId));
      setQuestions((prev) => ({ ...prev, [quizId]: qs }));
      for (const q of qs) {
        const opts = await runWithSession(session, (token) => listOptions(token, q.id));
        setOptions((prev) => ({ ...prev, [q.id]: opts }));
      }
    } catch {
      // silent
    }
  }

  async function handleCreateQuiz(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !course) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const created = await runWithSession(session, (token) => createQuiz(
        token, course.id, quizForm.title.trim(), quizForm.description.trim(),
        quizForm.passingScore, quizForm.attemptsAllowed,
      ));
      setQuizzes((prev) => [...prev, created]);
      setQuizForm({ title: '', description: '', passingScore: 70, attemptsAllowed: 3 });
      setMessage('Quiz creado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleUpdateQuiz(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !editingQuiz) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await runWithSession(session, (token) => updateQuiz(
        token, editingQuiz.id, quizForm.title.trim(), quizForm.description.trim(),
        quizForm.passingScore, quizForm.attemptsAllowed, editingQuiz.is_active,
      ));
      setQuizzes((prev) => prev.map((q) => (q.id === updated.id ? updated : q)));
      setEditingQuiz(null);
      setMessage('Quiz actualizado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteQuiz(quizId: string) {
    if (!session || !confirm('¿Eliminar este quiz y todas sus preguntas?')) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await runWithSession(session, (token) => deleteQuiz(token, quizId));
      setQuizzes((prev) => prev.filter((q) => q.id !== quizId));
      setQuestions((prev) => { const next = { ...prev }; delete next[quizId]; return next; });
      if (expandedQuizId === quizId) setExpandedQuizId(null);
      setMessage('Quiz eliminado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleCreateQuestion(quizId: string) {
    if (!session || !newQuestionText.trim()) return;
    setBusy(true);
    setError('');
    try {
      const existing = questions[quizId] || [];
      const created = await runWithSession(session, (token) => createQuestion(
        token, quizId, newQuestionText.trim(), 'multiple_choice', existing.length + 1, 1,
      ));
      setQuestions((prev) => ({ ...prev, [quizId]: [...(prev[quizId] || []), created] }));
      setNewQuestionText('');
      setAddingQuestionForQuiz(null);
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteQuestion(questionId: string) {
    if (!session || !confirm('¿Eliminar esta pregunta y sus opciones?')) return;
    setBusy(true);
    setError('');
    try {
      await runWithSession(session, (token) => deleteQuestion(token, questionId));
      setQuestions((prev) => {
        const next = { ...prev };
        for (const key of Object.keys(next)) {
          next[key] = next[key].filter((q) => q.id !== questionId);
        }
        return next;
      });
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleCreateOption(questionId: string) {
    if (!session || !newOptionText.trim()) return;
    setBusy(true);
    setError('');
    try {
      const existing = options[questionId] || [];
      const created = await runWithSession(session, (token) => createOption(
        token, questionId, newOptionText.trim(), newOptionIsCorrect, existing.length + 1,
      ));
      setOptions((prev) => ({ ...prev, [questionId]: [...(prev[questionId] || []), created] }));
      setNewOptionText('');
      setNewOptionIsCorrect(false);
      setAddingOptionForQuestion(null);
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  function selectModule(moduleId: string) {
    setSelection({ kind: 'module', moduleId });
  }

  function selectLesson(moduleId: string, lessonId: string) {
    setSelection({ kind: 'lesson', moduleId, lessonId });
  }

  function selectMaterial(moduleId: string, lessonId: string, materialId: string) {
    setSelection({ kind: 'material', moduleId, lessonId, materialId });
  }

  function activeModuleId() {
    if (selection.kind === 'module' || selection.kind === 'lesson' || selection.kind === 'material') {
      return selection.moduleId;
    }
    return modules[0]?.id ?? '';
  }

  function activeLessonId() {
    if (selection.kind === 'lesson' || selection.kind === 'material') {
      return selection.lessonId;
    }
    const moduleId = activeModuleId();
    return moduleId ? lessons[moduleId]?.[0]?.id ?? '' : '';
  }

  async function handleSaveCourse(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !course) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await runWithSession(session, (token) => updateCourse(token, course.id, courseForm.title.trim(), courseForm.description.trim()));
      setCourse(updated);
      setMessage('Curso actualizado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleSaveModule(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !selectedModule) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await runWithSession(session, (token) => updateModule(
        token,
        selectedModule.course_id,
        selectedModule.id,
        moduleForm.title.trim(),
        moduleForm.description.trim(),
        moduleForm.position,
        moduleForm.isPublished,
      ));
      setModules((prev) => prev.map((item) => (item.id === updated.id ? updated : item)));
      setSelection({ kind: 'module', moduleId: updated.id });
      setMessage('Módulo actualizado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleSaveLesson(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !selectedLesson) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await runWithSession(session, (token) => updateLesson(
        token,
        selectedLesson.module_id,
        selectedLesson.id,
        lessonForm.title.trim(),
        lessonForm.description.trim(),
        lessonForm.content,
        lessonForm.position,
        lessonForm.isRequired,
      ));
      setLessons((prev) => ({
        ...prev,
        [selectedLesson.module_id]: (prev[selectedLesson.module_id] || []).map((item) => (item.id === updated.id ? updated : item)),
      }));
      setSelection({ kind: 'lesson', moduleId: updated.module_id, lessonId: updated.id });
      setMessage('Lección actualizada.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleSaveMaterial(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !selectedMaterial) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const updated = await runWithSession(session, (token) => updateMaterial(
        token,
        selectedMaterial.lesson_id,
        selectedMaterial.id,
        materialForm.title.trim(),
        materialForm.materialType,
        materialForm.url.trim(),
        materialForm.description.trim(),
        materialForm.position,
        materialForm.storageKey.trim(),
      ));
      setMaterials((prev) => ({
        ...prev,
        [selectedMaterial.lesson_id]: (prev[selectedMaterial.lesson_id] || []).map((item) => (item.id === updated.id ? updated : item)),
      }));
      setSelection({ kind: 'material', moduleId: selectedLesson?.module_id ?? selectedMaterial.lesson_id, lessonId: selectedMaterial.lesson_id, materialId: updated.id });
      setMessage('Material actualizado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleCreateModule(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session || !course) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const created = await runWithSession(session, (token) => createModule(
        token,
        course.id,
        moduleDraft.title.trim(),
        moduleDraft.description.trim(),
        modules.length + 1,
      ));
      setModules((prev) => [...prev, created]);
      setLessons((prev) => ({ ...prev, [created.id]: [] }));
      setModuleDraft({ title: '', description: '' });
      setSelection({ kind: 'module', moduleId: created.id });
      setMessage('Módulo creado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleCreateLesson(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session) return;

    const moduleId = activeModuleId();
    if (!moduleId) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const current = lessons[moduleId] || [];
      const created = await runWithSession(session, (token) => createLesson(
        token,
        moduleId,
        lessonDraft.title.trim(),
        lessonDraft.description.trim(),
        lessonDraft.content?.trim() || '',
        current.length + 1,
        lessonDraft.isRequired ?? true,
      ));
      setLessons((prev) => ({ ...prev, [moduleId]: [...(prev[moduleId] || []), created] }));
      setMaterials((prev) => ({ ...prev, [created.id]: [] }));
      setLessonDraft({ title: '', description: '', content: '', isRequired: true });
      setSelection({ kind: 'lesson', moduleId, lessonId: created.id });
      setMessage('Lección creada.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleCreateMaterial(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!session) return;

    const moduleId = activeModuleId();
    const lessonId = activeLessonId();
    if (!moduleId || !lessonId) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      const current = materials[lessonId] || [];
      const created = await runWithSession(session, (token) => createMaterial(
        token,
        lessonId,
        materialDraft.title.trim(),
        materialDraft.materialType || 'link',
        materialDraft.url?.trim() || '',
        materialDraft.description.trim(),
        current.length + 1,
      ));
      setMaterials((prev) => ({ ...prev, [lessonId]: [...(prev[lessonId] || []), created] }));
      setMaterialDraft({ title: '', description: '', url: '', materialType: 'link' });
      setSelection({ kind: 'material', moduleId, lessonId, materialId: created.id });
      setMessage('Material agregado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteModule(moduleId: string) {
    if (!session || !confirm('¿Eliminar este módulo y todo su contenido?')) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      await runWithSession(session, (token) => deleteModule(token, id, moduleId));
      setModules((prev) => prev.filter((item) => item.id !== moduleId));
      setLessons((prev) => {
        const next = { ...prev };
        delete next[moduleId];
        return next;
      });
      setSelection({ kind: 'course' });
      setMessage('Módulo eliminado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteLesson(moduleId: string, lessonId: string) {
    if (!session || !confirm('¿Eliminar esta lección?')) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      await runWithSession(session, (token) => deleteLesson(token, moduleId, lessonId));
      setLessons((prev) => ({
        ...prev,
        [moduleId]: (prev[moduleId] || []).filter((item) => item.id !== lessonId),
      }));
      setMaterials((prev) => {
        const next = { ...prev };
        delete next[lessonId];
        return next;
      });
      setSelection({ kind: 'module', moduleId });
      setMessage('Lección eliminada.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteMaterial(lessonId: string, materialId: string) {
    if (!session || !confirm('¿Eliminar este material?')) return;

    setBusy(true);
    setError('');
    setMessage('');
    try {
      await runWithSession(session, (token) => deleteMaterial(token, lessonId, materialId));
      setMaterials((prev) => ({
        ...prev,
        [lessonId]: (prev[lessonId] || []).filter((item) => item.id !== materialId),
      }));
      setSelection({ kind: 'lesson', moduleId: selectedLesson?.module_id ?? activeModuleId(), lessonId });
      setMessage('Material eliminado.');
    } catch (err) {
      setError(safeError(err));
    } finally {
      setBusy(false);
    }
  }

  function renderEditorCard() {
    if (!course) return null;

    if (selection.kind === 'module' && selectedModule) {
      return (
        <section className="panel builder-panel">
          <div className="panel-header">
            <div className="panel-title">
              <span className="badge">{itemLabel(selection.kind)} activo</span>
              <h2>{selectedModule.title}</h2>
              <p className="muted">Ajustá el módulo, su orden y si queda visible.</p>
            </div>
            <span className="chip chip-cyan">Módulo #{selectedModule.position}</span>
          </div>

          <form className="form" onSubmit={handleSaveModule}>
            <div className="field-grid">
              <label className="field-full">
                Título
                <input value={moduleForm.title} onChange={(e) => setModuleForm((prev) => ({ ...prev, title: e.target.value }))} required />
              </label>
              <label className="field-full">
                Descripción
                <textarea value={moduleForm.description} onChange={(e) => setModuleForm((prev) => ({ ...prev, description: e.target.value }))} rows={4} />
              </label>
              <label>
                Posición
                <input type="number" min={1} value={moduleForm.position} onChange={(e) => setModuleForm((prev) => ({ ...prev, position: Number(e.target.value) || 1 }))} />
              </label>
              <label className="inline-toggle">
                <input type="checkbox" checked={moduleForm.isPublished} onChange={(e) => setModuleForm((prev) => ({ ...prev, isPublished: e.target.checked }))} />
                <span>Publicar módulo</span>
              </label>
            </div>

            <div className="hero-actions">
              <button className="primary" type="submit" disabled={busy}>{busy ? 'Guardando...' : 'Guardar módulo'}</button>
              <button className="danger" type="button" onClick={() => handleDeleteModule(selectedModule.id)} disabled={busy}>Eliminar</button>
            </div>
          </form>

          <section className="helper-card">
            <div className="panel-title">
              <h3>Nuevo contenido dentro del módulo</h3>
              <p className="muted">La siguiente lección se crea automáticamente al final del bloque.</p>
            </div>
            <form className="form" onSubmit={handleCreateLesson}>
              <div className="field-grid">
                <label className="field-full">
                  Título de la lección
                  <input value={lessonDraft.title ?? ''} onChange={(e) => setLessonDraft((prev) => ({ ...prev, title: e.target.value }))} placeholder="Ej: Fundamentos de UI" required />
                </label>
                <label className="field-full">
                  Descripción breve
                  <textarea value={lessonDraft.description ?? ''} onChange={(e) => setLessonDraft((prev) => ({ ...prev, description: e.target.value }))} rows={3} placeholder="Qué aprenderá el estudiante" />
                </label>
              </div>
              <div className="hero-actions">
                <button className="primary" type="submit" disabled={busy}>Agregar lección</button>
              </div>
            </form>
          </section>
        </section>
      );
    }

    if (selection.kind === 'lesson' && selectedLesson) {
      return (
        <section className="panel builder-panel">
          <div className="panel-header">
            <div className="panel-title">
              <span className="badge">{itemLabel(selection.kind)} activa</span>
              <h2>{selectedLesson.title}</h2>
              <p className="muted">Editá el contenido, la obligatoriedad y el orden de lectura.</p>
            </div>
            <span className="chip chip-green">Lección #{selectedLesson.position}</span>
          </div>

          <form className="form" onSubmit={handleSaveLesson}>
            <div className="field-grid">
              <label className="field-full">
                Título
                <input value={lessonForm.title} onChange={(e) => setLessonForm((prev) => ({ ...prev, title: e.target.value }))} required />
              </label>
              <label className="field-full">
                Descripción
                <textarea value={lessonForm.description} onChange={(e) => setLessonForm((prev) => ({ ...prev, description: e.target.value }))} rows={3} />
              </label>
              <label className="field-full">
                Contenido
                <textarea value={lessonForm.content} onChange={(e) => setLessonForm((prev) => ({ ...prev, content: e.target.value }))} rows={7} placeholder="Escribí la explicación, instrucciones o apuntes de la lección" />
              </label>
              <label>
                Posición
                <input type="number" min={1} value={lessonForm.position} onChange={(e) => setLessonForm((prev) => ({ ...prev, position: Number(e.target.value) || 1 }))} />
              </label>
              <label className="inline-toggle">
                <input type="checkbox" checked={lessonForm.isRequired} onChange={(e) => setLessonForm((prev) => ({ ...prev, isRequired: e.target.checked }))} />
                <span>Lección obligatoria</span>
              </label>
            </div>

            <div className="hero-actions">
              <button className="primary" type="submit" disabled={busy}>{busy ? 'Guardando...' : 'Guardar lección'}</button>
              <button className="danger" type="button" onClick={() => handleDeleteLesson(selectedLesson.module_id, selectedLesson.id)} disabled={busy}>Eliminar</button>
            </div>
          </form>

          <section className="helper-card">
            <div className="panel-title">
              <h3>Nuevo material de estudio</h3>
              <p className="muted">Por ahora el flujo es por metadata y URL. Luego podemos conectar subida real a storage.</p>
            </div>
            <form className="form" onSubmit={handleCreateMaterial}>
              <div className="field-grid">
                <label>
                  Título
                  <input value={materialDraft.title ?? ''} onChange={(e) => setMaterialDraft((prev) => ({ ...prev, title: e.target.value }))} placeholder="Ej: PDF de apoyo" required />
                </label>
                <label>
                  Tipo
                  <select value={materialDraft.materialType ?? 'link'} onChange={(e) => setMaterialDraft((prev) => ({ ...prev, materialType: e.target.value }))}>
                    <option value="link">Link</option>
                    <option value="pdf">PDF</option>
                    <option value="image">Imagen</option>
                    <option value="youtube">YouTube</option>
                  </select>
                </label>
                <label className="field-full">
                  URL
                  <input value={materialDraft.url ?? ''} onChange={(e) => setMaterialDraft((prev) => ({ ...prev, url: e.target.value }))} placeholder="https://..." required />
                </label>
                <label className="field-full">
                  Descripción
                  <textarea value={materialDraft.description ?? ''} onChange={(e) => setMaterialDraft((prev) => ({ ...prev, description: e.target.value }))} rows={3} placeholder="Contexto o instrucciones para el alumno" />
                </label>
              </div>
              <div className="hero-actions">
                <button className="primary" type="submit" disabled={busy}>Agregar material</button>
              </div>
            </form>
          </section>
        </section>
      );
    }

    if (selection.kind === 'material' && selectedMaterial) {
      return (
        <section className="panel builder-panel">
          <div className="panel-header">
            <div className="panel-title">
              <span className="badge">{itemLabel(selection.kind)} activa</span>
              <h2>{selectedMaterial.title}</h2>
              <p className="muted">Ajustá el recurso, su tipo y el orden de lectura.</p>
            </div>
            <span className="chip">{selectedMaterial.material_type}</span>
          </div>

          <form className="form" onSubmit={handleSaveMaterial}>
            <div className="field-grid">
              <label>
                Título
                <input value={materialForm.title} onChange={(e) => setMaterialForm((prev) => ({ ...prev, title: e.target.value }))} required />
              </label>
              <label>
                Tipo
                <select value={materialForm.materialType} onChange={(e) => setMaterialForm((prev) => ({ ...prev, materialType: e.target.value }))}>
                  <option value="link">Link</option>
                  <option value="pdf">PDF</option>
                  <option value="image">Imagen</option>
                  <option value="youtube">YouTube</option>
                </select>
              </label>
              <label className="field-full">
                URL
                <input value={materialForm.url} onChange={(e) => setMaterialForm((prev) => ({ ...prev, url: e.target.value }))} required />
              </label>
              <label className="field-full">
                Descripción
                <textarea value={materialForm.description} onChange={(e) => setMaterialForm((prev) => ({ ...prev, description: e.target.value }))} rows={3} />
              </label>
              <label>
                Posición
                <input type="number" min={1} value={materialForm.position} onChange={(e) => setMaterialForm((prev) => ({ ...prev, position: Number(e.target.value) || 1 }))} />
              </label>
              <label>
                Storage key
                <input value={materialForm.storageKey} onChange={(e) => setMaterialForm((prev) => ({ ...prev, storageKey: e.target.value }))} placeholder="Opcional" />
              </label>
            </div>

            <div className="hero-actions">
              <button className="primary" type="submit" disabled={busy}>{busy ? 'Guardando...' : 'Guardar material'}</button>
              <button className="danger" type="button" onClick={() => handleDeleteMaterial(selectedMaterial.lesson_id, selectedMaterial.id)} disabled={busy}>Eliminar</button>
            </div>
          </form>
        </section>
      );
    }

    return (
      <section className="panel builder-panel">
        <div className="panel-header">
          <div className="panel-title">
            <span className="badge">{itemLabel(selection.kind)} activo</span>
            <h2>{course.title}</h2>
            <p className="muted">Este es el nivel raíz del curso. Desde acá definís la identidad general y la siguiente capa de contenido.</p>
          </div>
          <span className="chip chip-cyan">Base del curso</span>
        </div>

        <form className="form" onSubmit={handleSaveCourse}>
          <div className="field-grid">
            <label className="field-full">
              Título
              <input value={courseForm.title} onChange={(e) => setCourseForm((prev) => ({ ...prev, title: e.target.value }))} required />
            </label>
            <label className="field-full">
              Descripción
              <textarea value={courseForm.description} onChange={(e) => setCourseForm((prev) => ({ ...prev, description: e.target.value }))} rows={5} placeholder="Explicá qué ofrece el curso y para quién está pensado" />
            </label>
          </div>

          <div className="hero-actions">
            <button className="primary" type="submit" disabled={busy}>{busy ? 'Guardando...' : 'Guardar curso'}</button>
            <Link className="ghost" href={`/courses/${id}`}>Vista pública</Link>
          </div>
        </form>

        <section className="helper-card">
          <div className="panel-title">
            <h3>Crear primer módulo</h3>
            <p className="muted">La estructura ideal empieza por una unidad clara y corta.</p>
          </div>
          <form className="form" onSubmit={handleCreateModule}>
            <div className="field-grid">
              <label className="field-full">
                Título del módulo
                <input value={moduleDraft.title} onChange={(e) => setModuleDraft((prev) => ({ ...prev, title: e.target.value }))} placeholder="Ej: Introducción al tema" required />
              </label>
              <label className="field-full">
                Descripción breve
                <textarea value={moduleDraft.description} onChange={(e) => setModuleDraft((prev) => ({ ...prev, description: e.target.value }))} rows={3} placeholder="Resumen del contenido de esta unidad" />
              </label>
            </div>
            <div className="hero-actions">
              <button className="primary" type="submit" disabled={busy}>Agregar módulo</button>
            </div>
          </form>
        </section>

        <section className="helper-card" style={{ marginTop: '1.5rem' }}>
          <div className="panel-title">
            <span className="badge">Evaluaciones</span>
            <h3>Quizzes del curso</h3>
            <p className="muted">Creá evaluaciones con preguntas multiple-choice. Los alumnos las rinden al completar la cursada.</p>
          </div>

          {quizzes.length > 0 && (
            <div className="stack" style={{ marginBottom: '1rem' }}>
              {quizzes.map((quiz) => (
                <article key={quiz.id} className="preview-card">
                  <div className="course-footer">
                    <div>
                      <strong>{quiz.title}</strong>
                      {quiz.description && <p className="mini-note">{quiz.description}</p>}
                    </div>
                    <div className="hero-actions" style={{ gap: '0.35rem' }}>
                      <button type="button" className="ghost" onClick={() => {
                        if (editingQuiz?.id === quiz.id) {
                          setEditingQuiz(null);
                        } else {
                          setEditingQuiz(quiz);
                          setQuizForm({ title: quiz.title, description: quiz.description, passingScore: quiz.passing_score, attemptsAllowed: quiz.attempts_allowed });
                        }
                      }}>{editingQuiz?.id === quiz.id ? 'Cancelar' : 'Editar'}</button>
                      <button type="button" className="danger" onClick={() => handleDeleteQuiz(quiz.id)} disabled={busy}>Eliminar</button>
                    </div>
                  </div>

                  <div className="meta" style={{ marginTop: '0.5rem' }}>
                    <span className="chip">Puntaje mínimo: {quiz.passing_score}%</span>
                    <span className="chip">Intentos: {quiz.attempts_allowed}</span>
                    <span className={`chip ${quiz.is_active ? 'chip-green' : ''}`}>{quiz.is_active ? 'Activo' : 'Inactivo'}</span>
                  </div>

                  {editingQuiz?.id === quiz.id && (
                    <form className="form" onSubmit={handleUpdateQuiz} style={{ marginTop: '0.75rem' }}>
                      <div className="field-grid">
                        <label className="field-full">
                          Título
                          <input value={quizForm.title} onChange={(e) => setQuizForm((prev) => ({ ...prev, title: e.target.value }))} required />
                        </label>
                        <label className="field-full">
                          Descripción
                          <textarea value={quizForm.description} onChange={(e) => setQuizForm((prev) => ({ ...prev, description: e.target.value }))} rows={2} />
                        </label>
                        <label>
                          Puntaje mínimo (%)
                          <input type="number" min={1} max={100} value={quizForm.passingScore} onChange={(e) => setQuizForm((prev) => ({ ...prev, passingScore: Number(e.target.value) || 70 }))} />
                        </label>
                        <label>
                          Intentos permitidos
                          <input type="number" min={1} value={quizForm.attemptsAllowed} onChange={(e) => setQuizForm((prev) => ({ ...prev, attemptsAllowed: Number(e.target.value) || 3 }))} />
                        </label>
                      </div>
                      <div className="hero-actions">
                        <button className="primary" type="submit" disabled={busy}>{busy ? 'Guardando...' : 'Guardar quiz'}</button>
                      </div>
                    </form>
                  )}

                  <div style={{ marginTop: '0.75rem' }}>
                    <button type="button" className="ghost" onClick={() => {
                      if (expandedQuizId === quiz.id) {
                        setExpandedQuizId(null);
                      } else {
                        setExpandedQuizId(quiz.id);
                        if (!questions[quiz.id]) {
                          loadQuizQuestions(quiz.id);
                        }
                      }
                    }}>
                      {expandedQuizId === quiz.id ? 'Ocultar preguntas' : `Ver preguntas (${(questions[quiz.id] || []).length})`}
                    </button>
                  </div>

                  {expandedQuizId === quiz.id && (
                    <div className="stack" style={{ marginTop: '0.75rem', paddingLeft: '0.75rem', borderLeft: '2px solid var(--border)' }}>
                      {(questions[quiz.id] || []).map((q) => (
                        <div key={q.id} className="preview-card">
                          <div className="course-footer">
                            <strong>{q.question}</strong>
                            <div className="hero-actions" style={{ gap: '0.35rem' }}>
                              <button type="button" className="danger" onClick={() => handleDeleteQuestion(q.id)} disabled={busy}>Eliminar</button>
                            </div>
                          </div>
                          <div className="meta">
                            <span className="chip">{q.question_type}</span>
                            <span className="chip">{q.points} pts</span>
                          </div>

                          <div className="stack" style={{ marginTop: '0.5rem' }}>
                            {(options[q.id] || []).map((opt) => (
                              <div key={opt.id} className="mini-note" style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                                <span>{opt.is_correct ? '✅' : '○'}</span>
                                <span>{opt.option_text}</span>
                              </div>
                            ))}
                          </div>

                          {addingOptionForQuestion === q.id ? (
                            <div className="field-grid" style={{ marginTop: '0.5rem' }}>
                              <input
                                value={newOptionText}
                                onChange={(e) => setNewOptionText(e.target.value)}
                                placeholder="Texto de la opción"
                              />
                              <label className="inline-toggle" style={{ whiteSpace: 'nowrap' }}>
                                <input type="checkbox" checked={newOptionIsCorrect} onChange={(e) => setNewOptionIsCorrect(e.target.checked)} />
                                <span>Correcta</span>
                              </label>
                              <div className="hero-actions">
                                <button className="primary" type="button" onClick={() => handleCreateOption(q.id)} disabled={busy || !newOptionText.trim()}>Agregar</button>
                                <button className="ghost" type="button" onClick={() => { setAddingOptionForQuestion(null); setNewOptionText(''); setNewOptionIsCorrect(false); }}>Cancelar</button>
                              </div>
                            </div>
                          ) : (
                            <button className="ghost" type="button" onClick={() => setAddingOptionForQuestion(q.id)} style={{ marginTop: '0.5rem' }}>
                              + Agregar opción
                            </button>
                          )}
                        </div>
                      ))}

                      {addingQuestionForQuiz === quiz.id ? (
                        <div className="field-grid" style={{ marginTop: '0.5rem' }}>
                          <label className="field-full">
                            Pregunta
                            <input value={newQuestionText} onChange={(e) => setNewQuestionText(e.target.value)} placeholder="Escribí la pregunta" />
                          </label>
                          <div className="hero-actions">
                            <button className="primary" type="button" onClick={() => handleCreateQuestion(quiz.id)} disabled={busy || !newQuestionText.trim()}>Agregar</button>
                            <button className="ghost" type="button" onClick={() => { setAddingQuestionForQuiz(null); setNewQuestionText(''); }}>Cancelar</button>
                          </div>
                        </div>
                      ) : (
                        <button className="primary" type="button" onClick={() => setAddingQuestionForQuiz(quiz.id)} style={{ marginTop: '0.5rem' }}>
                          + Agregar pregunta
                        </button>
                      )}
                    </div>
                  )}
                </article>
              ))}
            </div>
          )}

          <div className="divider" />

          <form className="form" onSubmit={handleCreateQuiz} style={{ marginTop: '0.75rem' }}>
            <h4 style={{ marginBottom: '0.5rem' }}>Nuevo quiz</h4>
            <div className="field-grid">
              <label className="field-full">
                Título
                <input value={quizForm.title} onChange={(e) => setQuizForm((prev) => ({ ...prev, title: e.target.value }))} placeholder="Ej: Evaluación final" required />
              </label>
              <label className="field-full">
                Descripción
                <textarea value={quizForm.description} onChange={(e) => setQuizForm((prev) => ({ ...prev, description: e.target.value }))} rows={2} placeholder="Instrucciones para el alumno" />
              </label>
              <label>
                Puntaje mínimo (%)
                <input type="number" min={1} max={100} value={quizForm.passingScore} onChange={(e) => setQuizForm((prev) => ({ ...prev, passingScore: Number(e.target.value) || 70 }))} />
              </label>
              <label>
                Intentos permitidos
                <input type="number" min={1} value={quizForm.attemptsAllowed} onChange={(e) => setQuizForm((prev) => ({ ...prev, attemptsAllowed: Number(e.target.value) || 3 }))} />
              </label>
            </div>
            <div className="hero-actions">
              <button className="primary" type="submit" disabled={busy}>{busy ? 'Creando...' : 'Crear quiz'}</button>
            </div>
          </form>
        </section>
      </section>
    );
  }

  const currentModule = selectedModule;
  const currentLesson = selectedLesson;
  const currentMaterial = selectedMaterial;

  const activeModuleLessons = currentModule ? lessons[currentModule.id] || [] : [];
  const activeLessonMaterials = currentLesson ? materials[currentLesson.id] || [] : [];

  return (
    <div className="content">
      <header className="hero surface-soft">
        <div className="hero-grid editor-hero-grid">
          <div className="hero-copy">
            <div className="hero-title">
              <span className="badge hero-badge">Course builder</span>
              <h1>Editar curso con una experiencia <em>premium</em></h1>
              <p className="hero-subtitle">
                Una vista pensada para construir la cursada sin fricción: curso, módulos, lecciones y materiales en un mismo flujo claro.
              </p>
            </div>

            <div className="meta">
              <span className="chip">Borrador</span>
              <span className="chip chip-cyan">{modules.length} módulos</span>
              <span className="chip chip-green">{lessonCount} lecciones</span>
              <span className="chip">{materialCount} materiales</span>
            </div>

            <div className="hero-actions">
              <Link className="ghost" href={`/courses/${id}`}>Ver curso</Link>
              <Link className="ghost" href="/dashboard">Volver al dashboard</Link>
            </div>
          </div>

          <div className="hero-panel">
            <div className="stats">
              <div className="stat">
                <strong>{modules.length}</strong>
                <span className="muted">Módulos</span>
              </div>
              <div className="stat">
                <strong>{lessonCount}</strong>
                <span className="muted">Lecciones</span>
              </div>
              <div className="stat">
                <strong>{materialCount}</strong>
                <span className="muted">Materiales</span>
              </div>
            </div>

            <div className="preview-grid">
              <div className="preview-card">
                <strong>Flujo ideal</strong>
                <p>Curso, módulo, lección y material. Cada nivel tiene una sola intención visual.</p>
              </div>
              <div className="preview-card">
                <strong>Materiales</strong>
                <p>Por ahora se trabaja con URL y metadata. Luego se puede sumar subida real a storage.</p>
              </div>
            </div>
          </div>
        </div>
      </header>

      {loading ? (
        <p className="muted">Cargando contenido...</p>
      ) : (
        <div className="editor-layout">
          <aside className="panel editor-sidebar">
            <div className="panel-title">
              <span className="badge">Estructura</span>
              <h3>Contenido del curso</h3>
              <p className="muted">Navegá la jerarquía y editá cada bloque desde el centro.</p>
            </div>

            <div className="outline-list">
              <button
                type="button"
                className={`outline-item ${selection.kind === 'course' ? 'is-active' : ''}`}
                onClick={() => setSelection({ kind: 'course' })}
              >
                <div className="outline-item-top">
                  <div>
                    <strong>{course?.title || 'Curso sin nombre'}</strong>
                    <small>Configuración general y primer módulo</small>
                  </div>
                  <span className="chip">Raíz</span>
                </div>
                <div className="outline-meta">
                  <span className="chip chip-cyan">{modules.length} módulos</span>
                  <span className="chip">{lessonCount} lecciones</span>
                </div>
              </button>

              {modules.length === 0 ? (
                <div className="empty-state">Aún no hay módulos. Creá el primero desde el panel central.</div>
              ) : (
                modules.map((module) => {
                  const moduleLessons = lessons[module.id] || [];
                  return (
                    <div key={module.id} className="outline-group">
                      <button
                        type="button"
                        className={`outline-item ${selection.kind === 'module' && selection.moduleId === module.id ? 'is-active' : ''}`}
                        onClick={() => selectModule(module.id)}
                      >
                        <div className="outline-item-top">
                          <div>
                            <strong>{module.title}</strong>
                            <small>{module.description || 'Sin descripción'}</small>
                          </div>
                          <span className="chip">#{module.position}</span>
                        </div>
                        <div className="outline-meta">
                          <span className={`chip ${module.is_published ? 'chip-green' : ''}`}>{module.is_published ? 'Publicado' : 'Borrador'}</span>
                          <span className="chip">{moduleLessons.length} lecciones</span>
                        </div>
                      </button>

                      {moduleLessons.length > 0 && (
                        <div className="outline-nested">
                          {moduleLessons.map((lesson) => {
                            const lessonMaterials = materials[lesson.id] || [];
                            const isActiveLesson =
                              (selection.kind === 'lesson' && selection.lessonId === lesson.id) ||
                              (selection.kind === 'material' && selection.lessonId === lesson.id);
                            return (
                              <button
                                key={lesson.id}
                                type="button"
                                className={`outline-child ${isActiveLesson ? 'is-active' : ''}`}
                                onClick={() => selectLesson(module.id, lesson.id)}
                              >
                                <span>{lesson.title}</span>
                                <small>{lessonMaterials.length} materiales</small>
                              </button>
                            );
                          })}
                        </div>
                      )}
                    </div>
                  );
                })
              )}
            </div>
          </aside>

          <main className="editor-main">
            {message && <div className="success">{message}</div>}
            {error && <div className="error">{error}</div>}

            {renderEditorCard()}

            {currentModule && (
              <section className="panel builder-panel">
                <div className="panel-header">
                  <div className="panel-title">
                    <span className="badge">Resumen</span>
                    <h3>{currentModule.title}</h3>
                    <p className="muted">Lo que ves en esta columna es exactamente lo que el alumno va a recorrer después.</p>
                  </div>
                  <span className="chip">{activeModuleLessons.length} lecciones</span>
                </div>

                {activeModuleLessons.length === 0 ? (
                  <div className="empty-state">Todavía no hay lecciones en este módulo.</div>
                ) : (
                  <div className="preview-grid">
                    {activeModuleLessons.map((lesson) => (
                      <div key={lesson.id} className="preview-card">
                        <div className="course-footer">
                          <strong>{lesson.title}</strong>
                          <span className="chip">{lesson.is_required ? 'Obligatoria' : 'Opcional'}</span>
                        </div>
                        {lesson.description && <p>{lesson.description}</p>}
                        {lesson.content && <p className="mini-note" style={{ marginTop: '0.35rem', whiteSpace: 'pre-wrap' }}>{lesson.content}</p>}
                        {materials[lesson.id]?.length > 0 && (
                          <div className="meta" style={{ marginTop: '0.7rem' }}>
                            <span className="chip chip-cyan">{materials[lesson.id].length} materiales</span>
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </section>
            )}

            {currentLesson && (
              <section className="panel builder-panel">
                <div className="panel-header">
                  <div className="panel-title">
                    <span className="badge">Materiales del alumno</span>
                    <h3>{currentLesson.title}</h3>
                    <p className="muted">Cada material debería responder una sola necesidad: leer, ver o descargar.</p>
                  </div>
                  <span className="chip chip-green">{activeLessonMaterials.length} materiales</span>
                </div>

                {activeLessonMaterials.length === 0 ? (
                  <div className="empty-state">No hay materiales cargados en esta lección.</div>
                ) : (
                  <div className="preview-grid">
                    {activeLessonMaterials.map((material) => (
                      <div key={material.id} className="preview-card">
                        <div className="course-footer">
                          <strong>{material.title}</strong>
                          <span className="chip">{material.material_type}</span>
                        </div>
                        {material.description && <p>{material.description}</p>}
                        {material.url && (
                          <a href={material.url} target="_blank" rel="noreferrer" className="chip" style={{ marginTop: '0.6rem', display: 'inline-flex' }}>
                            Abrir recurso
                          </a>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </section>
            )}
          </main>

          <aside className="editor-rail stack">
            <section className="panel helper-card">
              <div className="panel-title">
                <span className="badge">Checklist</span>
                <h3>Estado del armado</h3>
              </div>

              <div className="checklist">
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Definir el curso</strong>
                    <p className="mini-note">Título y descripción listos para comunicar valor.</p>
                  </div>
                </div>
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Organizar módulos</strong>
                    <p className="mini-note">Cada módulo debería tener una sola idea central.</p>
                  </div>
                </div>
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Agregar lecciones</strong>
                    <p className="mini-note">Más breves, más claras y con orden lógico.</p>
                  </div>
                </div>
                <div className="check-item">
                  <span className="check-dot" />
                  <div>
                    <strong>Cargar materiales</strong>
                    <p className="mini-note">Usar PDF, links o videos externos, uno por intención.</p>
                  </div>
                </div>
              </div>
            </section>

            <section className="panel helper-card">
              <div className="panel-title">
                <span className="badge">Tips</span>
                <h3>Para que se vea premium</h3>
              </div>

              <div className="stack">
                <div className="preview-card">
                  <strong>Menos bloques, más claridad</strong>
                  <p>Una pantalla limpia siempre se siente más profesional que una llena de botones.</p>
                </div>
                <div className="preview-card">
                  <strong>Jerarquía visual consistente</strong>
                  <p>Curso, módulo, lección y material deben verse como niveles distintos.</p>
                </div>
                <div className="preview-card">
                  <strong>Acciones contextuales</strong>
                  <p>Mostrar crear lección o material solo cuando el usuario está en el nivel correcto.</p>
                </div>
              </div>
            </section>

            <section className="panel helper-card">
              <div className="panel-title">
                <span className="badge">Contexto</span>
                <h3>{itemLabel(selection.kind)} seleccionado</h3>
              </div>

              <div className="stack">
                <div className="preview-card">
                  <strong>{course?.title || 'Curso'}</strong>
                  <p>{course?.description || 'Sin descripción todavía.'}</p>
                </div>
                <div className="meta">
                  <span className="chip">{modules.length} módulos</span>
                  <span className="chip">{lessonCount} lecciones</span>
                  <span className="chip">{materialCount} materiales</span>
                </div>
                {currentModule && <div className="mini-note">Módulo actual: {currentModule.title}</div>}
                {currentLesson && <div className="mini-note">Lección actual: {currentLesson.title}</div>}
                {currentMaterial && <div className="mini-note">Material actual: {currentMaterial.title}</div>}
              </div>
            </section>
          </aside>
        </div>
      )}
    </div>
  );
}
