import React, { createContext, useCallback, useContext, useMemo, useState } from 'react'
import { Appearance } from 'react-native'

export type ThemeMode = 'light' | 'dark'

type ThemeContextType = {
  theme: ThemeMode
  toggle: () => void
}

const ThemeContext = createContext<ThemeContextType | undefined>(undefined)

export const useTheme = () => {
  const ctx = useContext(ThemeContext)
  if (!ctx) throw new Error('useTheme must be used within ThemeProvider')
  return ctx
}

export const ThemeProvider: React.FC<React.PropsWithChildren> = ({ children }) => {
  const system = Appearance.getColorScheme() === 'dark' ? 'dark' : 'light'
  const [theme, setTheme] = useState<ThemeMode>(system)

  const toggle = useCallback(() => {
    setTheme((t) => (t === 'light' ? 'dark' : 'light'))
  }, [])

  const value = useMemo(() => ({ theme, toggle }), [theme, toggle])

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
}
