import { ref, onMounted, watch } from 'vue'

type Theme = 'light' | 'dark'

const theme = ref<Theme>('light')

export function useTheme() {
  const applyTheme = (t: Theme) => {
    const root = document.documentElement
    root.setAttribute('data-theme', t)
  }

  const toggle = () => {
    theme.value = theme.value === 'light' ? 'dark' : 'light'
  }

  onMounted(() => {
    const stored = localStorage.getItem('theme') as Theme | null
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    theme.value = stored ?? (prefersDark ? 'dark' : 'light')
    applyTheme(theme.value)
  })

  watch(theme, (t) => {
    localStorage.setItem('theme', t)
    applyTheme(t)
  })

  return { theme, toggle }
}
