import EmptyState from '@/components/ui/EmptyState.vue'

describe('EmptyState Component', () => {
  it('renders with default slots', () => {
    cy.mount(EmptyState)

    cy.get('.empty .title').should('contain', 'Aucun élément')
    cy.get('.empty .subtitle').should('contain', 'Commencez par créer votre premier élément.')
  })

  it('renders with custom title slot', () => {
    cy.mount(EmptyState, {
      slots: {
        title: 'Aucun service trouvé'
      }
    })

    cy.get('.empty .title').should('contain', 'Aucun service trouvé')
  })

  it('renders with custom subtitle slot', () => {
    cy.mount(EmptyState, {
      slots: {
        subtitle: 'Veuillez ajouter un service pour continuer'
      }
    })

    cy.get('.empty .subtitle').should('contain', 'Veuillez ajouter un service pour continuer')
  })

  it('renders icon slot when provided', () => {
    cy.mount(EmptyState, {
      slots: {
        icon: '<div class="test-icon">📦</div>'
      }
    })

    cy.get('.empty .icon .test-icon').should('exist').and('contain', '📦')
  })

  it('renders actions slot when provided', () => {
    cy.mount(EmptyState, {
      slots: {
        actions: '<button class="test-btn">Add Item</button>'
      }
    })

    cy.get('.empty .actions .test-btn').should('exist').and('contain', 'Add Item')
  })

  it('renders all custom slots together', () => {
    cy.mount(EmptyState, {
      slots: {
        icon: '<span class="custom-icon">🎨</span>',
        title: 'Custom Title',
        subtitle: 'Custom subtitle text',
        actions: '<button>Action 1</button><button>Action 2</button>'
      }
    })

    cy.get('.empty .icon .custom-icon').should('contain', '🎨')
    cy.get('.empty .title').should('contain', 'Custom Title')
    cy.get('.empty .subtitle').should('contain', 'Custom subtitle text')
    cy.get('.empty .actions button').should('have.length', 2)
  })

  it('has proper text alignment', () => {
    cy.mount(EmptyState)
    cy.get('.empty').should('have.css', 'text-align', 'center')
  })

  it('actions are displayed in flexbox with gap', () => {
    cy.mount(EmptyState, {
      slots: {
        actions: '<button>Button 1</button><button>Button 2</button>'
      }
    })

    cy.get('.empty .actions')
      .should('have.css', 'display', 'flex')
      .and('have.css', 'justify-content', 'center')
  })
})
