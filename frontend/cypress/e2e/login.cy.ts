describe('Login', () => {
  it('rechaza credenciales inválidas vía API', () => {
    cy.request({
      method: 'POST',
      url: '/api/v1/auth/login',
      body: { email: 'invalido@test.com', password: 'wrongpass' },
      failOnStatusCode: false,
    }).then((res) => {
      expect(res.status).to.eq(401);
    });
  });

  it('muestra error visual con credenciales inválidas', () => {
    cy.visit('/login');
    cy.get('input[name="email"]').type('invalido@test.com');
    cy.get('input[name="password"]').type('wrongpass');
    cy.get('button[type="submit"]').click();
    // espera a que aparezca un mensaje de error en el DOM
    cy.get('.error', { timeout: 10000 }).should('exist');
  });
});
