describe('Driving', () => {
  it('moves forward and stops ticking after the pause request', () => {
    const server = Cypress.config('baseUrl') || 'http://127.0.0.1:8080'

    cy.visit(server)
    cy.request(`${server}/api/world`).then(({ body: start }) => {
      cy.get('body').trigger('keydown', { key: 'w' })
      cy.wait(50)
      cy.get('body').trigger('keyup', { key: 'w' })
      cy.request(`${server}/api/world`).then(({ body: driven }) => {
        expect(driven.car.y).to.be.lessThan(start.car.y)
        cy.request('POST', `${server}/api/pause`).its('status').should('equal', 204)
        cy.request(`${server}/api/world`).then(({ body: paused }) => {
          cy.wait(50)
          cy.request(`${server}/api/world`).its('body.tick').should('equal', paused.tick)
        })
      })
    })
  })
})
