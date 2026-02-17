import React, { useEffect, useState, useMemo, useCallback } from 'react'
import { View, Text, StyleSheet, TextInput, FlatList, ActivityIndicator, Dimensions, TouchableOpacity, Alert } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { useNavigation, useFocusEffect } from '@react-navigation/native'
import { openAuthSessionAsync } from 'expo-web-browser'
import * as ExpoLinking from 'expo-linking'
import ServiceCard from '../components/ui/ServiceCard'
import { apiService, type Service, withNgrokBypass, getApiBaseUrl } from '../services/api'
import { useToast } from '../toast/ToastContext'
import * as WebBrowser from 'expo-web-browser'
import { localizeServices } from '../i18n'

const { width } = Dimensions.get('window')

export default function ServicesScreen() {
  const [services, setServices] = useState<Service[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [searchQuery, setSearchQuery] = useState('')
  const navigation = useNavigation<any>()
  const toast = useToast()
  const [connections, setConnections] = useState<any[]>([])
  const [subscriptions, setSubscriptions] = useState<any[]>([])

  const oauthServices = ['google', 'gmail', 'discord', 'outlook', 'github', 'spotify', 'dropbox', 'x', 'trello', 'gitlab', 'twitch', 'google_calendar', 'google_drive', 'google_sheets', 'google_tasks']

  const DISCORD_BOT_INVITE_URL = 'https://discord.com/oauth2/authorize?client_id=1427808038387187834&scope=bot&permissions=68608'
  const inviteDiscordBot = async () => {
    try { await WebBrowser.openBrowserAsync(DISCORD_BOT_INVITE_URL) }
    catch { try { await ExpoLinking.openURL(DISCORD_BOT_INVITE_URL) } catch {} }
  }

  const filteredServices = useMemo(() => {
    let list = services
    if (searchQuery) {
      list = list.filter(s => s.display_name.toLowerCase().includes(searchQuery.toLowerCase()) || s.description.toLowerCase().includes(searchQuery.toLowerCase()))
    }
    return list
  }, [services, searchQuery])

  const isConnected = (svc: Service) => {
    const googleServices = ['google', 'gmail', 'google_calendar', 'google_drive', 'google_sheets', 'google_tasks']
    const connectedByOAuth = connections.some((c: any) => {
      if (c.service === svc.name) return true
      if (svc.name === 'gmail' && c.service === 'google') return true
      if (svc.name === 'google' && c.service === 'gmail') return true
      if (googleServices.includes(svc.name) && (c.service === 'gmail' || c.service === 'google')) return true
      return false
    })
    const subscribed = subscriptions.some((sub: any) => {
      const s = sub.service || {}
      return s.id === svc.id || s.name === svc.name
    })
    return connectedByOAuth || subscribed
  }

  const loadServices = async () => {
    setLoading(true); setError(null)
    try {
      const data = await apiService.getServices()
      setServices(localizeServices(data))
      try {
        const conn = await apiService.getConnections()
        setConnections(conn.connections || [])
      } catch (e) { try { 
        console.warn('[ServicesScreen] getConnections failed', e) } catch {} 
      }
      try {
        const subs = await apiService.getUserSubscriptions()
        setSubscriptions(subs)
      } catch (e) { try { 
        console.warn('[ServicesScreen] getUserSubscriptions failed', e) } catch {} 
      }
    } catch (err) {
      try {
        const about = await apiService.getAbout()
        const names = Array.from(new Set((about?.server?.services || []).map((s: any) => String(s?.name || '').toLowerCase()).filter(Boolean)))
        const minimal = names.map((name) => ({
          id: name,
          name,
          display_name: name,
          description: '',
          icon_url: `/icons/${name}.png`,
          is_active: true,
          created_at: '',
          updated_at: '',
        })) as unknown as Service[]
        setServices(localizeServices(minimal))
        setConnections([])
        setSubscriptions([])
        setError(null)
      } catch {
        setError('Erreur lors du chargement des services')
      }
    } finally {
      setLoading(false)
    }
  }

  const handleSubscribe = async (service: Service) => {
    try {
      if (oauthServices.includes(service.name)) {
        if (service.name === 'google' || service.name === 'gmail') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=gmail')
          const { auth_url } = await apiService.connectGoogle(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Gmail.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Google') }
          return
        }
        if (service.name === 'discord') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=discord')
          const { auth_url } = await apiService.connectDiscord(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') {
            toast.success('Connexion réussie à Discord.'); await loadServices()
            Alert.alert(
              'Inviter le bot Discord',
              "Pour envoyer/lire des messages, ajoutez le bot AREA à votre serveur.",
              [
                { text: 'Plus tard', style: 'cancel' },
                { text: 'Inviter le bot', onPress: inviteDiscordBot }
              ]
            )
          }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Discord') }
          return
        }
        if (service.name === 'github') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=github')
          const { auth_url } = await apiService.connectGitHub(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à GitHub.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à GitHub') }
          return
        }
        if (service.name === 'outlook') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=outlook')
          const { auth_url } = await apiService.connectOutlook(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Outlook.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Outlook') }
          return
        }
        if (service.name === 'spotify') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=spotify')
          const { auth_url } = await apiService.connectSpotify(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Spotify.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Spotify') }
          return
        }
        if (service.name === 'dropbox') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=dropbox')
          const { auth_url } = await apiService.connectDropbox(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Dropbox.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Dropbox') }
          return
        }
        if (service.name === 'x') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=x')
          const { auth_url } = await apiService.connectX(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à X.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à X') }
          return
        }
        if (service.name === 'gitlab') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=gitlab')
          const { auth_url } = await apiService.connectGitLab(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à GitLab.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à GitLab') }
          return
        }
        if (service.name === 'trello') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=trello')
          const { auth_url } = await apiService.connectTrello(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Trello.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Trello') }
          return
        }
        if (service.name === 'twitch') {
          const returnUrl = ExpoLinking.createURL('oauth/connected?service=twitch')
          const { auth_url } = await apiService.connectTwitch(returnUrl)
          const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
          if (res.type === 'success') { toast.success('Connexion réussie à Twitch.'); await loadServices() }
          else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Twitch') }
          return
        }
      }
      await apiService.subscribeToService(service.id)
      toast.success(`Connexion réussie à ${service.display_name}.`)
      try { setSubscriptions(await apiService.getUserSubscriptions()) } catch {}
    } catch (err) {
      toast.error(`Erreur lors de la connexion à ${service.display_name}.`)
    }
  }

  const handleUnsubscribe = async (service: Service) => {
    try {
      const oauthSvcNames = ['gmail','google','outlook','discord','github','spotify','dropbox','x','trello','gitlab','twitch','google_calendar','google_drive','google_sheets','google_tasks']
      if (oauthSvcNames.includes(service.name)) {
        const apiName = service.name.startsWith('google_') ? 'gmail' : (service.name === 'google' ? 'gmail' : service.name)
        await apiService.disconnectService(apiName)
        const conn = await apiService.getConnections()
        setConnections(conn.connections || [])
        try { await apiService.unsubscribeFromService(service.id) } catch {}
        try { setSubscriptions(await apiService.getUserSubscriptions()) } catch {}
        toast.error(`Déconnexion réussie de ${service.display_name}.`)
        return
      }
      await apiService.unsubscribeFromService(service.id)
      setSubscriptions(await apiService.getUserSubscriptions())
      toast.error(`Déconnexion réussie de ${service.display_name}.`)
    } catch {
      toast.error(`Erreur lors de la déconnexion de ${service.display_name}.`)
    }
  }

  useEffect(() => { loadServices() }, [])
  useFocusEffect(
    useCallback(() => {
      loadServices()
    }, [])
  )

  return (
    <SafeAreaView style={styles.safe} edges={['top', 'left', 'right']}>
      <View style={styles.container}>
        <Text style={styles.title}>Services</Text>
      <View style={styles.tabs}>
        <TouchableOpacity onPress={() => navigation.navigate('Applets')}>
          <Text style={styles.tab}>Applets</Text>
        </TouchableOpacity>
        <Text style={[styles.tab, styles.tabActive]}>Services</Text>
      </View>
      <TextInput style={styles.search} placeholder="🔎 Rechercher des services" value={searchQuery} onChangeText={setSearchQuery} placeholderTextColor="#9ca3af" />
      {loading && <ActivityIndicator size="large" />}
      {error && <Text style={styles.error}>{error}</Text>}
      <FlatList
        data={filteredServices}
        keyExtractor={(item) => item.id}
        numColumns={2}
        columnWrapperStyle={{ justifyContent: 'space-between' }}
        renderItem={({ item }) => (
          <ServiceCard
            service={item}
            onSubscribe={handleSubscribe}
            onUnsubscribe={handleUnsubscribe}
            isConnected={isConnected(item)}
            hideCtas
          />
        )}
      />
      </View>
    </SafeAreaView>
  )
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: '#fff' },
  container: { flex: 1, padding: 16 },
  title: { fontSize: width * 0.08, fontWeight: '900', color: '#0f172a', textAlign: 'center', marginVertical: 12 },
  tabs: { flexDirection: 'row', justifyContent: 'center', gap: 20, marginBottom: 12 },
  tab: { fontWeight: '800', color: '#415874', paddingBottom: 6, borderBottomWidth: 3, borderBottomColor: 'transparent' },
  tabActive: { color: '#0f172a', borderBottomColor: '#3b82f6' },
  search: { borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 8, padding: 10, marginBottom: 16 },
  error: { color: '#dc2626', textAlign: 'center', marginTop: 20 },
})
async function openBrowserAsync(url: string) {
  return WebBrowser.openBrowserAsync(url)
}
