import AppletCard from '@/components/ui/AppletCard.vue'
import type { Area } from '@/services/api'

const mockArea: Area = {
  id: '1',
  name: 'Test Area',
  description: 'Test description',
  is_active: true,
  trigger_count: 5,
  action: {
    id: 'action-1',
    display_name: 'Test Action',
    service: 'test-service'
  },
  reaction: {
    id: 'reaction-1',
    display_name: 'Test Reaction',
    service: 'test-service'
  }
}

const mockInactiveArea: Area = {
  ...mockArea,
  id: '2',
  name: 'Inactive Area',
  is_active: false,
  trigger_count: 0
}

describe('AppletCard Component', () => {
  it('renders area information', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.title').should('contain', 'Test Area')
    cy.get('.description').should('contain', 'Test description')
  })

  it('displays active status correctly', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.status.active').should('contain', 'Actif')
  })

  it('displays inactive status correctly', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockInactiveArea
      }
    })

    cy.get('.status').should('not.have.class', 'active').and('contain', 'Inactif')
  })

  it('displays action and reaction names', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.meta-item').contains('Action:').parent().should('contain', 'Test Action')
    cy.get('.meta-item').contains('Réaction:').parent().should('contain', 'Test Reaction')
  })

  it('displays trigger count', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.meta-item').contains('Déclenchements:').parent().should('contain', '5')
  })

  it('shows N/A when action is missing', () => {
    cy.mount(AppletCard, {
      props: {
        area: {
          ...mockArea,
          action: undefined
        }
      }
    })

    cy.get('.meta-item').contains('Action:').parent().should('contain', 'N/A')
  })

  it('shows N/A when reaction is missing', () => {
    cy.mount(AppletCard, {
      props: {
        area: {
          ...mockArea,
          reaction: undefined
        }
      }
    })

    cy.get('.meta-item').contains('Réaction:').parent().should('contain', 'N/A')
  })

  it('emits toggle event when activate/deactivate button clicked', () => {
    const onToggle = cy.stub().as('toggleHandler')
    cy.mount(AppletCard, {
      props: {
        area: mockArea,
        onToggle
      }
    })

    cy.get('.action-btn.active').click()
    cy.get('@toggleHandler').should('have.been.calledOnce')
    cy.get('@toggleHandler').should('have.been.calledWith', mockArea)
  })

  it('emits delete event when delete button clicked', () => {
    const onDelete = cy.stub().as('deleteHandler')
    cy.mount(AppletCard, {
      props: {
        area: mockArea,
        onDelete
      }
    })

    cy.get('.action-btn.danger').click()
    cy.get('@deleteHandler').should('have.been.calledOnce')
    cy.get('@deleteHandler').should('have.been.calledWith', mockArea)
  })

  it('emits trigger event when test button clicked', () => {
    const onTrigger = cy.stub().as('triggerHandler')
    cy.mount(AppletCard, {
      props: {
        area: mockArea,
        onTrigger
      }
    })

    cy.get('.action-btn.trigger').click()
    cy.get('@triggerHandler').should('have.been.calledOnce')
    cy.get('@triggerHandler').should('have.been.calledWith', mockArea)
  })

  it('emits view-params event when info button clicked', () => {
    const onViewParams = cy.stub().as('viewParamsHandler')
    cy.mount(AppletCard, {
      props: {
        area: mockArea,
        onViewParams
      }
    })

    cy.get('.icon-info').click()
    cy.get('@viewParamsHandler').should('have.been.calledOnce')
    cy.get('@viewParamsHandler').should('have.been.calledWith', mockArea)
  })

  it('displays correct button text for active area', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.action-btn.active').should('contain', 'Désactiver')
  })

  it('displays correct button text for inactive area', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockInactiveArea
      }
    })

    cy.get('.action-btn').contains('Activer').should('exist')
  })

  it('has proper accessibility attributes', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.tile').should('have.attr', 'role', 'listitem')
    cy.get('.status').should('have.attr', 'role', 'status')
    cy.get('.actions').should('have.attr', 'role', 'group')
  })

  it('does not display description when missing', () => {
    cy.mount(AppletCard, {
      props: {
        area: {
          ...mockArea,
          description: undefined
        }
      }
    })

    cy.get('.description').should('not.exist')
  })

  it('applies 3D transform on mouse move', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.tile')
      .trigger('mouseenter')
      .trigger('mousemove', { clientX: 100, clientY: 100 })

    cy.get('.tile').should('have.attr', 'style').and('include', 'perspective')
  })

  it('resets transform on mouse leave', () => {
    cy.mount(AppletCard, {
      props: {
        area: mockArea
      }
    })

    cy.get('.tile')
      .trigger('mouseenter')
      .trigger('mousemove', { clientX: 100, clientY: 100 })
      .trigger('mouseleave')

    cy.get('.tile').should('have.attr', 'style').and('include', 'rotateX(0deg)')
  })
})

