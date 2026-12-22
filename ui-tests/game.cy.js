describe('driving UI, telemetry, and dyno editor', () => {
  it('supports driving and editing a dyno map', () => {
    cy.visit('/')
    cy.get('#board svg').should('be.visible')
    cy.get('details summary').click()
    cy.get('#dyno-points tr').should('have.length', 9)
    cy.get('#dyno-sliders input[type=range]').should('have.length', 8)
    cy.get('#dyno-points tr').eq(5).find('input').eq(1).should('have.value', '340')

    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keydown', { key: 'e', code: 'KeyE', bubbles: true })))
    cy.get('#gear').should('have.text', '2')

    cy.get('#dyno-sliders input[data-rpm="5000"]').then($slider => {
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set
      setter.call($slider[0], '500')
      $slider[0].dispatchEvent(new Event('input', { bubbles: true }))
      $slider[0].dispatchEvent(new Event('change', { bubbles: true }))
    })
    cy.get('#dyno-points tr').eq(5).find('input').eq(1).should('have.value', '500')
    cy.get('#dyno-chart').should('contain.text', '351 hp')
    cy.get('#dyno-status').should('have.text', 'Unsaved changes')
    cy.get('#dyno-save').click()
    cy.get('#dyno-status').should('have.text', 'Dyno map saved')
    cy.request('/api/world').its('body.dynoMap').should(points => {
      expect(points).to.deep.include({ rpm: 5000, torque: 500 })
    })

    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keydown', { key: 'w', code: 'KeyW', bubbles: true })))
    cy.wait(300)
    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keyup', { key: 'w', code: 'KeyW', bubbles: true })))
    cy.request('/api/world').its('body').should(world => {
      expect(world.car.speed).to.be.greaterThan(0)
      expect(world.car.vehicleMassKg).to.equal(1170)
    })
    cy.get('#torque-calculation').should('contain.text', '4.083')
    cy.get('#net-force-calculation').should('contain.text', 'N −')
  })
})
