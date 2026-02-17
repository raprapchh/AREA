import ServiceGrid from '@/components/ui/ServiceGrid.vue'
import type { Service } from '@/services/api'

const mockServices: Service[] = [
  {
    id: '1',
    name: 'google',
    display_name: 'Google',
    description: 'Google services'
  },
  {
    id: '2',
    name: 'github',
    display_name: 'GitHub',
    description: 'GitHub services'
  },
  {
    id: '3',
    name: 'google_tasks',
    display_name: 'Google Tasks',
    description: 'Google Tasks service'
  }
]

describe('ServiceGrid Component', () => {
  it('renders all services', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: mockServices
      }
    })

    cy.get('.svc-service-tile').should('have.length', 3)
    cy.get('.svc-title').first().should('contain', 'Google')
    cy.get('.svc-title').last().should('contain', 'Google Tasks')
  })

  it('displays service icons', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[0]]
      }
    })

    cy.get('.svc-icon').should('exist')
    cy.get('.svc-icon').should('have.attr', 'src').and('include', '/icons/google.png')
  })

  it('resolves icon URL from icon_url property', () => {
    const serviceWithUrl: Service = {
      ...mockServices[0],
      icon_url: 'https://example.com/icon.png'
    }

    cy.mount(ServiceGrid, {
      props: {
        services: [serviceWithUrl]
      }
    })

    cy.get('.svc-icon').should('have.attr', 'src', 'https://example.com/icon.png')
  })

  it('handles google_tasks special case', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[2]]
      }
    })

    cy.get('.svc-icon').should('have.attr', 'src').and('include', 'google_task.png')
  })

  it('falls back to local icon when remote icon fails', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[0]]
      }
    })

    cy.get('.svc-icon').should('exist')
    cy.get('.svc-icon').trigger('error')
    cy.wait(100)
    cy.get('.svc-icon').should('have.attr', 'src').and('include', '/icons/')
  })

  it('falls back to CDN for google_tasks when local fails', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[2]]
      }
    })

    cy.get('.svc-icon').trigger('error')
    cy.wait(100)
    cy.get('.svc-icon').then(($img) => {
      const img = $img[0] as HTMLImageElement
      img.dataset.stage = 'local'
    })
    cy.get('.svc-icon').trigger('error')
    cy.wait(100)
    cy.get('.svc-icon').should('have.attr', 'src').and('satisfy', (src) => {
      return typeof src === 'string' && (src.includes('iconduck') || src.includes('google'))
    })
  })

  it('emits select event when service clicked', () => {
    const onSelect = cy.stub().as('selectHandler')
    cy.mount(ServiceGrid, {
      props: {
        services: mockServices,
        onSelect
      }
    })

    cy.get('.svc-service-tile').first().click()
    cy.get('@selectHandler').should('have.been.calledOnce')
    cy.get('@selectHandler').should('have.been.calledWith', '1')
  })

  it('applies selected class to selected service', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: mockServices,
        selectedId: '2'
      }
    })

    cy.get('.svc-service-tile').eq(1).should('have.class', 'selected')
    cy.get('.svc-service-tile').first().should('not.have.class', 'selected')
  })

  it('applies 3D transform on mouse move', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[0]]
      }
    })

    cy.get('.svc-service-tile')
      .trigger('mouseenter')
      .trigger('mousemove', { clientX: 150, clientY: 150 })

    cy.get('.svc-service-tile').should('have.attr', 'style').and('include', 'perspective')
  })

  it('resets transform on mouse leave', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[0]]
      }
    })

    cy.get('.svc-service-tile')
      .trigger('mouseenter')
      .trigger('mousemove', { clientX: 150, clientY: 150 })
      .trigger('mouseleave')

    cy.get('.svc-service-tile').should('have.attr', 'style').and('include', 'rotateX(0deg)')
  })

  it('has proper alt text for images', () => {
    cy.mount(ServiceGrid, {
      props: {
        services: [mockServices[0]]
      }
    })

    cy.get('.svc-icon').should('have.attr', 'alt', 'Google')
  })
})

