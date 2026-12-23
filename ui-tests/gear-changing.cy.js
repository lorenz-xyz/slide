describe('gear changing', () => {
  it('upshifts and downshifts with E and Q', () => {
    cy.visit('/')
    cy.get('#gear').should('have.text', '1')
    cy.press('e')
    cy.get('#gear').should('have.text', '2')
    cy.press('e')
    cy.get('#gear').should('have.text', '3')
    cy.press('q')
    cy.get('#gear').should('have.text', '2')
  })
})
