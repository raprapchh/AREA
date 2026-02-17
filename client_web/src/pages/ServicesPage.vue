<template>
  <div>
    <AppHeader />
    <main id="main-content" class="container" role="main">
      <h1 class="title">Services</h1>
      <div class="filters">
        <SearchBar placeholder="Rechercher des services" v-model="searchQuery" />
      </div>
      <section class="services" aria-labelledby="services-heading">
        <h2 id="services-heading" class="sr-only">Liste des services disponibles</h2>
        <div v-if="loading" class="loading" role="status" aria-live="polite">
          Chargement des services...
        </div>
        <div v-else-if="error" class="error" role="alert" aria-live="assertive">
          {{ error }}
        </div>
        <div v-else class="services-grid" role="list">
          <ServiceCard 
            v-for="service in filteredServices" 
            :key="service.id"
            :service="service"
            :hideCtas="true"
            :oauth="oauthServices.includes(service.name)"
            :canDisconnect="['gmail','google','outlook','discord','github','spotify','dropbox','notion','gitlab','linkedin','twitch','google_calendar','google_drive','google_sheets','google_tasks'].includes(service.name) && isConnected(service)"
            :isConnected="isConnected(service)"
            @subscribe="handleSubscribe"
            @unsubscribe="handleUnsubscribe"
          />
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import AppHeader from '../components/layout/AppHeader.vue'
import ServiceCard from '../components/ui/ServiceCard.vue'
import SearchBar from '../components/ui/SearchBar.vue'
import { apiService, type Service } from '../services/api'
import { toast } from '../services/toast'
import { localizeServices } from '../services/i18n'

const services = ref<Service[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const searchQuery = ref('')
const oauthServices = ['google', 'gmail', 'discord', 'outlook', 'github', 'spotify', 'dropbox', 'notion', 'gitlab', 'linkedin', 'twitch', 'google_calendar', 'google_drive', 'google_sheets', 'google_tasks']
const connections = ref<any[]>([])
const subscriptions = ref<any[]>([])

const filteredServices = computed(() => {
  let filtered = services.value
  if (searchQuery.value) {
    filtered = filtered.filter(service => 
      service.display_name.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      service.description.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }
  return filtered
})

const isConnected = (service: Service) => {
  const googleServices = ['google', 'gmail', 'google_calendar', 'google_drive', 'google_sheets', 'google_tasks']
  const connectedByOAuth = connections.value.some(conn => {
    if (conn.service === service.name) return true
    if (service.name === 'gmail' && conn.service === 'google') return true
    if (service.name === 'google' && conn.service === 'gmail') return true
    if (googleServices.includes(service.name) && (conn.service === 'gmail' || conn.service === 'google')) return true
    return false
  })

  const subscribed = subscriptions.value.some((sub: any) => {
    const svc = sub.service || {}
    return svc.id === service.id || svc.name === service.name
  })

  return connectedByOAuth || subscribed
}

const loadServices = async () => {
  loading.value = true
  error.value = null
  try {
    const list = await apiService.getServices()
    services.value = localizeServices(list)
    const conn = await apiService.getConnections()
    connections.value = conn.connections
    subscriptions.value = await apiService.getUserSubscriptions()

  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erreur lors du chargement des services'
  } finally {
    loading.value = false
  }
}

const handleSubscribe = async (serviceId: string) => {
  const svc = services.value.find(s => s.id === serviceId)
  if (!svc) return

  try {
    if (svc.name === 'google' || svc.name === 'gmail') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const returnTo = `${window.location.origin}/services?oauth=1&service=gmail`
      const { auth_url } = await apiService.connectGoogle({ returnTo })
      window.location.href = auth_url
      return
    }
    if (svc.name === 'discord') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const { auth_url } = await apiService.connectDiscord()
      window.location.href = auth_url
      return
    }
    if (svc.name === 'outlook') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const returnTo = `${window.location.origin}/services?oauth=1&service=outlook`
      const { auth_url } = await apiService.connectOutlook({ returnTo })
      window.location.href = auth_url
      return
    }
    if (svc.name === 'github') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const returnTo = `${window.location.origin}/services?oauth=1&service=github`
      const { auth_url } = await apiService.connectGitHub({ returnTo })
      window.location.href = auth_url
      return
    }
    if (svc.name === 'spotify') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const { auth_url } = await apiService.connectSpotify()
      window.location.href = auth_url
      return
    }
    if (svc.name === 'dropbox') {
      try { localStorage.setItem('oauthReturn', '/services') } catch {}
      const returnTo = `${window.location.origin}/services?oauth=1&service=dropbox`
      const { auth_url } = await apiService.connectDropbox({ returnTo })
      window.location.href = auth_url
      return
    }

    const res = await apiService.subscribeToService(serviceId)
    subscriptions.value = await apiService.getUserSubscriptions()
    const name = svc.display_name
    if (String(res?.message || '').toLowerCase().includes('already')) {
      toast.info('Vous êtes déjà connecté à ce service.')
    } else {
      toast.success(`Connexion réussie à ${name}.`)
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : 'Erreur serveur'
    if (/already subscribed|409/i.test(msg)) {
      subscriptions.value = await apiService.getUserSubscriptions()
      toast.info('Vous êtes déjà connecté à ce service.')
      return
    }
    toast.error(`Erreur lors de la connexion au service ${svc.display_name}.`)
  }
}

