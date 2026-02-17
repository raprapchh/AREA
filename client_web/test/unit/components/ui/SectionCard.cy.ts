import SectionCard from '@/components/ui/SectionCard.vue'

describe('SectionCard Component', () => {
  it('renders section content', () => {
    cy.mount(SectionCard, {
      slots: {
        default: '<p>Section content</p>'
      }
    })

    cy.get('.section').should('exist')
    cy.get('.section-body').should('contain', 'Section content')
  })

  it('displays title when provided', () => {
    cy.mount(SectionCard, {
      props: {
        title: 'Section Title'
      },
      slots: {
        default: '<p>Content</p>'
      }
    })

    cy.get('.section-title').should('contain', 'Section Title')
  })

  it('does not display title header when title not provided and no actions', () => {
    cy.mount(SectionCard, {
      slots: {
        default: '<p>Content</p>'
      }
    })

    cy.get('.section-header').should('not.exist')
  })

  it('displays actions slot', () => {
    cy.mount(SectionCard, {
      props: {
        title: 'Section Title'
      },
      slots: {
        default: '<p>Content</p>',
        actions: '<button>Action</button>'
      }
    })

    cy.get('.section-actions').should('contain', 'Action')
  })

  it('displays header when actions provided even without title', () => {
    cy.mount(SectionCard, {
      slots: {
        default: '<p>Content</p>',
        actions: '<button>Action</button>'
      }
    })

    cy.get('.section-header').should('exist')
    cy.get('.section-actions').should('contain', 'Action')
  })

  it('displays footer slot when provided', () => {
    cy.mount(SectionCard, {
      slots: {
        default: '<p>Content</p>',
        footer: '<button>Footer Action</button>'
      }
    })

    cy.get('.section-footer').should('contain', 'Footer Action')
  })

  it('does not display footer when slot not provided', () => {
    cy.mount(SectionCard, {
      slots: {
        default: '<p>Content</p>'
      }
    })

    cy.get('.section-footer').should('not.exist')
  })
})

