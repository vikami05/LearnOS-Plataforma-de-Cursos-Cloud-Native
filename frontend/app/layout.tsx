import type { Metadata } from 'next';
import type { ReactNode } from 'react';

import '@/app/globals.css';
import { TopBar } from '@/components/TopBar';

export const metadata: Metadata = {
  title: 'LearnOS — Plataforma de cursos premium',
  description: 'Explorá, gestioná y escalá tu formación en un solo lugar.',
};

export default function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="es">
      <body>
        <div className="page">
          <div className="shell">
            <TopBar />
            <main>{children}</main>
          </div>
        </div>
      </body>
    </html>
  );
}
