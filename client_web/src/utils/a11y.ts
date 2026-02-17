export function announce(message: string, priority: 'polite' | 'assertive' = 'polite') {
  const announcer = document.getElementById('announcer')
  if (announcer) {
    announcer.setAttribute('aria-live', priority)
    announcer.textContent = message
    
    setTimeout(() => {
      announcer.textContent = ''
    }, 1000)
  }
}

export function trapFocus(element: HTMLElement) {
  const handleTabKey = (e: KeyboardEvent) => {
    if (e.key !== 'Tab') return

    const activeElement = document.activeElement as HTMLElement
    
    if (!element.contains(activeElement)) {
      return
    }

    const focusableElements = Array.from(
      element.querySelectorAll<HTMLElement>(
        'button:not([disabled]), [href]:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"]):not([disabled])'
      )
    ).filter(el => {
      return el.offsetParent !== null && 
             !el.hasAttribute('hidden') &&
             getComputedStyle(el).visibility !== 'hidden'
    })

    if (focusableElements.length === 0) return

    const firstFocusable = focusableElements[0]
    const lastFocusable = focusableElements[focusableElements.length - 1]

    if (e.shiftKey) {
      if (activeElement === firstFocusable) {
        e.preventDefault()
        lastFocusable?.focus()
      }
    } else {
      if (activeElement === lastFocusable) {
        e.preventDefault()
        firstFocusable?.focus()
      }
    }
  }

  document.addEventListener('keydown', handleTabKey)

  return () => {
    document.removeEventListener('keydown', handleTabKey)
  }
}

export function getFocusableElements(container: HTMLElement): HTMLElement[] {
  return Array.from(
    container.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
    )
  )
}

export function restoreFocus(previousElement: HTMLElement | null) {
  if (previousElement && document.contains(previousElement)) {
    previousElement.focus()
  }
}

