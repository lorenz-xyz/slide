describe('Turning', () => {
  const ui = Cypress.config('baseUrl') || 'http://localhost:5173'
  const backend = Cypress.expose('apiUrl') || 'http://localhost:8080'

  const turns = [
    { key: 'd', direction: 'right', sign: 1 },
    { key: 'a', direction: 'left', sign: -1 },
  ]

  turns.forEach(({ key, direction, sign }) => {
    it(`turns ${direction} while driving`, () => {
      cy.request('POST', `${backend}/api/reset`).its('status').should('equal', 204)
      cy.visit(ui)
      cy.request(`${backend}/api/world`).then(({ body: start }) => {
        cy.get('body').trigger('keydown', { key: 'w' })
        cy.get('body').trigger('keydown', { key })
        cy.wait(300)
        cy.get('body').trigger('keyup', { key })
        cy.get('body').trigger('keyup', { key: 'w' })
        cy.request(`${backend}/api/world`).then(({ body: turned }) => {
          expect(sign * (turned.car.heading - start.car.heading)).to.be.greaterThan(0)
          expect(sign * (turned.car.x - start.car.x)).to.be.greaterThan(0)
          expect(turned.car.y).to.be.lessThan(start.car.y)
        })
      })
    })
  })
})
