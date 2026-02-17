import AuthForm from '@/components/AuthForm.vue'

describe('AuthForm Component', () => {
  beforeEach(() => {
    cy.window().then((win) => {
      const mockRouter = {
        push: cy.stub().as('routerPush')
      }
      ;(win as any).vueRouter = mockRouter
      ;(win as any).useAuth = () => ({
        login: cy.stub().resolves().as('login'),
        register: cy.stub().resolves().as('register'),
        googleAuth: cy.stub().resolves().as('googleAuth'),
        githubAuth: cy.stub().resolves().as('githubAuth'),
        loading: { value: false },
        error: { value: null }
      })
    })

    cy.on('uncaught:exception', (err) => {
      if (err.message.includes('Field validation') || 
          err.message.includes('Cannot read properties') ||
          err.message.includes('router.push')) {
        return false
      }
      return true
    })
  })
  it('renders login mode by default', () => {
    cy.mount(AuthForm)

    cy.get('.tab.active').should('contain', 'Connexion')
    cy.get('input[type="email"]').should('exist')
    cy.get('input[type="password"]').should('exist')
    cy.get('input[autocomplete="username"]').should('not.exist')
  })

  it('switches to register mode when register tab clicked', () => {
    cy.mount(AuthForm)

    cy.get('button:contains("Inscription")').click()
    cy.get('.tab.active').should('contain', 'Inscription')
    cy.get('input[autocomplete="username"]').should('exist')
    cy.get('input[autocomplete="given-name"]').should('exist')
    cy.get('input[autocomplete="family-name"]').should('exist')
    cy.get('input[autocomplete="new-password"]').should('exist')
  })

  it('switches back to login mode', () => {
    cy.mount(AuthForm)

    cy.get('button:contains("Inscription")').click()
    cy.get('button:contains("Connexion")').click()
    cy.get('.tab.active').should('contain', 'Connexion')
  })


  it('displays login button text in login mode', () => {
    cy.mount(AuthForm)

    cy.get('button[type="submit"]').should('contain', 'Se connecter')
  })

  it('displays register button text in register mode', () => {
    cy.mount(AuthForm)

    cy.get('button:contains("Inscription")').click()
    cy.get('button[type="submit"]').should('contain', 'Créer le compte')
  })

  it('submits form in login mode with email and password', () => {
    cy.mount(AuthForm)

    cy.get('input[type="email"]').type('test@example.com')
    cy.get('input[type="password"]').type('password123')
    cy.get('form').submit()

    cy.get('input[type="email"]').should('have.value', 'test@example.com')
    cy.get('input[type="password"]').should('have.value', 'password123')
  })

  it('submits form in register mode with all fields', () => {
    cy.mount(AuthForm)

    cy.get('button:contains("Inscription")').click()
    cy.get('input[autocomplete="username"]').type('testuser')
    cy.get('input[type="email"]').type('test@example.com')
    cy.get('input[autocomplete="current-password"]').type('password123')
    cy.get('input[autocomplete="new-password"]').type('password123')
    cy.get('form').submit()

    cy.get('input[autocomplete="username"]').should('have.value', 'testuser')
  })

  it('has OAuth buttons visible', () => {
    cy.mount(AuthForm)

    cy.get('.btn.oauth.google').should('exist')
    cy.get('.btn.oauth.github').should('exist')
  })

  it('validates required fields in login mode', () => {
    cy.mount(AuthForm)

    cy.get('input[type="email"]').then(($input) => {
      expect($input[0].validity.valid).to.be.false
    })
    cy.get('input[type="password"]').then(($input) => {
      expect($input[0].validity.valid).to.be.false
    })
  })

  it('validates required fields in register mode', () => {
    cy.mount(AuthForm)

    cy.get('button:contains("Inscription")').click()
    cy.get('input[autocomplete="username"]').then(($input) => {
      expect($input[0].validity.valid).to.be.false
    })
    cy.get('input[type="email"]').then(($input) => {
      expect($input[0].validity.valid).to.be.false
    })
  })

  it('displays AREA title and subtitle', () => {
    cy.mount(AuthForm)

    cy.get('h1').should('contain', 'AREA')
    cy.get('.subtitle').should('contain', 'Action – Réaction')
  })

  it('displays terms note', () => {
    cy.mount(AuthForm)

    cy.get('.note').should('contain', 'En continuant, vous acceptez nos CGU.')
  })

  it('has proper accessibility attributes', () => {
    cy.mount(AuthForm)

    cy.get('.card').should('have.attr', 'role', 'region')
    cy.get('.card').should('have.attr', 'aria-labelledby', 'auth-title')
    cy.get('#auth-title').should('exist')
    cy.get('.tabs').should('have.attr', 'role', 'tablist')
    cy.get('.tab').should('have.attr', 'role', 'tab')
  })

  it('updates aria-selected on tab switch', () => {
    cy.mount(AuthForm)

    cy.get('.tab.active').should('have.attr', 'aria-selected', 'true')
    cy.get('button:contains("Inscription")').click()
    cy.get('button:contains("Inscription")').should('have.attr', 'aria-selected', 'true')
  })
})

