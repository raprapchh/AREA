import RichTextArea from '@/components/ui/RichTextArea.vue'

describe('RichTextArea Component', () => {
  beforeEach(() => {
    cy.stub(document, 'execCommand').returns(true)
  })

  it('renders editor with toolbar', () => {
    cy.mount(RichTextArea)

    cy.get('.editor-card').should('exist')
    cy.get('.toolbar').should('exist')
    cy.get('.editor').should('exist')
  })

  it('displays default placeholder', () => {
    cy.mount(RichTextArea)

    cy.get('.editor').should('have.attr', 'data-placeholder', 'Écris ton message...')
  })

  it('displays custom placeholder', () => {
    cy.mount(RichTextArea, {
      props: {
        placeholder: 'Custom placeholder'
      }
    })

    cy.get('.editor').should('have.attr', 'data-placeholder', 'Custom placeholder')
  })

  it('renders toolbar buttons', () => {
    cy.mount(RichTextArea)

    cy.get('.toolbar').within(() => {
      cy.get('.tbtn').should('have.length.at.least', 5)
      cy.get('.tbtn').contains('B').should('exist')
      cy.get('.tbtn').contains('I').should('exist')
      cy.get('.tbtn').contains('U').should('exist')
      cy.get('.tbtn').contains('List').should('exist')
    })
  })

  it('initializes with modelValue content', () => {
    cy.mount(RichTextArea, {
      props: {
        modelValue: '<p>Initial content</p>'
      }
    })

    cy.get('.editor').should('contain', 'Initial content')
  })

  it('emits update:modelValue when content changes', () => {
    const onUpdate = cy.stub().as('updateHandler')
    cy.mount(RichTextArea, {
      props: {
        'onUpdate:modelValue': onUpdate
      }
    })

    cy.get('.editor').type('New content')
    cy.get('@updateHandler').should('have.been.called')
  })

  it('applies bold formatting when bold button clicked', () => {
    cy.mount(RichTextArea)

    cy.get('.tbtn').contains('B').click()
    cy.then(() => {
      expect(document.execCommand).to.have.been.calledWith('bold')
    })
  })

  it('applies italic formatting when italic button clicked', () => {
    cy.mount(RichTextArea)

    cy.get('.tbtn').contains('I').click()
    cy.then(() => {
      expect(document.execCommand).to.have.been.calledWith('italic')
    })
  })

  it('applies underline formatting when underline button clicked', () => {
    cy.mount(RichTextArea)

    cy.get('.tbtn').contains('U').click()
    cy.then(() => {
      expect(document.execCommand).to.have.been.calledWith('underline')
    })
  })

  it('creates unordered list when list button clicked', () => {
    cy.mount(RichTextArea)

    cy.get('.tbtn').contains('• List').click()
    cy.then(() => {
      expect(document.execCommand).to.have.been.calledWith('insertUnorderedList')
    })
  })

  it('creates ordered list when numbered list button clicked', () => {
    cy.mount(RichTextArea)

    cy.get('.tbtn').contains('1. List').click()
    cy.then(() => {
      expect(document.execCommand).to.have.been.calledWith('insertOrderedList')
    })
  })

  it('updates content when modelValue changes externally', () => {
    cy.mount(RichTextArea, {
      props: {
        modelValue: 'Initial'
      }
    }).then(({ wrapper }) => {
      wrapper.setProps({ modelValue: '<p>Updated</p>' })
      cy.wait(100)
      cy.get('.editor').should('contain', 'Updated')
    })
  })

  it('is contenteditable', () => {
    cy.mount(RichTextArea)

    cy.get('.editor').should('have.attr', 'contenteditable')
  })

  it('shows placeholder when empty', () => {
    cy.mount(RichTextArea)

    cy.get('.editor').should('have.class', 'editor')
    cy.get('.editor:empty').should('exist')
  })
})

