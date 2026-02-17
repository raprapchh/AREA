import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'

describe('ConfirmDialog Component', () => {
  it('renders when modelValue is true', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm Action'
      }
    })

    cy.get('.confirm-dialog').should('be.visible')
    cy.get('.dialog-title').should('contain', 'Confirm Action')
  })

  it('does not render when modelValue is false', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: false,
        title: 'Confirm Action'
      }
    })

    cy.get('.confirm-dialog').should('not.exist')
  })

  it('displays title', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Delete Item'
      }
    })

    cy.get('.dialog-title').should('contain', 'Delete Item')
  })

  it('displays message when provided', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Delete Item',
        message: 'Are you sure you want to delete this item?'
      }
    })

    cy.get('.dialog-message').should('contain', 'Are you sure you want to delete this item?')
  })

  it('does not display message when not provided', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm Action'
      }
    })

    cy.get('.dialog-message').should('not.exist')
  })

  it('displays default confirm button text', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm'
      }
    })

    cy.get('.btn.primary, .btn.danger').should('contain', 'Confirmer')
  })

  it('displays custom confirm button text', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Delete',
        confirmText: 'Delete'
      }
    })

    cy.get('.btn.primary, .btn.danger').should('contain', 'Delete')
  })

  it('displays default cancel button text', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm'
      }
    })

    cy.get('.btn.secondary').should('contain', 'Annuler')
  })

  it('displays custom cancel button text', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        cancelText: 'No'
      }
    })

    cy.get('.btn.secondary').should('contain', 'No')
  })

  it('displays info icon by default', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Info'
      }
    })

    cy.get('.dialog-icon.info').should('exist')
  })

  it('displays warning icon for warning type', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Warning',
        type: 'warning'
      }
    })

    cy.get('.dialog-icon.warning').should('exist')
  })

  it('displays danger icon for danger type', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Danger',
        type: 'danger'
      }
    })

    cy.get('.dialog-icon.danger').should('exist')
    cy.get('.btn.danger').should('exist')
  })

  it('emits update:modelValue(false) and cancel when cancel clicked', () => {
    const onUpdateModelValue = cy.stub().as('updateHandler')
    const onCancel = cy.stub().as('cancelHandler')
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        'onUpdate:modelValue': onUpdateModelValue,
        onCancel
      }
    })

    cy.get('.btn.secondary').click()
    cy.get('@updateHandler').should('have.been.calledWith', false)
    cy.get('@cancelHandler').should('have.been.calledOnce')
  })

  it('emits confirm when confirm button clicked', () => {
    const onConfirm = cy.stub().as('confirmHandler')
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        onConfirm
      }
    })

    cy.get('.btn.primary, .btn.danger').first().click()
    cy.get('@confirmHandler').should('have.been.calledOnce')
  })

  it('closes dialog when overlay clicked', () => {
    const onUpdateModelValue = cy.stub().as('updateHandler')
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        'onUpdate:modelValue': onUpdateModelValue
      }
    })

    cy.get('.modal-overlay').click(0, 0)
    cy.get('@updateHandler').should('have.been.calledWith', false)
  })

  it('closes dialog when ESC key pressed', () => {
    const onUpdateModelValue = cy.stub().as('updateHandler')
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        'onUpdate:modelValue': onUpdateModelValue
      }
    })

    cy.get('.modal-overlay').trigger('keydown', { key: 'Escape', code: 'Escape', keyCode: 27 })
    cy.get('@updateHandler').should('have.been.calledWith', false)
  })

  it('shows loading state on confirm button', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm'
      }
    })

    cy.then(({ wrapper }) => {
      const instance = wrapper.vm as any
      if (instance && typeof instance.loading !== 'undefined') {
        instance.loading = true
      }
    })
    cy.wait(50)

    cy.get('.btn.primary, .btn.danger').first().should('contain', 'Chargement')
  })

  it('disables buttons when loading', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm'
      }
    })

    cy.then(({ wrapper }) => {
      const instance = wrapper.vm as any
      if (instance && typeof instance.loading !== 'undefined') {
        instance.loading = true
      }
    })
    cy.wait(50)

    cy.get('.btn').should('be.disabled')
  })

  it('does not close when cancel clicked during loading', () => {
    const onCancel = cy.stub().as('cancelHandler')
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        onCancel
      }
    })

    cy.then(({ wrapper }) => {
      const instance = wrapper.vm as any
      if (instance && typeof instance.loading !== 'undefined') {
        instance.loading = true
      }
    })
    cy.wait(50)

    cy.get('.btn.secondary').click({ force: true })
    cy.get('@cancelHandler').should('not.have.been.called')
  })

  it('has proper accessibility attributes', () => {
    cy.mount(ConfirmDialog, {
      props: {
        modelValue: true,
        title: 'Confirm',
        message: 'Test message'
      }
    })

    cy.get('.confirm-dialog')
      .should('have.attr', 'role', 'alertdialog')
      .and('have.attr', 'aria-modal', 'true')
      .and('have.attr', 'aria-labelledby')
      .and('have.attr', 'aria-describedby')
  })
})

