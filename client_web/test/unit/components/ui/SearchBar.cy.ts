import SearchBar from '@/components/ui/SearchBar.vue'

describe('SearchBar Component', () => {
  it('renders with default placeholder', () => {
    cy.mount(SearchBar)
    cy.get('.search input').should('have.attr', 'placeholder', 'Search Applets or services')
  })

  it('renders with custom placeholder', () => {
    cy.mount(SearchBar, {
      props: {
        placeholder: 'Rechercher un service'
      }
    })
    cy.get('.search input').should('have.attr', 'placeholder', 'Rechercher un service')
  })

  it('displays search icon', () => {
    cy.mount(SearchBar)
    cy.get('.search .icon').should('contain', '🔎')
  })

  it('updates model value on input', () => {
    const onUpdate = cy.stub().as('updateHandler')
    cy.mount(SearchBar, {
      props: {
        'onUpdate:modelValue': onUpdate
      }
    })

    cy.get('.search input')
      .type('test query')
      .then(() => {
        expect(onUpdate).to.have.been.calledWith('test query')
      })
  })

  it('displays initial model value', () => {
    cy.mount(SearchBar, {
      props: {
        modelValue: 'initial value'
      }
    })
    cy.get('.search input').should('have.value', 'initial value')
  })

  it('clears input when empty string is provided', () => {
    cy.mount(SearchBar, {
      props: {
        modelValue: 'some text'
      }
    })
    cy.get('.search input').should('have.value', 'some text')
    
    cy.mount(SearchBar, {
      props: {
        modelValue: ''
      }
    })
    cy.get('.search input').should('have.value', '')
  })

  it('has correct type attribute', () => {
    cy.mount(SearchBar)
    cy.get('.search input').should('have.attr', 'type', 'search')
  })

  it('emits update on each keystroke', () => {
    const onUpdate = cy.stub().as('updateHandler')
    cy.mount(SearchBar, {
      props: {
        'onUpdate:modelValue': onUpdate
      }
    })

    cy.get('.search input').type('a')
    cy.get('@updateHandler').should('have.been.calledWith', 'a')
    cy.get('.search input').type('b')
    cy.get('@updateHandler').should('have.been.calledWith', 'ab')
  })
})
