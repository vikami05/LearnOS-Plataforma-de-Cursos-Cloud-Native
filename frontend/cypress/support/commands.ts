/// <reference types="cypress" />

Cypress.Commands.add('login', (email: string, password: string) => {
  cy.visit('/login');
  cy.get('input[name="email"]').type(email);
  cy.get('input[name="password"]').type(password);
  cy.get('button[type="submit"]').click();
  cy.url().should('not.include', '/login');
});

Cypress.Commands.add('register', (email: string, password: string, firstName: string, lastName: string, role?: string) => {
  cy.visit('/register');
  cy.get('input[name="first_name"]').type(firstName);
  cy.get('input[name="last_name"]').type(lastName);
  cy.get('input[name="email"]').type(email);
  cy.get('input[name="password"]').type(password);
  if (role) {
    cy.get('select').select(role);
  }
  cy.get('button[type="submit"]').click();
  cy.url().should('not.include', '/register');
});
