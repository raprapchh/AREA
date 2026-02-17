/// <reference types="cypress" />

describe('Page d\'authentification', () => {
  beforeEach(() => {
    cy.visit('/auth')
  })

  it('affiche la page de connexion par défaut', () => {
    cy.contains('h1', 'AREA').should('be.visible')
    cy.contains('Action – Réaction').should('be.visible')
    cy.contains('button', 'Connexion').should('have.class', 'active')
    cy.get('input[type="email"]').should('be.visible')
    cy.get('input[type="password"]').should('be.visible')
    cy.contains('button[type="submit"]', 'Se connecter').should('be.visible')
  })

  it('affiche les boutons OAuth', () => {
    cy.contains('button', 'Continuer avec Google').should('be.visible')
    cy.contains('button', 'Continuer avec GitHub').should('be.visible')
  })

  it('bascule vers le mode inscription', () => {
    cy.contains('button', 'Inscription').click()
    cy.contains('button', 'Inscription').should('have.class', 'active')
    cy.contains('label', 'Nom d\'utilisateur').should('be.visible')
    cy.contains('label', 'Prénom').should('be.visible')
    cy.contains('label', 'Nom').should('be.visible')
    cy.contains('label', 'Confirmer le mot de passe').should('be.visible')
    cy.contains('button[type="submit"]', 'Créer le compte').should('be.visible')
  })

  it('affiche une erreur si les champs sont vides', () => {
    cy.contains('button[type="submit"]', 'Se connecter').click()
    cy.get('input[type="email"]:invalid').should('exist')
  })

  it('remplit le formulaire de connexion', () => {
    cy.get('input[type="email"]').type('test@example.com')
    cy.get('input[type="password"]').type('password123')
    cy.get('input[type="email"]').should('have.value', 'test@example.com')
    cy.get('input[type="password"]').should('have.value', 'password123')
  })

  it('remplit le formulaire d\'inscription', () => {
    cy.contains('button', 'Inscription').click()
    cy.get('input[autocomplete="username"]').type('johndoe')
    cy.get('input[autocomplete="given-name"]').type('John')
    cy.get('input[autocomplete="family-name"]').type('Doe')
    cy.get('input[type="email"]').type('john@example.com')
    cy.get('input[autocomplete="current-password"]').type('Password123!')
    cy.get('input[autocomplete="new-password"]').type('Password123!')
    cy.get('input[autocomplete="username"]').should('have.value', 'johndoe')
    cy.get('input[type="email"]').should('have.value', 'john@example.com')
  })

  it('affiche le bouton de basculement du thème', () => {
    cy.get('.top-controls').should('be.visible')
  })
})