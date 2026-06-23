describe('Health checks', () => {
  it('API gateway responde', () => {
    cy.request('/api/v1/courses').then((res) => {
      expect(res.status).to.eq(200);
      expect(res.body).to.be.an('array');
    });
  });
});
