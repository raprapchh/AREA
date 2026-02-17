import StickyBar from '@/components/ui/StickyBar.vue'

describe('StickyBar Component', () => {
  it('renders sticky bar', () => {
    cy.mount(StickyBar)

    cy.get('.sticky').should('exist')
    cy.get('.sticky-inner').should('exist')
  })

  it('displays left slot content', () => {
    cy.mount(StickyBar, {
      slots: {
        left: '<span>Left content</span>'
      }
    })

    cy.get('.left').should('contain', 'Left content')
  })

  it('displays right slot content', () => {
    cy.mount(StickyBar, {
      slots: {
        right: '<button>Right button</button>'
      }
    })

    cy.get('.right').should('contain', 'Right button')
  })

  it('displays both slots', () => {
    cy.mount(StickyBar, {
      slots: {
        left: '<span>Left</span>',
        right: '<button>Right</button>'
      }
    })

    cy.get('.left').should('contain', 'Left')
    cy.get('.right').should('contain', 'Right')
  })

  it('is positioned fixed at bottom', () => {
    cy.mount(StickyBar)

    cy.get('.sticky').should('have.css', 'position', 'fixed')
  })
})

