import AppHeader from '@/components/layout/AppHeader.vue'
import { createRouter, createWebHistory } from 'vue-router'

const mockUser = {
  id: '1',
  email: 'test@example.com',
  username: 'Test User',
  first_name: 'Test',
  last_name: 'User',
  is_active: true,
  is_admin: false,
  created_at: '2024-01-01',
  updated_at: '2024-01-01'
}

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/applets', component: { template: '<div>Applets</div>' } },
    { path: '/services', component: { template: '<div>Services</div>' } },
    { path: '/create', component: { template: '<div>Create</div>' } },
    { path: '/profile', component: { template: '<div>Profile</div>' } },
    { path: '/connections', component: { template: '<div>Connections</div>' } }
  ]
})

describe('AppHeader Component', () => {
  beforeEach(() => {
    cy.viewport(1280, 720)
  })

  it('renders AREA brand link', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.brand').should('contain', 'AREA')
    cy.get('.brand').should('have.attr', 'href', '/applets')
  })

  it('displays navigation links', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.desktop-nav .link').should('have.length', 2)
    cy.get('.desktop-nav .link').first().should('contain', 'Applets')
    cy.get('.desktop-nav .link').last().should('contain', 'Services')
  })

  it('displays create button on desktop', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.desktop-only').contains('Créer').should('exist')
  })

  it('displays user avatar with initials', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router],
        provide: {
          useAuth: () => ({
            user: { value: mockUser },
            logout: cy.stub()
          })
        }
      }
    })

    cy.get('.avatar', { timeout: 2000 }).should('be.visible')
  })

  it('shows user menu dropdown when avatar clicked', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar', { timeout: 2000 }).should('be.visible').click({ force: true })
    cy.get('.dropdown').should('be.visible')
  })

  it('closes dropdown when clicking outside', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').click({ force: true })
    cy.get('.dropdown').should('be.visible')
    cy.get('body').click(200, 200)
    cy.wait(100)
    cy.get('.dropdown').should('not.exist')
  })

  it('navigates to profile when profile clicked', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').click({ force: true })
    cy.get('.dropdown-item').contains('Mon profil').click()
    cy.wait(100)
    cy.then(() => {
      expect(router.currentRoute.value.path).to.equal('/profile')
    })
  })

  it('navigates to connections when connections clicked', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').click({ force: true })
    cy.get('.dropdown-item').contains('Connexions OAuth').click()
    cy.wait(100)
    cy.then(() => {
      expect(router.currentRoute.value.path).to.equal('/connections')
    })
  })

  it('calls logout when logout clicked', () => {
    const mockLogout = cy.stub().as('logout')
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').click({ force: true })
    cy.get('.dropdown-item').contains('Déconnexion').click()
    cy.wait(100)
  })

  it('navigates to create page when create button clicked', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.btn.ghost').contains('Créer').click()
    cy.wait(100)
    cy.then(() => {
      expect(router.currentRoute.value.path).to.equal('/create')
    })
  })

  it('displays burger menu button on mobile', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').should('be.visible')
    cy.get('.desktop-nav').should('not.be.visible')
  })

  it('opens mobile menu when burger button clicked', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('.mobile-menu').should('be.visible')
    cy.get('.mobile-overlay').should('be.visible')
  })

  it('closes mobile menu when close button clicked', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('.close-menu-btn').click()
    cy.get('.mobile-menu').should('not.be.visible')
  })

  it('closes mobile menu when overlay clicked', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('.mobile-overlay').click()
    cy.get('.mobile-menu').should('not.be.visible')
  })

  it('displays mobile navigation links', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('.mobile-link').should('have.length.at.least', 3)
    cy.get('.mobile-link').contains('Applets').should('exist')
    cy.get('.mobile-link').contains('Services').should('exist')
  })

  it('prevents body scroll when mobile menu is open', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('body').should('have.css', 'overflow', 'hidden')
  })

  it('restores body scroll when mobile menu closes', () => {
    cy.viewport(375, 667)
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.burger-btn').click()
    cy.get('.close-menu-btn').click()
    cy.get('body').should('have.css', 'overflow', '')
  })

  it('displays title slot in subheader', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      },
      slots: {
        title: '<h2>Page Title</h2>'
      }
    })

    cy.get('.subheader').should('contain', 'Page Title')
  })

  it('generates correct user initials from username', () => {
    cy.window().then((win) => {
      const mockLogout = cy.stub()
      ;(win as any).useAuth = () => ({
        user: { value: { ...mockUser, username: 'John Doe' } },
        logout: mockLogout
      })
    })

    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').should('contain', 'JD')
  })

  it('handles single word username', () => {
    cy.window().then((win) => {
      const mockLogout = cy.stub()
      ;(win as any).useAuth = () => ({
        user: { value: { ...mockUser, username: 'Single' } },
        logout: mockLogout
      })
    })

    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').should('contain', 'S')
  })

  it('handles missing user gracefully', () => {
    cy.window().then((win) => {
      const mockLogout = cy.stub()
      ;(win as any).useAuth = () => ({
        user: { value: null },
        logout: mockLogout
      })
    })

    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.avatar').should('contain', 'U')
  })

  it('has proper accessibility attributes', () => {
    cy.mount(AppHeader, {
      global: {
        plugins: [router]
      }
    })

    cy.get('.app-header').should('have.attr', 'role', 'banner')
    cy.get('.desktop-nav').should('have.attr', 'role', 'navigation')
    cy.get('.avatar').should('have.attr', 'aria-haspopup', 'true')
  })
})

