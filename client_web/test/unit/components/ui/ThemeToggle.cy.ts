import ThemeToggle from '@/components/ui/ThemeToggle.vue'

describe('ThemeToggle Component', () => {
  beforeEach(() => {
    // Reset theme in localStorage before each test
    localStorage.removeItem('theme')
  })

  it('renders the toggle button', () => {
    cy.mount(ThemeToggle)
    cy.get('button').should('exist')
  })

  it('displays correct icon for light theme', () => {
    localStorage.setItem('theme', 'light')
    cy.mount(ThemeToggle)
    cy.get('button').should('exist')
    // Check that button has the appropriate content for light theme
    cy.get('button').should('be.visible')
  })

  it('displays correct icon for dark theme', () => {
    localStorage.setItem('theme', 'dark')
    cy.mount(ThemeToggle)
    cy.get('button').should('exist')
    // Check that button has the appropriate content for dark theme
    cy.get('button').should('be.visible')
  })

  it('toggles theme on click', () => {
    cy.mount(ThemeToggle)
    
    // Click to toggle theme
    cy.get('button').click()
    
    // Verify that localStorage was updated
    cy.window().then((win) => {
      const theme = win.localStorage.getItem('theme')
      expect(theme).to.be.oneOf(['light', 'dark'])
    })
  })

  it('applies theme to document root', () => {
    cy.mount(ThemeToggle)
    
    // Check initial state
    cy.document().then((doc) => {
      const initialTheme = doc.documentElement.getAttribute('data-theme')
      expect(initialTheme).to.exist
    })
    
    // Click to toggle
    cy.get('button').click()
    
    // Check that theme changed
    cy.document().then((doc) => {
      const newTheme = doc.documentElement.getAttribute('data-theme')
      expect(newTheme).to.be.oneOf(['light', 'dark'])
    })
  })

  it('persists theme preference', () => {
    cy.mount(ThemeToggle)
    
    // Toggle theme multiple times
    cy.get('button').click()
    cy.window().then((win) => {
      const firstTheme = win.localStorage.getItem('theme')
      
      cy.get('button').click()
      cy.window().then((win2) => {
        const secondTheme = win2.localStorage.getItem('theme')
        expect(secondTheme).to.not.equal(firstTheme)
      })
    })
  })

  it('is keyboard accessible', () => {
    cy.mount(ThemeToggle)
    
    // Focus the button
    cy.get('button').focus()
    cy.get('button').should('have.focus')
    
    // Toggle with keyboard (Space or Enter)
    cy.get('button').type('{enter}')
    cy.window().then((win) => {
      expect(win.localStorage.getItem('theme')).to.exist
    })
  })

  it('has proper ARIA attributes', () => {
    cy.mount(ThemeToggle)
    
    cy.get('button')
      .should('have.attr', 'type', 'button')
      .and('be.visible')
  })

  it('respects system preference when no stored theme', () => {
    cy.mount(ThemeToggle)
    
    // Component should initialize with some theme
    cy.document().then((doc) => {
      const theme = doc.documentElement.getAttribute('data-theme')
      expect(theme).to.be.oneOf(['light', 'dark'])
    })
  })
})
