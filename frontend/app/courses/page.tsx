'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';

import { listCourses, type Course } from '@/lib/api';
import { getSession } from '@/lib/auth';
import { coverForIndex, coverForTitle } from '@/lib/covers';
import Image from 'next/image';

export default function CoursesPage() {
  const [courses, setCourses] = useState<Course[]>([]);
  const [loading, setLoading] = useState(true);
  const session = getSession();

  useEffect(() => {
    listCourses()
      .then(setCourses)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  return (
    <div className="content">
      <div className="section-heading" style={{ marginBottom: '0.5rem' }}>
        <span className="badge">Catálogo</span>
        <h1>Cursos <em>disponibles</em></h1>
        <p className="muted">Explorá todos los cursos de la plataforma.</p>
      </div>

      {loading ? (
        <p className="muted">Cargando...</p>
      ) : courses.length === 0 ? (
        <section className="panel section surface-soft" style={{ textAlign: 'center' }}>
          <h2>No hay cursos todavía</h2>
          <p className="muted" style={{ marginTop: '0.5rem' }}>
            {session && (session.user.role === 'instructor' || session.user.role === 'admin')
              ? 'Creá el primer curso desde el dashboard.'
              : 'Volvé más tarde cuando haya contenido disponible.'}
          </p>
          {session && (session.user.role === 'instructor' || session.user.role === 'admin') && (
            <Link className="primary" href="/dashboard" style={{ marginTop: '1rem', display: 'inline-block' }}>Ir al dashboard</Link>
          )}
        </section>
      ) : (
        <div className="course-grid" style={{ marginTop: '1.5rem' }}>
          {courses.map((course, index) => (
            <Link href={`/courses/${course.id}`} key={course.id}>
              <article className="card">
                <div className="course-cover">
                  <Image src={coverForTitle(course.title) || coverForIndex(index)} alt={course.title} width={800} height={460} />
                </div>
                <div className="course-body">
                  <div className="course-footer">
                    <h3>{course.title}</h3>
                  </div>
                  <p className="muted">{course.description || 'Sin descripción'}</p>
                </div>
              </article>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
