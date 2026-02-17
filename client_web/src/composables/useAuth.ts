import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { apiService, type User, type AuthResponse } from '../services/api'
import toast from '../services/toast'

const user = ref<User | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

export function useAuth() {
  const router = useRouter()

  const isAuthenticated = computed(() => !!user.value)
  const isAdmin = computed(() => user.value?.is_admin || false)


  const setUser = (userData: User) => {
    user.value = userData
  }

  const clearUser = () => {
    user.value = null
    apiService.clearToken()
  }

  const setError = (message: string) => {
    error.value = message
    setTimeout(() => {
      error.value = null
    }, 5000)
  }

  const login = async (email: string, password: string) => {
    loading.value = true
    error.value = null

    try {
      const response: AuthResponse = await apiService.login({ email, password })
      apiService.setToken(response.token)
      user.value = response.user
      toast.success('Connexion réussie.')
      router.push('/applets')
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erreur de connexion'
      setError(message)
      if (/401|Unauthorized|invalid/i.test(message)) toast.error('Identifiants incorrects.')
      else toast.error(message)
      throw err
    } finally {
      loading.value = false
    }
  }

  const register = async (data: {
    email: string
    username: string
    password: string
    first_name?: string
    last_name?: string
  }) => {
    loading.value = true
    error.value = null

    try {
      const response: AuthResponse = await apiService.register(data)
      apiService.setToken(response.token)
      user.value = response.user
      toast.success('Compte créé et connecté.')
      router.push('/applets')
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erreur d\'inscription'
      setError(message)
      toast.error(message)
      throw err
    } finally {
      loading.value = false
    }
  }

  const logout = () => {
    clearUser()
    toast.info('Déconnexion réussie.')
    router.push('/auth')
  }

  const googleAuth = async () => {
    try {
      const response = await apiService.googleAuth()
      window.location.href = response.auth_url
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erreur OAuth Google'
      setError(message)
      toast.error('Erreur OAuth lors de la connexion à Google.')
    }
  }

  const githubAuth = async () => {
    try {
      const response = await apiService.githubAuth()
      window.location.href = response.auth_url
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erreur OAuth GitHub'
      setError(message)
      toast.error('Erreur OAuth lors de la connexion à GitHub.')
    }
  }

  const loadUserProfile = async () => {
    loading.value = true
    error.value = null

    try {
      const userData = await apiService.getUserProfile()
      user.value = userData
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erreur lors du chargement du profil'
      setError(message)
      if (
        err instanceof Error &&
        (err.message.includes('401') || err.message.includes('404'))
      ) {
        clearUser()
      } else {
        toast.error(message)
      }
    } finally {
      loading.value = false
    }
  }

  return {
    user: computed(() => user.value),
    isAuthenticated,
    isAdmin,
    loading: computed(() => loading.value),
    error: computed(() => error.value),
    login,
    register,
    logout,
    googleAuth,
    githubAuth,
    loadUserProfile,
    setUser,
    clearUser,
  }
}
