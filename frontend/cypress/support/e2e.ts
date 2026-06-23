/// <reference types="cypress" />

import './commands';

beforeEach(() => {
  cy.clearCookies();
  cy.clearLocalStorage();
});

Cypress.on('uncaught:exception', (err) => {
  // Ignore React hydration mismatches (caused by getSession() during SSR vs client rendering)
  if (err.message.includes('Hydration failed') || err.message.includes('hydration mismatch')) {
    return false;
  }
});