const handleUnsubscribe = async (serviceId: string) => {
  const svc = services.value.find(s => s.id === serviceId)
  if (!svc) return
  try {
    const oauthSvcNames = ['gmail','google','outlook','discord','github','spotify','dropbox','notion','gitlab','linkedin','twitch','google_calendar','google_drive','google_sheets','google_tasks']
    if (oauthSvcNames.includes(svc.name)) {
      const apiName = svc.name.startsWith('google_') ? 'gmail' : svc.name
      await apiService.disconnectService(apiName)
      const conn = await apiService.getConnections()
      connections.value = conn.connections
      try { await apiService.unsubscribeFromService(serviceId) } catch {}
      subscriptions.value = await apiService.getUserSubscriptions()
    } else {
      await apiService.unsubscribeFromService(serviceId)
      subscriptions.value = await apiService.getUserSubscriptions()
    }
    const name = svc.display_name || 'service'
    toast.error(`Déconnexion réussie de ${name}.`)
  } catch (err) {
    const msg = err instanceof Error ? err.message : 'Erreur serveur'
    toast.error(`Erreur lors de la déconnexion de ${svc.display_name}.`)
  }
}

const handleOAuthLanding = async () => {
  const p = new URLSearchParams(window.location.search)
  const status = p.get('status')
  const svc = (p.get('service') || '').toLowerCase()
  const message = p.get('message')
  if (status && svc) {
    const label = services.value.find(s => s.name === svc || (svc === 'google' && s.name === 'gmail'))?.display_name || svc
    if (status === 'success') {
      toast.success(`Connexion réussie à ${label}.`)
    } else if (status === 'error') {
      toast.error(message ? decodeURIComponent(message) : 'Erreur lors de la connexion')
    }
    const url = new URL(window.location.href)
    url.search = ''
    window.history.replaceState({}, '', url.toString())
  }

  if (!status) {
    const oauth = p.get('oauth')
    const service = (p.get('service') || '').toLowerCase()
    if (oauth === '1' && service) {
      const apiName = service === 'google' ? 'gmail' : service
      const label = services.value.find(s => s.name === service || (service === 'google' && s.name === 'gmail'))?.display_name || service
      try {
        const res = await apiService.checkConnection(apiName)
        if (res.connected) toast.success(`Connexion réussie à ${label}.`)
        else toast.error(`Erreur lors de la connexion à ${label}.`)
      } catch {
        toast.error(`Erreur lors de la connexion à ${label}.`)
      } finally {
        const url = new URL(window.location.href)
        url.search = ''
        window.history.replaceState({}, '', url.toString())
      }
    }
  }
}

onMounted(async () => {
  await loadServices()
  await handleOAuthLanding()
})
</script>

<style scoped>
.title { font-size: 36px; font-weight: 900; color: var(--text); margin: 6px 0 16px; text-align: center; }
.filters { display: flex; justify-content: center; margin: 10px 0 18px; }


.loading, .error {
  text-align: center;
  padding: 40px;
  color: var(--text-muted);
}

.error {
  color: var(--danger-text);
}

.services-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 12px;
  justify-content: center;
}
@media (min-width: 1200px) {
  .services-grid {
    grid-template-columns: repeat(auto-fill, minmax(200px, 240px));
    justify-content: center;
  }
}
</style>
