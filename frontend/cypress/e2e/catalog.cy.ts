describe('Catálogo de cursos', () => {
  it('muestra la lista de cursos disponibles', () => {
    cy.visit('/courses');
    cy.contains('Cursos').should('be.visible');
    cy.get('[class*="card"]').should('have.length.at.least', 1);
  });

  it('abre un curso al hacer clic en una tarjeta', () => {
    cy.visit('/courses');
    cy.get('.course-grid a').first().click();
    cy.url().should('match', /\/courses\//);
  });
});
