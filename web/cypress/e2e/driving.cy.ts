describe('Driving', () => {
  it('moves forward and stops ticking after the pause request', () => {
    const ui = Cypress.config('baseUrl') || 'http://127.0.0.1:5173'
    const backend = Cypress.expose('apiUrl') || 'http://127.0.0.1:8080'

    cy.visit(ui)
    cy.request(`${backend}/api/world`).then(({ body: start }) => {
      cy.get('body').trigger('keydown', { key: 'w' })
      cy.wait(50)
      cy.get('body').trigger('keyup', { key: 'w' })
      cy.request(`${backend}/api/world`).then(({ body: driven }) => {
        expect(driven.car.y).to.be.lessThan(start.car.y)
        expect(driven.car.x).to.equal(start.car.x)
        cy.request('POST', `${backend}/api/pause`).its('status').should('equal', 204)
        cy.intercept('POST', '**/api/pause').as('uiPause')
        cy.contains('button', 'Menu').click()
        cy.contains('button', 'Pause simulation').click()
        cy.wait('@uiPause').its('response.statusCode').should('equal', 204)
        cy.request(`${backend}/api/world`).then(({ body: paused }) => {
          cy.wait(50)
          cy.request(`${backend}/api/world`).its('body.tick').should('equal', paused.tick)
        })
      })
    })
  })
})
