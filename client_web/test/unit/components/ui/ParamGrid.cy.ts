import ParamGrid from '@/components/ui/ParamGrid.vue'

const mockParams = [
  {
    name: 'title',
    type: 'string',
    description: 'Title',
    example: 'Enter title',
    required: true
  },
  {
    name: 'amount',
    type: 'number',
    description: 'Amount',
    min: 0,
    max: 100,
    required: false
  },
  {
    name: 'date',
    type: 'datetime',
    description: 'Date',
    required: true
  },
  {
    name: 'category',
    type: 'select',
    description: 'Category',
    options: [
      { label: 'Option 1', value: 'opt1' },
      { label: 'Option 2', value: 'opt2' }
    ],
    required: false
  },
  {
    name: 'message',
    type: 'textarea',
    description: 'Message',
    example: 'Enter message',
    required: true
  }
]

describe('ParamGrid Component', () => {
  it('renders all parameters', () => {
    const model = {}
    cy.mount(ParamGrid, {
      props: {
        params: mockParams,
        model
      }
    })

    cy.get('.param-field').should('have.length', 5)
  })

  it('displays title when provided', () => {
    const model = {}
    cy.mount(ParamGrid, {
      props: {
        title: 'Parameters',
        params: mockParams,
        model
      }
    })

    cy.get('.params-title').should('contain', 'Parameters')
  })

  it('renders string input field', () => {
    const model = { title: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model
      }
    })

    cy.get('input[type="text"]').should('exist')
    cy.get('label').should('contain', 'Title')
    cy.get('input[type="text"]').should('have.attr', 'placeholder', 'Enter title')
    cy.get('input[type="text"]').should('have.attr', 'required')
  })

  it('renders number input field', () => {
    const model = { amount: 0 }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[1]],
        model
      }
    })

    cy.get('input[type="number"]').should('exist')
    cy.get('input[type="number"]').should('have.attr', 'min', '0')
    cy.get('input[type="number"]').should('have.attr', 'max', '100')
  })

  it('renders datetime input field', () => {
    const model = { date: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[2]],
        model
      }
    })

    cy.get('input[type="datetime-local"]').should('exist')
  })

  it('renders select dropdown', () => {
    const model = { category: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[3]],
        model
      }
    })

    cy.get('select').should('exist')
    cy.get('select option').should('have.length', 2)
    cy.get('select option').first().should('contain', 'Option 1')
  })

  it('renders textarea for textarea type', () => {
    const model = { message: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[4]],
        model
      }
    })

    cy.get('.textarea-wrap').should('exist')
    cy.get('.editor-card').should('exist')
  })

  it('spans 2 columns for textarea fields', () => {
    const model = { message: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[4]],
        model
      }
    })

    cy.get('.param-field.span-2').should('exist')
  })

  it('spans 2 columns for fields with "body" in name', () => {
    const model = { email_body: '' }
    const params = [{
      name: 'email_body',
      type: 'string',
      description: 'Email Body',
      required: false
    }]

    cy.mount(ParamGrid, {
      props: {
        params,
        model
      }
    })

    cy.get('.param-field.span-2').should('exist')
  })

  it('binds v-model correctly', () => {
    const model = { title: 'Test Value' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model
      }
    })

    cy.get('input[type="text"]').should('have.value', 'Test Value')
  })

  it('updates model when input changes', () => {
    const model = { title: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model
      }
    })

    cy.get('input[type="text"]').type('New Value')
    cy.then(() => {
      expect(model.title).to.equal('New Value')
    })
  })

  it('shows validation error for required empty field', () => {
    const model = { title: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model,
        showErrors: true
      }
    })

    cy.wait(50)
    cy.get('.param-field.invalid').should('exist')
    cy.get('input.invalid').should('exist')
  })

  it('does not show validation error when showErrors is false', () => {
    const model = { title: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model,
        showErrors: false
      }
    })

    cy.get('.param-field.invalid').should('not.exist')
  })

  it('does not show validation error for filled required field', () => {
    const model = { title: 'Filled' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[0]],
        model,
        showErrors: true
      }
    })

    cy.get('.param-field.invalid').should('not.exist')
  })

  it('does not show validation error for non-required fields', () => {
    const model = { amount: '' }
    cy.mount(ParamGrid, {
      props: {
        params: [mockParams[1]],
        model,
        showErrors: true
      }
    })

    cy.get('.param-field.invalid').should('not.exist')
  })
})

