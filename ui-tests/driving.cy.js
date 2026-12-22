describe('driving', () => {
  it('moves the car and displays rear tire force calculations', () => {
    cy.visit('/')
    cy.get('#board svg').should('be.visible')
    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keydown', { key: 'w', code: 'KeyW', bubbles: true })))
    cy.wait(300)
    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keyup', { key: 'w', code: 'KeyW', bubbles: true })))
    cy.request('/api/world').its('body').should(world => {
      expect(world.car.speed).to.be.greaterThan(0)
      expect(world.car.vehicleMassKg).to.equal(1170)
    })
    cy.get('details summary').click()
    cy.get('#torque-calculation').should('contain.text', '4.083')
    cy.get('#net-force-calculation').should('contain.text', 'N −')
  })
})
