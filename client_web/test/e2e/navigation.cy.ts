/// <reference types="cypress" />

describe('Navigation de l\'application', () => {
  it('redirige vers /auth quand on visite la page racine', () => {
    cy.visit('/')
    cy.url().should('include', '/auth')
    cy.contains('h1', 'AREA').should('be.visible')
  })

  it('affiche la page d\'authentification', () => {
    cy.visit('/auth')
    cy.url().should('include', '/auth')
    cy.contains('Connexion').should('be.visible')
    cy.contains('Inscription').should('be.visible')
  })

  it('les pages protégées redirigent vers /auth si non connecté', () => {
    const protectedPages = ['/applets', '/services', '/create', '/profile']
    
    protectedPages.forEach(page => {
      cy.visit(page)
      cy.url().should('include', '/auth')
    })
  })

  it('la page connections est accessible sans authentification', () => {
    cy.visit('/connections')
    cy.url().should('include', '/connections')
  })
})
