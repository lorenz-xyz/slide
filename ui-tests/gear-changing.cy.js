describe('gear changing', () => {
  it('upshifts and downshifts with E and Q', () => {
    cy.visit('/')
    cy.get('#gear').should('have.text', '1')
    cy.get('details summary').click()
    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keydown', { key: 'e', code: 'KeyE', bubbles: true })))
    cy.get('#gear').should('have.text', '2')
    cy.document().then(doc => doc.dispatchEvent(new KeyboardEvent('keydown', { key: 'q', code: 'KeyQ', bubbles: true })))
    cy.get('#gear').should('have.text', '1')
  })
})
