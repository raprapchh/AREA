import { announce } from '../utils/a11y'

export function useA11yAnnouncements() {
  const announceSuccess = (message: string) => {
    announce(message, 'polite')
  }

  const announceError = (message: string) => {
    announce(message, 'assertive')
  }

  const announceInfo = (message: string) => {
    announce(message, 'polite')
  }

  return {
    announceSuccess,
    announceError,
    announceInfo
  }
}

export function useKeyboardNavigation() {
  const handleEscapeKey = (callback: () => void) => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        callback()
      }
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }

  const handleEnterKey = (callback: () => void) => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Enter') {
        callback()
      }
    }
    return handler
  }

  return {
    handleEscapeKey,
    handleEnterKey
  }
}

