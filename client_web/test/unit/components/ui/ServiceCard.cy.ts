import ServiceCard from '@/components/ui/ServiceCard.vue'

const mockService = {
  id: '1',
  name: 'google',
  display_name: 'Google',
  description: 'Connect your Google services',
  icon_url: '/icons/google.png'
}

describe('ServiceCard Component', () => {
  it('renders service information', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService
      }
    })

    cy.get('.service h3').should('contain', 'Google')
    cy.get('.service .description').should('contain', 'Connect your Google services')
  })

  it('displays service icon', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService
      }
    })

    cy.get('.service .icon img')
      .should('have.attr', 'src')
      .and('include', '/icons/google.png')
  })

  it('shows connect button when not connected', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: false
      }
    })

    cy.get('.subscribe-btn').should('exist').and('contain', 'Connecter')
  })

  it('shows disconnect button when connected (non-oauth)', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: true,
        oauth: false
      }
    })

    cy.get('.unsubscribe-btn').should('exist').and('contain', 'Déconnecter')
  })

  it('shows connected text when oauth and cannot disconnect', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: true,
        oauth: true,
        canDisconnect: false
      }
    })

    cy.get('.connected-text').should('exist').and('contain', 'Connecté')
    cy.get('.unsubscribe-btn').should('not.exist')
  })

  it('emits subscribe event when connect button clicked', () => {
    const onSubscribe = cy.stub().as('subscribeHandler')
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: false,
        onSubscribe
      }
    })

    cy.get('.subscribe-btn').click()
    cy.get('@subscribeHandler').should('have.been.calledOnceWith', '1')
  })

  it('emits unsubscribe event when disconnect button clicked', () => {
    const onUnsubscribe = cy.stub().as('unsubscribeHandler')
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: true,
        oauth: false,
        onUnsubscribe
      }
    })

    cy.get('.unsubscribe-btn').click()
    cy.get('@unsubscribeHandler').should('have.been.calledOnceWith', '1')
  })

  it('displays initials when image fails to load', () => {
    const badService = {
      ...mockService,
      icon_url: '/nonexistent.png'
    }

    cy.mount(ServiceCard, {
      props: {
        service: badService
      }
    })

    cy.get('.service .icon img').should('exist')
    cy.get('.service .icon img').trigger('error')
    cy.wait(200)
    
    cy.get('.service .icon').within(() => {
      cy.get('.mark').should('exist').and('contain', 'GO')
    })
  })

  it('stops propagation on button clicks', () => {
    const onClick = cy.stub().as('clickHandler')
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: false
      },
      attrs: {
        onClick
      }
    })

    cy.get('.subscribe-btn').click()
    // The card click should not fire when button is clicked
    cy.get('@clickHandler').should('not.have.been.called')
  })

  it('shows disconnect button for oauth when can disconnect', () => {
    cy.mount(ServiceCard, {
      props: {
        service: mockService,
        isConnected: true,
        oauth: true,
        canDisconnect: true
      }
    })

    cy.get('.unsubscribe-btn').should('exist').and('contain', 'Déconnecter')
  })
})
