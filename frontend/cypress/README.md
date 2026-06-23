# Cypress — Pruebas End-to-End

## ¿Qué es Cypress?

Cypress es un framework de testing end-to-end (E2E) que corre en el navegador. Permite simular acciones de usuario reales: hacer clic, escribir texto, navegar páginas, enviar formularios, etc., y verificar que la aplicación responda correctamente.

A diferencia de herramientas como Selenium, Cypress corre dentro del mismo event loop que la aplicación, lo que lo hace más rápido y confiable.

## ¿Para qué sirve?

- **Probar flujos completos** — registro → login → crear curso → agregar módulos → completar lecciones → rendir quiz
- **Detectar regresiones** — verificar que un cambio no rompió funcionalidad existente
- **Automatizar lo que harías a mano** — en lugar de probar todo manualmente cada vez, Cypress lo hace en segundos
- **Depurar con evidencia** — captura screenshots y video de cada paso cuando un test falla

## Cómo correr los tests

### Abrir la interfaz visual (recomendado para aprender)

```bash
cd frontend
npm run cypress:open
```

Se abre una ventana con el listado de tests. Hacé clic en uno para verlo ejecutar paso a paso en un navegador.

### Ejecutar en terminal (modo headless)

```bash
cd frontend
npm run cypress:run
```

Corre todos los tests y muestra el resultado en la terminal.

## Requisitos

- El proyecto debe estar corriendo (`docker-compose up`)
- El frontend accesible en `http://localhost:3001`

## Estructura

```
cypress/
├── e2e/               # Tests (archivos .cy.ts)
│   ├── login.cy.ts
│   ├── catalog.cy.ts
│   └── api-health.cy.ts
├── support/
│   ├── e2e.ts         # Configuración global (se ejecuta antes de cada test)
│   └── commands.ts    # Comandos personalizados (ej: cy.login())
├── index.d.ts         # Tipos TypeScript para comandos personalizados
├── cypress.config.ts  # Configuración de Cypress
└── README.md
```

## Escribir tu primer test

Creá un archivo en `cypress/e2e/` con extensión `.cy.ts`. Ejemplo:

```ts
describe('Mi primer test', () => {
  it('visita el dashboard', () => {
    cy.visit('/dashboard');
    cy.contains('Cursos').should('be.visible');
  });
});
```

### Comandos útiles

| Comando | Qué hace |
|---|---|
| `cy.visit('/ruta')` | Navega a una URL |
| `cy.get('selector')` | Busca un elemento por CSS |
| `cy.contains('texto')` | Busca un elemento que contenga texto |
| `.type('valor')` | Escribe en un input |
| `.click()` | Hace clic |
| `.should('be.visible')` | Verifica que sea visible |
| `cy.request('GET', '/api/...')` | Hace una llamada HTTP directa |

### Comando personalizado: login

```ts
cy.login('email@test.com', 'mipassword');
```

> **Nota:** El comando `login` asume que hay inputs con `name="email"` y `name="password"` y un `button[type="submit"]`. Si el formulario cambia, hay que actualizar `cypress/support/commands.ts`.

## Debugging

- Si un test falla, Cypress toma un screenshot automático en `cypress/screenshots/`
- En la interfaz visual podés pasar el mouse por cada paso del test y ver el estado del DOM en ese momento
- Usá `cy.pause()` dentro de un test para pausar la ejecución e inspeccionar manualmente

## Consejos

1. **Corré los tests existentes primero** para verificar que todo funciona
2. **Copiá un test existente** como plantilla para crear uno nuevo
3. **Probá flujos críticos** — login, crear curso, completar lección, rendir quiz
4. **No tests dependientes** — cada test debe poder correr solo, no dependas del estado que dejó otro test
5. **Usá `cy.request()` para limpiar datos** — en un `beforeEach` podés crear/borrar datos vía API para que el test empiece en un estado conocido
