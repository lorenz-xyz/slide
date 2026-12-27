describe('UI behavior', () => {
  const backend = Cypress.expose('apiUrl')
  beforeEach(() => {
    cy.request('POST', `${backend}/api/reset`)
    cy.visit('/')
    cy.get('#board').should('exist')
  })

  it('closes the menu with Escape', () => {
    cy.contains('button', 'Menu').click()
    cy.get('[role=dialog]').should('exist')
    cy.get('body').trigger('keydown', { key: 'Escape' })
    cy.get('[role=dialog]').should('not.exist')
  })

  it('keeps unsaved dyno edits while polling and saves them', () => {
    cy.contains('summary', 'Developer menu').click()
    cy.get('[aria-label="Torque point 2"]').type('{selectall}150')
    cy.get('#dyno-status').should('have.text', 'Unsaved changes')
    cy.wait(300)
    cy.get('[aria-label="Torque point 2"]').should('have.value', '150')
    cy.get('#dyno-save').click()
    cy.get('#dyno-status').should('have.text', 'Dyno map saved')
    cy.get('[aria-label="Torque point 2"]').should('have.value', '150')
    cy.request(`${backend}/api/world`).its('body.dynoMap.1.torque').should('equal', 150)
  })

  it('stops polling on pause and resumes on reset', () => {
    cy.contains('button', 'Menu').click()
    cy.contains('button', 'Pause simulation').click()
    cy.get('#status').invoke('text').then(paused => {
      cy.wait(300)
      cy.get('#status').should('have.text', paused)
    })
    cy.contains('button', 'Menu').click()
    cy.contains('button', 'Reset simulation').click()
    cy.get('#status').invoke('text').then(first => {
      cy.wait(300)
      cy.get('#status').invoke('text').should('not.equal', first)
    })
  })
})
