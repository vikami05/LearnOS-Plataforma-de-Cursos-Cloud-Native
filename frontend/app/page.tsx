import Link from 'next/link';
import Image from 'next/image';

export default function HomePage() {
  return (
    <div className="content">

      <section className="hero home-hero">
        <div className="hero-grid home-hero-grid">
          <div className="hero-copy">
            <span className="badge hero-badge">Plataforma de cursos premium</span>

            <div className="hero-title">
              <h1>Aprendé, organizá y <em>escalá</em> tu formación.</h1>
              <p className="hero-subtitle">
                Una experiencia moderna para explorar cursos, gestionar contenido
                y acompañar a cada usuario con una interfaz clara y pensada para crecer.
              </p>
            </div>

            <div className="hero-actions">
              <Link className="primary" href="/courses">Ver catálogo</Link>
              <Link className="ghost" href="/register">Crear cuenta gratis</Link>
            </div>

            <div className="stats">
              <div className="stat">
                <strong>150+</strong>
                <span className="muted">Cursos disponibles</span>
              </div>
              <div className="stat">
                <strong>3 roles</strong>
                <span className="muted">Alumno, instructor, admin</span>
              </div>
              <div className="stat">
                <strong>100%</strong>
                <span className="muted">Diseño responsive</span>
              </div>
            </div>
          </div>

          {/* Animated L logo — replaces /hero-learning.svg */}
          <div className="hero-visual home-hero-visual" style={{ position: 'relative', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>

            <style>{`
              .logo-bg-ring {
                position: absolute;
                border-radius: 50%;
                border: 0.5px solid rgba(29, 158, 117, 0.12);
                animation: logoBgRingPulse 6s ease-in-out infinite;
              }
              .logo-bg-ring:nth-child(1) { width: 220px; height: 220px; animation-delay: 0s; }
              .logo-bg-ring:nth-child(2) { width: 310px; height: 310px; animation-delay: 1.5s; }
              .logo-bg-ring:nth-child(3) { width: 400px; height: 400px; animation-delay: 3s; }

              @keyframes logoBgRingPulse {
                0%, 100% { opacity: 0.4; transform: scale(1); }
                50%       { opacity: 0.08; transform: scale(1.03); }
              }

              .logo-particle {
                position: absolute;
                border-radius: 50%;
                animation: logoOrbit linear infinite;
                transform-origin: 0 0;
              }
              @keyframes logoOrbit {
                from { transform: rotate(0deg) translateX(var(--pr)) rotate(0deg); }
                to   { transform: rotate(360deg) translateX(var(--pr)) rotate(-360deg); }
              }

              .logo-wrap {
                position: relative;
                z-index: 10;
                animation: logoFloat 4s ease-in-out infinite;
                filter: drop-shadow(0 0 32px rgba(29, 158, 117, 0.28));
              }
              @keyframes logoFloat {
                0%, 100% { transform: translateY(0px) rotate(-0.4deg); }
                25%       { transform: translateY(-10px) rotate(0.3deg); }
                50%       { transform: translateY(-18px) rotate(0.5deg); }
                75%       { transform: translateY(-8px) rotate(-0.2deg); }
              }

              .logo-v-stroke {
                stroke-dasharray: 480;
                stroke-dashoffset: 480;
                animation: logoDraw 1.4s cubic-bezier(.77, 0, .18, 1) 0.3s forwards;
              }
              .logo-h-stroke {
                stroke-dasharray: 200;
                stroke-dashoffset: 200;
                animation: logoDraw 0.7s cubic-bezier(.77, 0, .18, 1) 1.55s forwards;
              }
              @keyframes logoDraw { to { stroke-dashoffset: 0; } }

              .logo-shimmer {
                animation: logoShimmer 2.6s ease-in-out 2.2s infinite;
                stroke-dasharray: 70 300;
                stroke-dashoffset: 380;
              }
              @keyframes logoShimmer {
                0%   { stroke-dashoffset: 380; opacity: 0; }
                20%  { opacity: 0.9; }
                100% { stroke-dashoffset: -100; opacity: 0; }
              }

              .logo-wordmark {
                animation: logoFadeUp 0.6s ease-out 2.1s both;
              }
              @keyframes logoFadeUp {
                from { opacity: 0; transform: translateY(8px); }
                to   { opacity: 1; transform: translateY(0); }
              }
            `}</style>

            {/* Ambient rings */}
            <div className="logo-bg-ring" />
            <div className="logo-bg-ring" />
            <div className="logo-bg-ring" />

            {/* Orbital particles */}
            <div className="logo-particle" style={{ '--pr': '100px', width: '4px', height: '4px', background: '#1D9E75', left: '50%', top: '50%', animationDuration: '7s', opacity: 0.7 } as React.CSSProperties} />
            <div className="logo-particle" style={{ '--pr': '120px', width: '3px', height: '3px', background: '#9FE1CB', left: '50%', top: '50%', animationDuration: '11s', animationDelay: '-3s', opacity: 0.5 } as React.CSSProperties} />
            <div className="logo-particle" style={{ '--pr': '78px',  width: '5px', height: '5px', background: '#5DCAA5', left: '50%', top: '50%', animationDuration: '9s',  animationDelay: '-6s', opacity: 0.6 } as React.CSSProperties} />
            <div className="logo-particle" style={{ '--pr': '145px', width: '2px', height: '2px', background: '#1D9E75', left: '50%', top: '50%', animationDuration: '14s', animationDelay: '-1s', opacity: 0.4 } as React.CSSProperties} />
            <div className="logo-particle" style={{ '--pr': '65px',  width: '3px', height: '3px', background: '#E1F5EE', left: '50%', top: '50%', animationDuration: '8s',  animationDelay: '-4s', opacity: 0.3 } as React.CSSProperties} />

            {/* Animated L */}
            <div className="logo-wrap">
              <svg width="170" height="210" viewBox="0 0 170 210" fill="none" xmlns="http://www.w3.org/2000/svg" overflow="visible">

                {/* Soft fill behind strokes */}
                <rect x="22" y="24" width="36" height="148" rx="10" fill="#1D9E75" opacity="0">
                  <animate attributeName="opacity" values="0;0;0.13" keyTimes="0;0.5;1" dur="1.6s" begin="0.3s" fill="freeze" />
                </rect>
                <rect x="22" y="148" width="128" height="36" rx="10" fill="#1D9E75" opacity="0">
                  <animate attributeName="opacity" values="0;0;0.13" keyTimes="0;0.88;1" dur="2.2s" begin="0.3s" fill="freeze" />
                </rect>

                {/* Shimmer */}
                <line className="logo-shimmer" x1="40" y1="24" x2="40" y2="172" stroke="#E1F5EE" strokeWidth="20" strokeLinecap="round" />

                {/* Main strokes */}
                <line className="logo-v-stroke" x1="40" y1="24" x2="40" y2="172" stroke="#1D9E75" strokeWidth="22" strokeLinecap="round" />
                <line className="logo-h-stroke" x1="40" y1="172" x2="150" y2="172" stroke="#1D9E75" strokeWidth="22" strokeLinecap="round" />

                {/* Inner highlight */}
                <line className="logo-v-stroke" x1="35" y1="30" x2="35" y2="166" stroke="#5DCAA5" strokeWidth="5" strokeLinecap="round" opacity="0.45" />
                <line className="logo-h-stroke" x1="46" y1="166" x2="144" y2="166" stroke="#5DCAA5" strokeWidth="5" strokeLinecap="round" opacity="0.45" />

                {/* Travelling dot */}
                <circle r="7" fill="white" opacity="0">
                  <animateMotion
                    dur="2.2s" begin="0.3s" fill="freeze"
                    path="M40,24 L40,172 L150,172"
                    calcMode="spline"
                    keySplines="0.4 0 0.2 1;0.4 0 0.2 1"
                    keyTimes="0;0.68;1"
                  />
                  <animate attributeName="opacity" values="0;1;1;0" keyTimes="0;0.04;0.92;1" dur="2.2s" begin="0.3s" fill="freeze" />
                  <animate attributeName="r" values="7;10;7;5" keyTimes="0;0.1;0.8;1" dur="2.2s" begin="0.3s" fill="freeze" />
                </circle>

                {/* Corner burst dot */}
                <circle cx="150" cy="172" r="0" fill="#9FE1CB" opacity="0">
                  <animate attributeName="r" values="0;0;14;8" keyTimes="0;0.88;0.96;1" dur="2.2s" begin="0.3s" fill="freeze" />
                  <animate attributeName="opacity" values="0;0;0.9;0.7" keyTimes="0;0.87;0.94;1" dur="2.2s" begin="0.3s" fill="freeze" />
                  <animate attributeName="r" values="8;10;8" dur="2s" begin="2.5s" repeatCount="indefinite" />
                </circle>

              </svg>

              <div className="logo-wordmark" style={{ textAlign: 'center', marginTop: '-14px' }}>
                <span style={{ fontFamily: 'inherit', fontSize: '12px', fontWeight: 500, letterSpacing: '0.25em', color: '#1D9E75', textTransform: 'uppercase' }}>
                  Learn OS
                </span>
              </div>
            </div>

          </div>
        </div>
      </section>

      <section className="panel section surface-soft home-section">
        <div className="section-heading">
          <span className="badge">Qué ofrece la plataforma</span>
          <h2>Una base sólida para enseñar y aprender con más orden.</h2>
          <p className="section-lead">
            Encontrá rápido lo que buscás, mientras el equipo mantiene el contenido
            con una experiencia simple y profesional.
          </p>
        </div>

        <div className="feature-grid">
          <article className="feature-card">
            <span className="chip chip-cyan">Catálogo</span>
            <h3>Exploración sin fricción</h3>
            <p className="muted">Portadas destacadas, tarjetas limpias y una estructura pensada para descubrir cursos.</p>
          </article>
          <article className="feature-card">
            <span className="chip chip-cyan">Gestión</span>
            <h3>Contenido editable</h3>
            <p className="muted">Instructores y admins pueden crear, actualizar y mantener cursos desde una interfaz directa.</p>
          </article>
          <article className="feature-card">
            <span className="chip chip-cyan">Acceso</span>
            <h3>Experiencia por rol</h3>
            <p className="muted">La plataforma se adapta según tu tipo de usuario para mostrar solo las acciones relevantes.</p>
          </article>
        </div>
      </section>

      <section className="panel section home-section">
        <div className="course-title">
          <div>
            <span className="badge">Catálogo destacado</span>
            <h2>Contenido presentado con foco visual.</h2>
          </div>
          <Link className="ghost" href="/courses">Ver todos los cursos</Link>
        </div>

        <div className="course-grid home-course-grid">
          <article className="card">
            <div className="course-cover">
              <Image src="/course-cover-1.svg" alt="Rutas de aprendizaje" width={800} height={460} />
            </div>
            <div className="course-body">
              <div className="course-footer">
                <h3>Rutas de aprendizaje</h3>
                <span className="chip chip-green">Inicio</span>
              </div>
              <p className="muted">Una forma ordenada de presentar programas, módulos y progresos en una sola vista.</p>
            </div>
          </article>

          <article className="card">
            <div className="course-cover">
              <Image src="/course-cover-2.svg" alt="Gestión de contenidos" width={800} height={460} />
            </div>
            <div className="course-body">
              <div className="course-footer">
                <h3>Gestión de contenidos</h3>
                <span className="chip chip-green">Pro</span>
              </div>
              <p className="muted">Pensado para equipos que necesitan crear, revisar y mantener cursos con rapidez.</p>
            </div>
          </article>

          <article className="card">
            <div className="course-cover">
              <Image src="/course-cover-3.svg" alt="Experiencia para alumnos" width={800} height={460} />
            </div>
            <div className="course-body">
              <div className="course-footer">
                <h3>Experiencia para alumnos</h3>
                <span className="chip chip-green">Student</span>
              </div>
              <p className="muted">Un catálogo simple de navegar, con foco en descubrimiento y lectura rápida del contenido.</p>
            </div>
          </article>

          <article className="card">
            <div className="course-cover">
              <Image src="/course-cover-4.svg" alt="Diseño editorial" width={800} height={460} />
            </div>
            <div className="course-body">
              <div className="course-footer">
                <h3>Diseño de nivel editorial</h3>
                <span className="chip">Nuevo</span>
              </div>
              <p className="muted">Contrastes fuertes, jerarquía clara y una presentación más premium para toda la plataforma.</p>
            </div>
          </article>
        </div>
      </section>

      <section className="grid-2 home-section">
        <div className="panel section">
          <span className="badge">Cómo funciona</span>
          <h2>Un flujo simple para cada tipo de usuario.</h2>
          <div className="steps-grid">
            <article className="step-card">
              <span className="step-index">01</span>
              <h3>Entrás</h3>
              <p className="muted">Creás tu cuenta o iniciás sesión para acceder a tu experiencia personalizada.</p>
            </article>
            <article className="step-card">
              <span className="step-index">02</span>
              <h3>Explorás</h3>
              <p className="muted">Recorrés el catálogo, ves portadas, descripciones y seleccionás lo que te interesa.</p>
            </article>
            <article className="step-card">
              <span className="step-index">03</span>
              <h3>Gestionás</h3>
              <p className="muted">Si tu rol lo permite, podés administrar cursos desde la misma interfaz.</p>
            </article>
          </div>
        </div>

        <div className="panel section surface-soft">
          <span className="badge">Pensada para</span>
          <h2>Una plataforma útil para distintos perfiles.</h2>
          <div className="stack role-stack">
            <div className="role-card">
              <span className="chip chip-cyan">Alumnos</span>
              <p className="muted">Explorar, comparar y seguir cursos sin perder tiempo en interfaces pesadas.</p>
            </div>
            <div className="role-card">
              <span className="chip chip-cyan">Instructores</span>
              <p className="muted">Publicar y mantener cursos con una vista enfocada en contenido y control.</p>
            </div>
            <div className="role-card">
              <span className="chip chip-cyan">Administradores</span>
              <p className="muted">Supervisar todo el catálogo con acceso completo a la gestión de la plataforma.</p>
            </div>
          </div>
        </div>
      </section>

      <section className="cta-band home-section">
        <div>
          <span className="badge">Listo para usar</span>
          <h2>Una plataforma que puede crecer con vos.</h2>
          <p className="muted" style={{ marginTop: '0.5rem' }}>El catálogo, la gestión y la experiencia visual en un solo lugar.</p>
        </div>
        <div className="hero-actions">
          <Link className="primary" href="/courses">Explorar cursos</Link>
          <Link className="ghost" href="/login">Iniciar sesión</Link>
        </div>
      </section>

    </div>
  );
}
