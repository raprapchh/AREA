/// <reference types="cypress" />

describe('Création d\'AREA', () => {
  beforeEach(() => {
    cy.visit('/create')
  })

  it('redirige vers /auth si non connecté', () => {
    cy.url().should('include', '/auth')
  })

  describe('Avec authentification simulée', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'fake-token-for-testing')
      cy.visit('/create')
    })

    it('affiche le titre et la description', () => {
      cy.contains('h1', 'Composer une nouvelle AREA').should('be.visible')
      cy.contains('Assemble une').should('be.visible')
      cy.contains('Action').should('be.visible')
      cy.contains('Réaction').should('be.visible')
    })

    it('affiche le stepper avec les 3 étapes', () => {
      cy.contains('.step', '1').should('be.visible')
      cy.contains('.step', 'Action').should('be.visible')
      cy.contains('.step', '2').should('be.visible')
      cy.contains('.step', 'Réaction').should('be.visible')
      cy.contains('.step', '3').should('be.visible')
      cy.contains('.step', 'Détails').should('be.visible')
    })

    it('démarre à l\'étape 1 (Action)', () => {
      cy.contains('.step', '1').should('have.class', 'active')
      cy.contains('h2', 'Choisir l\'Action').should('be.visible')
    })

    it('affiche une barre de recherche pour les actions', () => {
      cy.get('input[placeholder*="Rechercher une action"]').should('be.visible')
    })

    it('affiche le bouton "Retour" désactivé à la première étape', () => {
      cy.contains('button', 'Retour').should('be.disabled')
    })

    it('affiche le bouton "Suivant" désactivé si aucune action sélectionnée', () => {
      cy.contains('button', 'Suivant').should('be.disabled')
    })

    it('affiche le badge "Complète les étapes"', () => {
      cy.contains('.badge', 'Complète les étapes').should('be.visible')
    })

    it('peut rechercher dans les actions', () => {
      cy.get('input[placeholder*="Rechercher une action"]').type('GitHub')
      cy.get('input[placeholder*="Rechercher une action"]').should('have.value', 'GitHub')
    })

    it('affiche un message de chargement au début', () => {
      cy.visit('/create')
      cy.contains('Chargement...').should('exist')
    })
  })

  describe('Navigation entre les étapes (avec mock)', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'fake-token-for-testing')
      
      cy.intercept('GET', '**/api/services', {
        statusCode: 200,
        body: [
          {
            id: 'github',
            name: 'github',
            display_name: 'GitHub',
            description: 'Service de gestion de code',
            icon_url: '/icons/github.png',
            is_active: true,
            created_at: '2024-01-01T00:00:00Z',
            updated_at: '2024-01-01T00:00:00Z'
          },
          {
            id: 'discord',
            name: 'discord',
            display_name: 'Discord',
            description: 'Service de messagerie',
            icon_url: '/icons/discord.png',
            is_active: true,
            created_at: '2024-01-01T00:00:00Z',
            updated_at: '2024-01-01T00:00:00Z'
          }
        ]
      }).as('getServices')

      cy.intercept('GET', '**/api/actions', {
        statusCode: 200,
        body: [
          {
            id: 'github_push',
            service_id: 'github',
            name: 'push',
            display_name: 'Push sur un dépôt',
            description: 'Se déclenche à chaque push',
            is_active: true,
            created_at: '2024-01-01T00:00:00Z',
            updated_at: '2024-01-01T00:00:00Z'
          }
        ]
      }).as('getActions')

      cy.intercept('GET', '**/api/reactions', {
        statusCode: 200,
        body: [
          {
            id: 'discord_message',
            service_id: 'discord',
            name: 'send_message',
            display_name: 'Envoyer un message',
            description: 'Envoie un message dans un canal',
            is_active: true,
            created_at: '2024-01-01T00:00:00Z',
            updated_at: '2024-01-01T00:00:00Z'
          }
        ]
      }).as('getReactions')

      cy.visit('/create')
      cy.wait('@getServices')
    })

    it('affiche les services disponibles', () => {
      cy.contains('.svc-title', 'GitHub').should('be.visible')
      cy.contains('.svc-title', 'Discord').should('be.visible')
    })

    it('ouvre une modale quand on clique sur un service', () => {
      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.get('.modal').should('be.visible')
      cy.contains('h3', 'GitHub').should('be.visible')
    })

    it('affiche les actions du service dans la modale', () => {
      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').should('be.visible')
    })

    it('peut sélectionner une action', () => {
      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button.tile', 'Push sur un dépôt').should('have.class', 'selected')
    })

    it('affiche les paramètres après sélection d\'une action', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      }).as('getActionParams')

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.wait('@getActionParams')
      cy.contains('button', 'Valider').should('be.visible')
    })

    it('peut avancer à l\'étape 2 après sélection et validation d\'action', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      }).as('getActionParams')

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.wait('@getActionParams')
      cy.contains('button', 'Valider').click()
      
      cy.get('.modal').should('not.exist')
      cy.contains('button', 'Suivant').click()
      
      cy.contains('.step', '2').should('have.class', 'active')
      cy.contains('h2', 'Choisir la Réaction').should('be.visible')
    })

    it('peut revenir à l\'étape 1 depuis l\'étape 2', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.contains('button', 'Retour').should('not.be.disabled')
      cy.contains('button', 'Retour').click()
      
      cy.contains('.step', '1').should('have.class', 'active')
    })

    it('peut compléter le flux jusqu\'à l\'étape 3', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.contains('.step', '3').should('have.class', 'active')
      cy.contains('h2', 'Détails & résumé').should('be.visible')
    })

    it('affiche le résumé à l\'étape 3', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.contains('h3', 'Action').should('be.visible')
      cy.contains('h3', 'Réaction').should('be.visible')
      cy.contains('.summary-title', 'GitHub').should('be.visible')
      cy.contains('.summary-title', 'Discord').should('be.visible')
    })

    it('peut remplir le nom de l\'AREA', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.get('input[placeholder*="Nom de votre AREA"]').type('Mon AREA de test')
      cy.get('input[placeholder*="Nom de votre AREA"]').should('have.value', 'Mon AREA de test')
    })

    it('peut remplir la description de l\'AREA', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.get('input[placeholder*="Description"]').type('Description de test')
      cy.get('input[placeholder*="Description"]').should('have.value', 'Description de test')
    })

    it('affiche le badge "Prêt à créer" quand tout est rempli', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.get('input[placeholder*="Nom de votre AREA"]').type('Mon AREA')
      
      cy.contains('.badge', 'Prêt à créer').should('be.visible')
      cy.contains('.badge', 'Prêt à créer').should('have.class', 'ok')
    })

    it('le bouton "Créer l\'AREA" est activé quand tout est prêt', () => {
      cy.intercept('GET', '**/api/actions/github_push/params', {
        statusCode: 200,
        body: { parameters: [] }
      })
      cy.intercept('GET', '**/api/reactions/discord_message/params', {
        statusCode: 200,
        body: { parameters: [] }
      })

      cy.contains('.svc-service-tile', 'GitHub').click()
      cy.wait('@getActions')
      cy.contains('button.tile', 'Push sur un dépôt').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.wait('@getReactions')
      cy.contains('.svc-service-tile', 'Discord').click()
      cy.contains('button.tile', 'Envoyer un message').click()
      cy.contains('button', 'Valider').click()
      cy.contains('button', 'Suivant').click()
      
      cy.get('input[placeholder*="Nom de votre AREA"]').type('Mon AREA')
      
      cy.contains('button', 'Créer l\'AREA').should('not.be.disabled')
    })
  })
})
