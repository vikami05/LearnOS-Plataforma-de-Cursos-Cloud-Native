import { defineConfig } from 'cypress';
import { writeFileSync } from 'fs';

export default defineConfig({
  e2e: {
    baseUrl: 'http://localhost:3001',
    supportFile: 'cypress/support/e2e.ts',
    specPattern: 'cypress/e2e/**/*.cy.ts',
    viewportWidth: 1280,
    viewportHeight: 720,
    video: false,
    screenshotOnRunFailure: true,
    experimentalRunAllSpecs: true,
    setupNodeEvents(on) {
      on('task', {
        saveBuffer({ path, data }: { path: string; data: number[] }) {
          writeFileSync(path, Buffer.from(data));
          return null;
        },
      });
    },
  },
});
