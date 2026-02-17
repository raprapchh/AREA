import React, { useEffect, useState, useCallback } from 'react'
import { View, Text, StyleSheet, Alert, ScrollView, Image } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { useFocusEffect } from '@react-navigation/native'
import { openAuthSessionAsync } from 'expo-web-browser'
import * as WebBrowser from 'expo-web-browser'
import * as ExpoLinking from 'expo-linking'
import { apiService, withNgrokBypass, getAssetsBaseUrl } from '../services/api'
import { useToast } from '../toast/ToastContext'
import PrimaryButton from '../components/ui/PrimaryButton'
import OutlineButton from '../components/ui/OutlineButton'

type Props = { embedded?: boolean }
type LoadingState = {
  google: boolean; discord: boolean; outlook: boolean; github: boolean; spotify: boolean; dropbox: boolean; x: boolean;
  notion: boolean; trello: boolean; gitlab: boolean; linkedin: boolean; twitch: boolean; reddit: boolean; dribbble: boolean; todoist: boolean;
}

const ConnectionsScreen: React.FC<Props> = ({ embedded }) => {
  const assetsBase = getAssetsBaseUrl()
  const icon = (name: string) => ({ uri: `${assetsBase}/icons/${name}.png` })
  const [googleConnected, setGoogleConnected] = useState(false)
  const [discordConnected, setDiscordConnected] = useState(false)
  const [outlookConnected, setOutlookConnected] = useState(false)
  const [githubConnected, setGithubConnected] = useState(false)
  const [loading, setLoading] = useState<LoadingState>({ google: false, discord: false, outlook: false, github: false, spotify: false, dropbox: false, x: false, notion: false, trello: false, gitlab: false, linkedin: false, twitch: false, reddit: false, dribbble: false, todoist: false })
  const [spotifyConnected, setSpotifyConnected] = useState(false)
  const [dropboxConnected, setDropboxConnected] = useState(false)
  const [xConnected, setXConnected] = useState(false)
  const [notionConnected, setNotionConnected] = useState(false)
  const [trelloConnected, setTrelloConnected] = useState(false)
  const [gitlabConnected, setGitlabConnected] = useState(false)
  const [linkedinConnected, setLinkedinConnected] = useState(false)
  const [twitchConnected, setTwitchConnected] = useState(false)
  const [redditConnected, setRedditConnected] = useState(false)
  const [dribbbleConnected, setDribbbleConnected] = useState(false)
  const [todoistConnected, setTodoistConnected] = useState(false)
  const toast = useToast()

  const refresh = async () => {
    try {
      const response = await apiService.getConnections()
      const names = (response.connections || []).map((c: any) => String(c.service || '').toLowerCase())
      setGoogleConnected(names.includes('gmail') || names.includes('google'))
      setDiscordConnected(names.includes('discord'))
      setOutlookConnected(names.includes('outlook'))
      setGithubConnected(names.includes('github'))
      setSpotifyConnected(names.includes('spotify'))
      setDropboxConnected(names.includes('dropbox'))
      setXConnected(names.includes('x'))
      setNotionConnected(names.includes('notion'))
      setTrelloConnected(names.includes('trello'))
      setGitlabConnected(names.includes('gitlab'))
      setLinkedinConnected(names.includes('linkedin'))
      setTwitchConnected(names.includes('twitch'))
      setRedditConnected(names.includes('reddit'))
      setDribbbleConnected(names.includes('dribbble'))
      setTodoistConnected(names.includes('todoist'))
    } catch (e) {
    }
  }

  const connectGoogle = async () => {
    setLoading((p: LoadingState) => ({ ...p, google: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=gmail')
      const { auth_url } = await apiService.connectGoogle(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Gmail.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Google') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Google. Vérifiez la configuration OAuth.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, google: false }))
    }
  }

  const connectDiscord = async () => {
    setLoading((p: LoadingState) => ({ ...p, discord: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=discord')
      const { auth_url } = await apiService.connectDiscord(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Discord.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Discord') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Discord. Vérifiez la configuration OAuth.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, discord: false }))
    }
  }

  const inviteDiscordBot = async () => {
    const url = 'https://discord.com/oauth2/authorize?client_id=1427808038387187834&scope=bot&permissions=68608'
    try {
      await WebBrowser.openBrowserAsync(url)
    } catch (e) {
      try { await ExpoLinking.openURL(url) } catch {}
    }
  }

  const connectOutlook = async () => {
    setLoading((p: LoadingState) => ({ ...p, outlook: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=outlook')
      const { auth_url } = await apiService.connectOutlook(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Outlook.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Outlook') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Outlook. Vérifiez la configuration OAuth Microsoft.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, outlook: false }))
    }
  }

  const connectGitHub = async () => {
    setLoading((p: LoadingState) => ({ ...p, github: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=github')
      const { auth_url } = await apiService.connectGitHub(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à GitHub.') }
    } catch (e) {
      toast.error('Erreur lors de la connexion GitHub.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, github: false }))
    }
  }

  const connectSpotify = async () => {
    setLoading((p: LoadingState) => ({ ...p, spotify: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=spotify')
      const { auth_url } = await apiService.connectSpotify(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Spotify.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Spotify') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Spotify.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, spotify: false }))
    }
  }

  const connectNotion = async () => {
    setLoading((p) => ({ ...p, notion: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=notion')
      const { auth_url } = await apiService.connectNotion(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Notion.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Notion') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Notion.')
    } finally {
      setLoading((p) => ({ ...p, notion: false }))
    }
  }

  const connectTrello = async () => {
    setLoading((p) => ({ ...p, trello: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=trello')
      const { auth_url } = await apiService.connectTrello(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Trello.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Trello') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Trello.')
    } finally {
      setLoading((p) => ({ ...p, trello: false }))
    }
  }

  const connectGitLab = async () => {
    setLoading((p) => ({ ...p, gitlab: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=gitlab')
      const { auth_url } = await apiService.connectGitLab(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à GitLab.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à GitLab') }
    } catch (e) {
      toast.error('Erreur lors de la connexion GitLab.')
    } finally {
      setLoading((p) => ({ ...p, gitlab: false }))
    }
  }

  const connectLinkedIn = async () => {
    setLoading((p) => ({ ...p, linkedin: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=linkedin')
      const { auth_url } = await apiService.connectLinkedIn(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à LinkedIn.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à LinkedIn') }
    } catch (e) {
      toast.error('Erreur lors de la connexion LinkedIn.')
    } finally {
      setLoading((p) => ({ ...p, linkedin: false }))
    }
  }

  const connectTwitch = async () => {
    setLoading((p) => ({ ...p, twitch: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=twitch')
      const { auth_url } = await apiService.connectTwitch(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Twitch.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Twitch') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Twitch.')
    } finally {
      setLoading((p) => ({ ...p, twitch: false }))
    }
  }

  const connectDropbox = async () => {
    setLoading((p: LoadingState) => ({ ...p, dropbox: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=dropbox')
      const { auth_url } = await apiService.connectDropbox(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Dropbox.') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Dropbox.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, dropbox: false }))
    }
  }

  const connectX = async () => {
    setLoading((p: LoadingState) => ({ ...p, x: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=x')
      const { auth_url } = await apiService.connectX(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à X.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à X') }
    } catch (e) {
      toast.error('Erreur lors de la connexion à X (Twitter).')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, x: false }))
    }
  }

  const connectReddit = async () => {
    setLoading((p: LoadingState) => ({ ...p, reddit: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=reddit')
      const { auth_url } = await apiService.connectReddit(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Reddit.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Reddit') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Reddit.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, reddit: false }))
    }
  }

  const connectDribbble = async () => {
    setLoading((p: LoadingState) => ({ ...p, dribbble: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=dribbble')
      const { auth_url } = await apiService.connectDribbble(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Dribbble.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Dribbble') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Dribbble.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, dribbble: false }))
    }
  }

  const connectTodoist = async () => {
    setLoading((p: LoadingState) => ({ ...p, todoist: true }))
    try {
      const returnUrl = ExpoLinking.createURL('oauth/connected?service=todoist')
      const { auth_url } = await apiService.connectTodoist(returnUrl)
      const res = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)
      if (res.type === 'success') { await refresh(); toast.success('Connexion réussie à Todoist.') }
      else if (res.type !== 'cancel') { toast.error('Erreur lors de la connexion à Todoist') }
    } catch (e) {
      toast.error('Erreur lors de la connexion Todoist.')
    } finally {
      setLoading((p: LoadingState) => ({ ...p, todoist: false }))
    }
  }

  const disconnect = (service: 'google' | 'discord' | 'outlook' | 'github' | 'spotify' | 'dropbox' | 'x' | 'notion' | 'trello' | 'gitlab' | 'linkedin' | 'twitch' | 'reddit' | 'dribbble' | 'todoist') => {
    Alert.alert('Confirmation', 'Déconnecter ce service ?', [
      { text: 'Annuler', style: 'cancel' },
      {
        text: 'Déconnecter', style: 'destructive', onPress: async () => {
          setLoading((p: LoadingState) => ({ ...p, [service]: true }))
          try {
            const svc = service === 'google' ? 'gmail' : service
            await apiService.disconnectService(svc)
            await refresh()
            toast.error(`Déconnexion réussie de ${service}.`)
          } catch (e) {
            toast.error(`Erreur lors de la déconnexion de ${service}.`)
          } finally {
            setLoading((p: LoadingState) => ({ ...p, [service]: false }))
          }
        }
      }
    ])
  }

  useEffect(() => { refresh() }, [])
  useFocusEffect(
    useCallback(() => {
      refresh()
    }, [])
  )

  const content = (
    <ScrollView style={styles.container} contentContainerStyle={{ padding: 16, paddingTop: 8 }}>
      <Text style={styles.title} accessibilityRole="header" accessibilityLabel="Connexions OAuth">Connexions OAuth</Text>

        <View style={styles.card} accessible accessibilityLabel="Google. Connexion de compte">
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/google.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Google Services</Text>
            </View>
            <View style={[styles.badge, googleConnected ? styles.badgeOk : styles.badgeKo]} accessibilityRole="text" accessibilityLabel={googleConnected ? 'Statut connecté' : 'Statut non connecté'}>
              <Text style={googleConnected ? styles.badgeOkText : styles.badgeKoText}>
                {googleConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Gmail, Calendar, Drive, Sheets, Docs, Tasks</Text>
          {googleConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('google')} danger disabled={loading.google} block accessibilityLabel="Déconnecter Google" accessibilityHint="Déconnecte votre compte Google" />
          ) : (
            <PrimaryButton title={loading.google ? 'Connexion...' : 'Connecter'} onPress={connectGoogle} block accessibilityLabel="Connecter Google" accessibilityHint="Ouvre la page d’autorisation Google" />
          )}
        </View>

        <View style={styles.card} accessible accessibilityLabel="Reddit. Connexion de compte">
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/todoist.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Todoist</Text>
            </View>
            <View style={[styles.badge, todoistConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={todoistConnected ? styles.badgeOkText : styles.badgeKoText}>
                {todoistConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Gérer vos tâches et projets automatiquement</Text>
          {todoistConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('todoist')} danger disabled={loading.todoist} block />
          ) : (
            <PrimaryButton title={loading.todoist ? 'Connexion...' : 'Connecter'} onPress={connectTodoist} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={icon('reddit')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Reddit</Text>
            </View>
            <View style={[styles.badge, redditConnected ? styles.badgeOk : styles.badgeKo]} accessibilityRole="text" accessibilityLabel={redditConnected ? 'Statut connecté' : 'Statut non connecté'}>
              <Text style={redditConnected ? styles.badgeOkText : styles.badgeKoText}>
                {redditConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Automatiser vos interactions sur Reddit</Text>
          {redditConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('reddit' as any)} danger disabled={loading.reddit} block accessibilityLabel="Déconnecter Reddit" accessibilityHint="Déconnecte votre compte Reddit" />
          ) : (
            <PrimaryButton title={loading.reddit ? 'Connexion...' : 'Connecter'} onPress={connectReddit} block accessibilityLabel="Connecter Reddit" accessibilityHint="Ouvre la page d’autorisation Reddit" />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={icon('dribbble')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Dribbble</Text>
            </View>
            <View style={[styles.badge, dribbbleConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={dribbbleConnected ? styles.badgeOkText : styles.badgeKoText}>
                {dribbbleConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Portfolio de designs et communauté</Text>
          {dribbbleConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('dribbble' as any)} danger disabled={loading.dribbble} block />
          ) : (
            <PrimaryButton title={loading.dribbble ? 'Connexion...' : 'Connecter'} onPress={connectDribbble} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={icon('notion')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Notion</Text>
            </View>
            <View style={[styles.badge, notionConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={notionConnected ? styles.badgeOkText : styles.badgeKoText}>
                {notionConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Connecter votre workspace Notion</Text>
          {notionConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('notion')} danger disabled={loading.notion} block />
          ) : (
            <PrimaryButton title={loading.notion ? 'Connexion...' : 'Connecter'} onPress={connectNotion} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={icon('trello')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Trello</Text>
            </View>
            <View style={[styles.badge, trelloConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={trelloConnected ? styles.badgeOkText : styles.badgeKoText}>
                {trelloConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Connecter vos tableaux, listes et cartes</Text>
          {trelloConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('trello')} danger disabled={loading.trello} block />
          ) : (
            <PrimaryButton title={loading.trello ? 'Connexion...' : 'Connecter'} onPress={connectTrello} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={{ uri: 'https://about.gitlab.com/images/press/logo/png/gitlab-icon-rgb.png' }} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>GitLab</Text>
            </View>
            <View style={[styles.badge, gitlabConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={gitlabConnected ? styles.badgeOkText : styles.badgeKoText}>
                {gitlabConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Gérer vos issues et projets GitLab</Text>
          {gitlabConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('gitlab')} danger disabled={loading.gitlab} block />
          ) : (
            <PrimaryButton title={loading.gitlab ? 'Connexion...' : 'Connecter'} onPress={connectGitLab} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={{ uri: 'https://cdn-icons-png.flaticon.com/512/174/174857.png' }} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>LinkedIn</Text>
            </View>
            <View style={[styles.badge, linkedinConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={linkedinConnected ? styles.badgeOkText : styles.badgeKoText}>
                {linkedinConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Partager et gérer vos publications professionnelles</Text>
          {linkedinConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('linkedin')} danger disabled={loading.linkedin} block />
          ) : (
            <PrimaryButton title={loading.linkedin ? 'Connexion...' : 'Connecter'} onPress={connectLinkedIn} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={icon('twitch')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Twitch</Text>
            </View>
            <View style={[styles.badge, twitchConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={twitchConnected ? styles.badgeOkText : styles.badgeKoText}>
                {twitchConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Automatiser vos streams et interactions Twitch</Text>
          {twitchConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('twitch')} danger disabled={loading.twitch} block />
          ) : (
            <PrimaryButton title={loading.twitch ? 'Connexion...' : 'Connecter'} onPress={connectTwitch} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/github.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>GitHub</Text>
            </View>
            <View style={[styles.badge, githubConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={githubConnected ? styles.badgeOkText : styles.badgeKoText}>
                {githubConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Gérer vos repositories et notifications automatiquement</Text>
          {githubConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('github')} danger disabled={loading.github} block />
          ) : (
            <PrimaryButton title={loading.github ? 'Connexion...' : 'Connecter'} onPress={connectGitHub} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/spotify.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Spotify</Text>
            </View>
            <View style={[styles.badge, spotifyConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={spotifyConnected ? styles.badgeOkText : styles.badgeKoText}>
                {spotifyConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Contrôler la musique et gérer vos playlists</Text>
          {spotifyConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('spotify')} danger disabled={loading.spotify} block />
          ) : (
            <PrimaryButton title={loading.spotify ? 'Connexion...' : 'Connecter'} onPress={connectSpotify} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/discord.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Discord</Text>
            </View>
            <View style={[styles.badge, discordConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={discordConnected ? styles.badgeOkText : styles.badgeKoText}>
                {discordConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Envoyer et recevoir des messages automatiquement</Text>
          {discordConnected ? (
            <>
              <OutlineButton title="Déconnecter" onPress={() => disconnect('discord')} danger disabled={loading.discord} block />
              <View style={{ height: 8 }} />
              <OutlineButton title="🤖 Inviter le bot" onPress={inviteDiscordBot} block accessibilityLabel="Inviter le bot Discord" />
            </>
          ) : (
            <>
              <PrimaryButton title={loading.discord ? 'Connexion...' : 'Connecter'} onPress={connectDiscord} block />
              <View style={{ height: 8 }} />
              <OutlineButton title="🤖 Inviter le bot" onPress={inviteDiscordBot} block accessibilityLabel="Inviter le bot Discord" />
            </>
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/dropbox.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Dropbox</Text>
            </View>
            <View style={[styles.badge, dropboxConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={dropboxConnected ? styles.badgeOkText : styles.badgeKoText}>
                {dropboxConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Service de stockage de fichiers Dropbox</Text>
          {dropboxConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('dropbox')} danger disabled={loading.dropbox} block />
          ) : (
            <PrimaryButton title={loading.dropbox ? 'Connexion...' : 'Connecter'} onPress={connectDropbox} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={{ uri: 'https://cdn-icons-png.flaticon.com/512/5969/5969020.png' }} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>X (Twitter)</Text>
            </View>
            <View style={[styles.badge, xConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={xConnected ? styles.badgeOkText : styles.badgeKoText}>
                {xConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Intéragir avec vos tweets et mentions</Text>
          {xConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('x')} danger disabled={loading.x} block />
          ) : (
            <PrimaryButton title={loading.x ? 'Connexion...' : 'Connecter'} onPress={connectX} block />
          )}
        </View>

        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowLeft}>
              <Image source={require('../../assets/images/outlook.png')} style={styles.icon} resizeMode="contain" />
              <Text style={styles.cardTitle}>Outlook</Text>
            </View>
            <View style={[styles.badge, outlookConnected ? styles.badgeOk : styles.badgeKo]}>
              <Text style={outlookConnected ? styles.badgeOkText : styles.badgeKoText}>
                {outlookConnected ? 'Connecté' : 'Non connecté'}
              </Text>
            </View>
          </View>
          <Text style={styles.cardDesc}>Envoyer et recevoir des emails via Microsoft Outlook</Text>
          {outlookConnected ? (
            <OutlineButton title="Déconnecter" onPress={() => disconnect('outlook')} danger disabled={loading.outlook} block />
          ) : (
            <PrimaryButton title={loading.outlook ? 'Connexion...' : 'Connecter'} onPress={connectOutlook} block />
          )}
        </View>
    </ScrollView>
  )

  if (embedded) {
    return <View style={{ flex: 1, backgroundColor: '#ffffff' }}>{content}</View>
  }
  return (
    <SafeAreaView style={styles.safe} edges={['top', 'left', 'right']}>
      {content}
    </SafeAreaView>
  )
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: '#ffffff' },
  container: { flex: 1 },
  title: { fontSize: 28, fontWeight: '900', color: '#0f172a', textAlign: 'center', marginBottom: 12 },
  card: { backgroundColor: '#fff', borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 16, padding: 16, marginBottom: 12, shadowColor: '#000', shadowOpacity: 0.05, shadowRadius: 8, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
  row: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  rowLeft: { flexDirection: 'row', alignItems: 'center' },
  icon: { width: 20, height: 20, marginRight: 8 },
  cardTitle: { fontSize: 16, fontWeight: '800', color: '#0f172a' },
  cardDesc: { color: '#64748b', marginTop: 6, marginBottom: 12 },
  badge: { paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, borderWidth: 1 },
  badgeOk: { backgroundColor: '#ecfdf5', borderColor: '#bbf7d0' },
  badgeKo: { backgroundColor: '#fef2f2', borderColor: '#fecaca' },
  badgeOkText: { color: '#166534', fontWeight: '800', fontSize: 12 },
  badgeKoText: { color: '#991b1b', fontWeight: '800', fontSize: 12 },
  secondaryBtn: { paddingVertical: 12, borderRadius: 12, alignItems: 'center', borderWidth: 1, borderColor: '#e2e8f0', backgroundColor: '#f1f5f9' },
  secondaryBtnText: { color: '#0f172a', fontWeight: '800' },
  info: { backgroundColor: '#fff', borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 12, padding: 16 },
  infoTitle: { fontWeight: '800', color: '#0f172a', marginBottom: 6 },
  infoText: { color: '#64748b' },
})

export default ConnectionsScreen
