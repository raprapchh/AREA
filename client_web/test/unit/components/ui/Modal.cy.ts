import Modal from '@/components/ui/Modal.vue'

describe('Modal Component', () => {
  it('renders modal content', () => {
    cy.mount(Modal, {
      slots: {
        default: '<p>Modal content</p>'
      }
    })

    cy.get('.modal-card').should('be.visible')
    cy.get('.modal-body').should('contain', 'Modal content')
  })

  it('displays title slot', () => {
    cy.mount(Modal, {
      slots: {
        title: '<h3>Modal Title</h3>'
      }
    })

    cy.get('.modal-title').should('contain', 'Modal Title')
  })

  it('displays header-left slot', () => {
    cy.mount(Modal, {
      slots: {
        'header-left': '<button>Back</button>'
      }
    })

    cy.get('.modal-left-actions').should('contain', 'Back')
  })

  it('displays header-actions slot', () => {
    cy.mount(Modal, {
      slots: {
        'header-actions': '<button>Action</button>'
      }
    })

    cy.get('.modal-actions').should('contain', 'Action')
  })

  it('displays search slot', () => {
    cy.mount(Modal, {
      slots: {
        search: '<input type="search" />'
      }
    })

    cy.get('.modal-search').should('exist')
    cy.get('.modal-search input[type="search"]').should('exist')
  })

  it('displays footer slot', () => {
    cy.mount(Modal, {
      slots: {
        footer: '<button>Save</button>'
      }
    })

    cy.get('.modal-footer').should('contain', 'Save')
  })

  it('does not display search section when slot not provided', () => {
    cy.mount(Modal, {
      slots: {
        default: '<p>Content</p>'
      }
    })

    cy.get('.modal-search').should('not.exist')
  })

  it('does not display footer when slot not provided', () => {
    cy.mount(Modal, {
      slots: {
        default: '<p>Content</p>'
      }
    })

    cy.get('.modal-footer').should('not.exist')
  })

  it('displays close button', () => {
    cy.mount(Modal)

    cy.get('button:contains("Fermer")').should('exist')
  })

  it('emits close event when close button clicked', () => {
    const onClose = cy.stub().as('closeHandler')
    cy.mount(Modal, {
      props: {
        onClose
      }
    })

    cy.get('button:contains("Fermer")').click()
    cy.get('@closeHandler').should('have.been.calledOnce')
  })

  it('emits close event when overlay clicked', () => {
    const onClose = cy.stub().as('closeHandler')
    cy.mount(Modal, {
      props: {
        onClose
      }
    })

    cy.get('.modal-overlay').click(0, 0)
    cy.get('@closeHandler').should('have.been.calledOnce')
  })

  it('does not close when modal card clicked', () => {
    const onClose = cy.stub().as('closeHandler')
    cy.mount(Modal, {
      props: {
        onClose
      }
    })

    cy.get('.modal-card').click()
    cy.get('@closeHandler').should('not.have.been.called')
  })

  it('emits close event when ESC key pressed', () => {
    const onClose = cy.stub().as('closeHandler')
    cy.mount(Modal, {
      props: {
        onClose
      }
    })

    cy.get('.modal-overlay').trigger('keydown', { key: 'Escape', code: 'Escape', keyCode: 27 })
    cy.get('@closeHandler').should('have.been.calledOnce')
  })

  it('has proper accessibility attributes', () => {
    cy.mount(Modal, {
      slots: {
        title: '<h3>Modal Title</h3>'
      }
    })

    cy.get('.modal-overlay')
      .should('have.attr', 'role', 'dialog')
      .and('have.attr', 'aria-modal', 'true')
      .and('have.attr', 'aria-labelledby')
  })

  it('prevents body scroll when mounted', () => {
    cy.mount(Modal)

    cy.get('body').should('have.css', 'overflow', 'hidden')
  })

  it('restores body scroll when unmounted', () => {
    cy.mount(Modal).then(({ wrapper }) => {
      wrapper.unmount()
      cy.get('body').should('have.css', 'overflow', '')
    })
  })
})

