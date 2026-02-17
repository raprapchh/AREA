import Stepper from '@/components/ui/Stepper.vue'

describe('Stepper Component', () => {
  const steps = ['Step 1', 'Step 2', 'Step 3']

  it('renders all steps', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 1
      }
    })

    cy.get('.step').should('have.length', 3)
    cy.get('.step').first().should('contain', 'Step 1')
    cy.get('.step').eq(1).should('contain', 'Step 2')
    cy.get('.step').last().should('contain', 'Step 3')
  })

  it('displays step numbers', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 1
      }
    })

    cy.get('.step span').first().should('contain', '1')
    cy.get('.step span').eq(1).should('contain', '2')
    cy.get('.step span').last().should('contain', '3')
  })

  it('marks current step as active', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 2
      }
    })

    cy.get('.step').eq(1).should('have.class', 'active')
    cy.get('.step').eq(1).find('span').should('have.css', 'border-color')
  })

  it('marks previous steps as done', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 3
      }
    })

    cy.get('.step').first().should('have.class', 'done')
    cy.get('.step').eq(1).should('have.class', 'done')
    cy.get('.step').last().should('have.class', 'active')
  })

  it('displays connecting lines between steps', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 1
      }
    })

    cy.get('.line').should('have.length', 2)
  })

  it('marks line as done when step is completed', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 3
      }
    })

    cy.get('.line').should('have.length', 2)
    cy.get('.line').should('have.class', 'done')
  })

  it('does not show line after last step', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 1
      }
    })

    cy.get('.step').last().within(() => {
      cy.get('.line').should('not.exist')
    })
  })

  it('handles single step', () => {
    cy.mount(Stepper, {
      props: {
        steps: ['Single Step'],
        current: 1
      }
    })

    cy.get('.step').should('have.length', 1)
    cy.get('.line').should('not.exist')
    cy.get('.step').should('have.class', 'active')
  })

  it('handles step 1 correctly', () => {
    cy.mount(Stepper, {
      props: {
        steps,
        current: 1
      }
    })

    cy.get('.step').first().should('have.class', 'active')
    cy.get('.step').first().should('not.have.class', 'done')
  })
})

