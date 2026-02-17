<template>
  <div>
    <AppHeader />
    <main id="main-content" class="container" role="main">
      <h1 class="title">🔗 Connexions OAuth</h1>
      <p class="description">Connecter vos comptes pour utiliser les services dans vos AREA</p>

      <section class="cards" aria-label="Liste des connexions OAuth disponibles">
        <article class="connection-card elev-card lift" aria-labelledby="google-heading">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/gmail.png" alt="" />
            </div>
            <div class="service-details">
              <h3 id="google-heading">Google Services</h3>
              <p>Gmail, Calendar, Drive, Sheets, Docs, Tasks</p>
              <div class="status" :class="googleConnected ? 'ok' : 'ko'" role="status">
                {{ googleConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!googleConnected"
              type="button"
              class="btn primary"
              :disabled="loading.google"
              @click.prevent="connectGoogle"
              aria-label="Connecter le compte Google"
            >
              {{ loading.google ? 'Connexion...' : 'Connecter Google' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.google"
              @click.prevent="disconnectOAuth('google')"
              aria-label="Déconnecter le compte Google"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/trello.png" alt="Trello" />
            </div>
            <div class="service-details">
              <h3>Trello</h3>
              <p>Connecter vos tableaux, listes et cartes Trello</p>
              <div class="status" :class="trelloConnected ? 'ok' : 'ko'">
                {{ trelloConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!trelloConnected"
              type="button"
              class="btn primary"
              :disabled="loading.trello"
              @click.prevent="connectTrello"
            >
              {{ loading.trello ? 'Connexion...' : 'Connecter Trello' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.trello"
              @click.prevent="disconnectOAuth('trello')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/discord.png" alt="Discord" />
            </div>
            <div class="service-details">
              <h3>Discord</h3>
              <p>Envoyer et recevoir des messages automatiquement</p>
              <div class="status" :class="discordConnected ? 'ok' : 'ko'">
                {{ discordConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!discordConnected"
              type="button"
              class="btn primary"
              :disabled="loading.discord"
              @click.prevent="connectDiscord"
            >
              {{ loading.discord ? 'Connexion...' : 'Connecter Discord' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.discord"
              @click.prevent="disconnectOAuth('discord')"
            >
              Déconnecter
            </button>
            <a 
              href="https://discord.com/oauth2/authorize?client_id=1427808038387187834&scope=bot&permissions=68608" 
              target="_blank" 
              class="btn secondary bot-invite-btn"
              title="Inviter le bot AREA sur votre serveur Discord pour utiliser les actions de lecture/envoi de messages"
            >
              🤖 Inviter le bot
            </a>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/outlook.png" alt="Outlook" />
            </div>
            <div class="service-details">
              <h3>Outlook</h3>
              <p>Envoyer et recevoir des emails via Microsoft Outlook</p>
              <div class="status" :class="outlookConnected ? 'ok' : 'ko'">
                {{ outlookConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!outlookConnected"
              type="button"
              class="btn primary"
              :disabled="loading.outlook"
              @click.prevent="connectOutlook"
            >
              {{ loading.outlook ? 'Connexion...' : 'Connecter Outlook' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.outlook"
              @click.prevent="disconnectOAuth('outlook')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/github.png" alt="GitHub" />
            </div>
            <div class="service-details">
              <h3>GitHub</h3>
              <p>Gérer vos repositories et notifications automatiquement</p>
              <div class="status" :class="githubConnected ? 'ok' : 'ko'">
                {{ githubConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!githubConnected"
              type="button"
              class="btn primary"
              :disabled="loading.github"
              @click.prevent="connectGitHub"
            >
              {{ loading.github ? 'Connexion...' : 'Connecter GitHub' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.github"
              @click.prevent="disconnectOAuth('github')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/spotify.png" alt="Spotify" />
            </div>
            <div class="service-details">
              <h3>Spotify</h3>
              <p>Contrôler votre musique et gérer vos playlists automatiquement</p>
              <div class="status" :class="spotifyConnected ? 'ok' : 'ko'">
                {{ spotifyConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!spotifyConnected"
              type="button"
              class="btn primary"
              :disabled="loading.spotify"
              @click.prevent="connectSpotify"
            >
              {{ loading.spotify ? 'Connexion...' : 'Connecter Spotify' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.spotify"
              @click.prevent="disconnectOAuth('spotify')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/dropbox.png" alt="Dropbox" />
            </div>
            <div class="service-details">
              <h3>Dropbox</h3>
              <p>Uploader des fichiers et créer des liens partagés automatiquement</p>
              <div class="status" :class="dropboxConnected ? 'ok' : 'ko'">
                {{ dropboxConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!dropboxConnected"
              type="button"
              class="btn primary"
              :disabled="loading.dropbox"
              @click.prevent="connectDropbox"
            >
              {{ loading.dropbox ? 'Connexion...' : 'Connecter Dropbox' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.dropbox"
              @click.prevent="disconnectOAuth('dropbox')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/x.png" alt="X (Twitter)" />
            </div>
            <div class="service-details">
              <h3>X (Twitter)</h3>
              <p>Intéragir avec vos tweets et mentions automatiquement</p>
              <div class="status" :class="xConnected ? 'ok' : 'ko'">
                {{ xConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!xConnected"
              type="button"
              class="btn primary"
              :disabled="loading.x"
              @click.prevent="connectX"
            >
              {{ loading.x ? 'Connexion...' : 'Connecter X' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.x"
              @click.prevent="disconnectOAuth('x')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/notion.png" alt="Notion" />
            </div>
            <div class="service-details">
              <h3>Notion</h3>
              <p>Connecter votre workspace Notion pour automatiser des bases</p>
              <div class="status" :class="notionConnected ? 'ok' : 'ko'">
                {{ notionConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!notionConnected"
              type="button"
              class="btn primary"
              :disabled="loading.notion"
              @click.prevent="connectNotion"
            >
              {{ loading.notion ? 'Connexion...' : 'Connecter Notion' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.notion"
              @click.prevent="disconnectOAuth('notion')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <svg class="brand" width="28" height="28" viewBox="0 0 256 236" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="GitLab">
                <path fill="#FC6D26" d="M128 235.57L0 86.1h64l64 149.47z"/>
                <path fill="#E24329" d="M128 235.57L256 86.1h-64L128 235.57z"/>
                <path fill="#FCA326" d="M0 86.1l128 149.47L64 86.1H0z"/>
                <path fill="#FCA326" d="M256 86.1l-128 149.47L192 86.1h64z"/>
                <path fill="#E24329" d="M64 86.1l64 149.47L160 86.1H64z"/>
              </svg>
            </div>
            <div class="service-details">
              <h3>GitLab</h3>
              <p>Gérer vos issues et projets GitLab automatiquement</p>
              <div class="status" :class="gitlabConnected ? 'ok' : 'ko'">{{ gitlabConnected ? 'Connecté' : 'Non connecté' }}</div>
            </div>
          </div>
          <div class="connection-actions">
            <button v-if="!gitlabConnected" type="button" class="btn primary" :disabled="loading.gitlab" @click.prevent="connectGitLab">{{ loading.gitlab ? 'Connexion...' : 'Connecter GitLab' }}</button>
            <button v-else type="button" class="btn ghost danger" :disabled="loading.gitlab" @click.prevent="disconnectOAuth('gitlab')">Déconnecter</button>
          </div>
        </article>

        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/linkedin.png" alt="LinkedIn" />
            </div>
            <div class="service-details">
              <h3>LinkedIn</h3>
              <p>Partager et gérer vos publications professionnelles</p>
              <div class="status" :class="linkedinConnected ? 'ok' : 'ko'">
                {{ linkedinConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!linkedinConnected"
              type="button"
              class="btn primary"
              :disabled="loading.linkedin"
              @click.prevent="connectLinkedIn"
            >
              {{ loading.linkedin ? 'Connexion...' : 'Connecter LinkedIn' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.linkedin"
              @click.prevent="disconnectOAuth('linkedin')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/twitch.png" alt="Twitch" />
            </div>
            <div class="service-details">
              <h3>Twitch</h3>
              <p>Automatiser vos streams et interactions Twitch</p>
              <div class="status" :class="twitchConnected ? 'ok' : 'ko'">
                {{ twitchConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!twitchConnected"
              type="button"
              class="btn primary"
              :disabled="loading.twitch"
              @click.prevent="connectTwitch"
            >
              {{ loading.twitch ? 'Connexion...' : 'Connecter Twitch' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.twitch"
              @click.prevent="disconnectOAuth('twitch')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/reddit.png" alt="Reddit" />
            </div>
            <div class="service-details">
              <h3>Reddit</h3>
              <p>Automatiser vos posts et interactions sur Reddit</p>
              <div class="status" :class="redditConnected ? 'ok' : 'ko'">
                {{ redditConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!redditConnected"
              type="button"
              class="btn primary"
              :disabled="loading.reddit"
              @click.prevent="connectReddit"
            >
              {{ loading.reddit ? 'Connexion...' : 'Connecter Reddit' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.reddit"
              @click.prevent="disconnectOAuth('reddit')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/dribbble.png" alt="Dribbble" />
            </div>
            <div class="service-details">
              <h3>Dribbble</h3>
              <p>Portfolio de designs et communauté de créatifs</p>
              <div class="status" :class="dribbbleConnected ? 'ok' : 'ko'">
                {{ dribbbleConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!dribbbleConnected"
              type="button"
              class="btn primary"
              :disabled="loading.dribbble"
              @click.prevent="connectDribbble"
            >
              {{ loading.dribbble ? 'Connexion...' : 'Connecter Dribbble' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.dribbble"
              @click.prevent="disconnectOAuth('dribbble')"
            >
              Déconnecter
            </button>
          </div>
        </article>
        <article class="connection-card elev-card lift">
          <div class="service-info">
            <div class="service-icon" aria-hidden="true">
              <img class="brand" src="/icons/todoist.png" alt="Todoist" />
            </div>
            <div class="service-details">
              <h3>Todoist</h3>
              <p>Gérer vos tâches et projets automatiquement</p>
              <div class="status" :class="todoistConnected ? 'ok' : 'ko'">
                {{ todoistConnected ? 'Connecté' : 'Non connecté' }}
              </div>
            </div>
          </div>
          <div class="connection-actions">
            <button
              v-if="!todoistConnected"
              type="button"
              class="btn primary"
              :disabled="loading.todoist"
              @click.prevent="connectTodoist"
            >
              {{ loading.todoist ? 'Connexion...' : 'Connecter Todoist' }}
            </button>
            <button
              v-else
              type="button"
              class="btn ghost danger"
              :disabled="loading.todoist"
              @click.prevent="disconnectOAuth('todoist')"
            >
              Déconnecter
            </button>
          </div>
        </article>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import AppHeader from '../components/layout/AppHeader.vue'
import { apiService } from '@/services/api'
import { toast } from '@/services/toast'
import { useRouter } from 'vue-router'

const googleConnected = ref(false)
const discordConnected = ref(false)
const outlookConnected = ref(false)
const githubConnected = ref(false)
const spotifyConnected = ref(false)
const dropboxConnected = ref(false)
const dribbbleConnected = ref(false)
const xConnected = ref(false)
const notionConnected = ref(false)
const trelloConnected = ref(false)
const linkedinConnected = ref(false)
const twitchConnected = ref(false)
const redditConnected = ref(false)
const gitlabConnected = ref(false)
const todoistConnected = ref(false)
const loading = ref({
  google: false,
  discord: false,
  outlook: false,
  github: false,
  spotify: false,
  dropbox: false,
  dribbble: false,
  x: false,
  notion: false,
  trello: false,
  gitlab: false,
  linkedin: false,
  twitch: false,
  todoist: false,
  reddit: false,
})
const router = useRouter()

const checkConnections = async () => {
  try {
    const connections = await apiService.getConnections()
    const names = (connections.connections || []).map((c: any) => String(c.service || '').toLowerCase())
  googleConnected.value = names.includes('gmail') || names.includes('google')
  discordConnected.value = names.includes('discord')
  outlookConnected.value = names.includes('outlook')
  githubConnected.value = names.includes('github')
  spotifyConnected.value = names.includes('spotify')
  dropboxConnected.value = names.includes('dropbox')
  dribbbleConnected.value = names.includes('dribbble')
  xConnected.value = names.includes('x')
  notionConnected.value = names.includes('notion')
  trelloConnected.value = names.includes('trello')
  linkedinConnected.value = names.includes('linkedin')
  twitchConnected.value = names.includes('twitch')
  redditConnected.value = names.includes('reddit')
  gitlabConnected.value = names.includes('gitlab')
  todoistConnected.value = names.includes('todoist')
  } catch (error) {
    console.error('Erreur lors de la vérification des connexions:', error)
  }
}

const connectGoogle = async () => {
  loading.value.google = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=gmail`
    const response = await apiService.connectGoogle({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')

    window.location.assign(url)

    setTimeout(() => {
      if (window.location.href === url) return
      try { window.location.href = url } catch {}
    }, 50)

    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Google:', error)
    toast.error('Erreur lors de la connexion à Google.')
  } finally {
    loading.value.google = false
  }
}

const connectDiscord = async () => {
  loading.value.discord = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const response = await apiService.connectDiscord()
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Discord:', error)
    toast.error('Erreur lors de la connexion à Discord.')
  } finally {
    loading.value.discord = false
  }
}

const connectOutlook = async () => {
  loading.value.outlook = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=outlook`
    const response = await apiService.connectOutlook({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Outlook:', error)
    toast.error('Erreur lors de la connexion à Outlook.')
  } finally {
    loading.value.outlook = false
  }
}

const connectGitHub = async () => {
  loading.value.github = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=github`
    const response = await apiService.connectGitHub({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion GitHub:', error)
    toast.error('Erreur lors de la connexion à GitHub.')
  } finally {
    loading.value.github = false
  }
}

const connectSpotify = async () => {
  loading.value.spotify = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const response = await apiService.connectSpotify()
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Spotify:', error)
    toast.error('Erreur lors de la connexion à Spotify.')
  } finally {
    loading.value.spotify = false
  }
}

const connectDropbox = async () => {
  loading.value.dropbox = true
  try {
    const response = await apiService.connectDropbox()
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Dropbox:', error)
    toast.error('Erreur lors de la connexion Dropbox. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.dropbox = false
  }
}

const connectDribbble = async () => {
  loading.value.dribbble = true
  try {
    const response = await apiService.connectDribbble()
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Dribbble:', error)
    toast.error('Erreur lors de la connexion Dribbble. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.dribbble = false
  }
}

const connectX = async () => {
  loading.value.x = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=x`
    const response = await apiService.connectX({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion X:', error)
    toast.error('Erreur lors de la connexion X. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.x = false
  }
}

const connectNotion = async () => {
  loading.value.notion = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=notion`
    const response = await apiService.connectNotion({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Notion:', error)
    toast.error('Erreur lors de la connexion à Notion. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.notion = false
  }
}

const connectTrello = async () => {
  loading.value.trello = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=trello`
    const response = await apiService.connectTrello({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Trello:', error)
    toast.error('Erreur lors de la connexion à Trello. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.trello = false
  }
}

const connectGitLab = async () => {
  loading.value.gitlab = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=gitlab`
    const response = await apiService.connectGitLab({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion GitLab:', error)
    toast.error('Erreur lors de la connexion à GitLab. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.gitlab = false
  }
}

const connectLinkedIn = async () => {
  loading.value.linkedin = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=linkedin`
    const response = await apiService.connectLinkedIn({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion LinkedIn:', error)
    toast.error('Erreur lors de la connexion à LinkedIn. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.linkedin = false
  }
}

const connectTwitch = async () => {
  loading.value.twitch = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=twitch`
    const response = await apiService.connectTwitch({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Twitch:', error)
    toast.error('Erreur lors de la connexion à Twitch. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.twitch = false
  }
}

const connectReddit = async () => {
  loading.value.reddit = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=reddit`
    const response = await apiService.connectReddit({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Reddit:', error)
    toast.error('Erreur lors de la connexion à Reddit. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.reddit = false
  }
}

const connectTodoist = async () => {
  loading.value.todoist = true
  try {
    try { localStorage.setItem('oauthReturn', '/connections') } catch {}
    const returnTo = `${window.location.origin}/connections?oauth=1&service=todoist`
    const response = await apiService.connectTodoist({ returnTo })
    const url = response.auth_url
    if (!url) throw new Error('Auth URL manquante')
    window.location.assign(url)
    setTimeout(() => { try { window.location.href = url } catch {} }, 50)
    setTimeout(() => {
      const a = document.createElement('a')
      a.href = url
      a.rel = 'noopener'
      a.target = '_self'
      document.body.appendChild(a)
      a.click()
      a.remove()
    }, 100)
  } catch (error) {
    console.error('Erreur lors de la connexion Todoist:', error)
    toast.error('Erreur lors de la connexion à Todoist. Vérifiez la configuration OAuth.')
  } finally {
    loading.value.todoist = false
  }
}

const disconnectOAuth = async (service: string) => {
  const aliasMap: Record<string, string> = {
    'google': 'gmail',
    'google_calendar': 'gmail',
    'google_drive': 'gmail',
    'google_sheets': 'gmail',
    'google_tasks': 'gmail',
  }

  const svc = (service || '').toLowerCase()
  const apiName = aliasMap[svc] || svc

  if (loading.value[svc as keyof typeof loading.value]) return
  loading.value[svc as keyof typeof loading.value] = true

  try {
    await apiService.disconnectService(apiName)
    await checkConnections()
    const pretty = aliasMap[svc] === 'gmail' || svc === 'google' ? 'Gmail' : svc.charAt(0).toUpperCase() + svc.slice(1)
    toast.success(`Déconnexion réussie de ${pretty}.`)
  } catch (error) {
    console.error(`Erreur lors de la déconnexion ${svc}:`, error)
    const pretty = aliasMap[svc] === 'gmail' || svc === 'google' ? 'Gmail' : svc.charAt(0).toUpperCase() + svc.slice(1)
    toast.error(`Erreur lors de la déconnexion de ${pretty}.`)
  } finally {
    loading.value[svc as keyof typeof loading.value] = false
  }
}

onMounted(async () => {
  const params = new URLSearchParams(window.location.search)
  const status = params.get('status')
  const service = (params.get('service') || '').toLowerCase()
  const message = params.get('message')

  try {
    const ret = localStorage.getItem('oauthReturn') || ''
    if (status && service && ret === '/services') {
      localStorage.removeItem('oauthReturn')
      router.replace({ path: '/services', query: { status, service, ...(message ? { message } : {}) } })
      return
    }
  } catch {}

  if (status && service) {
    const label = ['google','gmail'].includes(service) ? 'Gmail' : service.charAt(0).toUpperCase() + service.slice(1)
    if (status === 'success') {
      toast.success(`Connexion réussie à ${label}.`)
    } else if (status === 'error') {
      toast.error(message ? decodeURIComponent(message) : 'Erreur de connexion au service')
    }
    const url = new URL(window.location.href)
    url.search = ''
    window.history.replaceState({}, '', url.toString())
  }

  if (!status) {
    const oauth = params.get('oauth')
    const service = (params.get('service') || '').toLowerCase()
    if (oauth === '1' && service) {
      const apiName = service === 'google' ? 'gmail' : service
      const labels: Record<string, string> = {
        'google': 'Gmail',
        'gmail': 'Gmail',
        'todoist': 'Todoist',
      }
      const label = labels[service] || service.charAt(0).toUpperCase() + service.slice(1)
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

  await checkConnections()
})
</script>

<style scoped>
.title { font-size: 32px; font-weight: 900; color: var(--text); margin: 6px 0 8px; text-align: center; }
.description { color: var(--text-muted); text-align: center; margin: 0 0 18px; }

.cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(360px, 1fr)); gap: 20px; }

.connection-card { display: grid; grid-template-columns: 1fr auto; align-items: center; padding: 18px; border-radius: 14px; border: 1px solid var(--border); background: var(--bg-elev); box-shadow: var(--shadow); min-height: 168px; }
.service-info { display: grid; grid-template-columns: 60px 1fr; gap: 12px; align-items: center; }
.service-icon { font-size: 24px; width: 60px; height: 60px; display: grid; place-items: center; border-radius: 12px; background: var(--muted); border: 1px solid var(--border); overflow: hidden; }
.service-icon img.brand { width: 28px; height: 28px; max-width: 80%; max-height: 80%; display: block; object-fit: contain; }
.service-icon .brand { width: 28px; height: 28px; max-width: 80%; max-height: 80%; display: block; }
.service-details h3 { margin: 0; color: var(--text); font-size: 16px; }
.service-details p { margin: 4px 0 8px; color: var(--text-muted); font-size: 13px; }

.status { display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 999px; font-weight: 800; font-size: 12px; border: 1px solid var(--border); background: var(--muted-2); color: var(--text-muted); }
.status.ok { background: var(--success-bg); border-color: var(--success-border); color: var(--success-text); }
.status.ko { background: var(--danger-bg); border-color: var(--danger-border); color: var(--danger-text); }

.connection-actions { display: flex; flex-direction: column; gap: 8px; align-self: center; justify-self: end; }
.connection-actions .btn { min-width: 160px; height: 36px; padding: 0 14px; display: inline-flex; align-items: center; justify-content: center; white-space: nowrap; text-decoration: none; }
.bot-invite-btn { font-size: 13px !important; }
.btn.ghost.danger { border: 1px solid var(--danger-border); color: var(--danger-text); background: var(--bg-elev); }
.btn.ghost.danger:hover { filter: brightness(1.03); }

.setup-info { margin-top: 16px; padding: 16px; background: var(--bg-elev); border: 1px solid var(--border); border-radius: 14px; box-shadow: var(--shadow); }
.setup-info h3 { margin: 0 0 8px 0; color: var(--text); }
.setup-info p { margin: 0 0 10px 0; color: var(--text-muted); }
.setup-info code { background: var(--muted); padding: 2px 6px; border-radius: 6px; }
.warning { background: var(--danger-bg); color: var(--danger-text); padding: 12px; border-radius: 10px; border: 1px solid var(--danger-border); }

/* Responsive Design */
@media (max-width: 900px) {
  .connection-actions .btn { min-width: 148px; }
}

@media (max-width: 768px) {
  .title {
    font-size: 26px;
  }
  
  .description {
    font-size: 14px;
    margin-bottom: 16px;
  }
  
  .cards {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  
  .connection-card {
    grid-template-columns: 1fr;
    row-gap: 14px;
    padding: 16px;
    min-height: auto;
  }
  
  .service-info {
    grid-template-columns: 56px 1fr;
  }
  
  .service-icon {
    width: 56px;
    height: 56px;
  }
  
  .service-icon img.brand,
  .service-icon .brand {
    width: 26px;
    height: 26px;
  }
  
  .service-details h3 {
    font-size: 15px;
  }
  
  .service-details p {
    font-size: 12px;
  }
  
  .status {
    font-size: 11px;
    padding: 3px 8px;
  }
  
  .connection-actions {
    justify-self: stretch;
    gap: 10px;
  }
  
  .connection-actions .btn {
    width: 100%;
    min-width: 0;
    height: 40px;
    font-size: 14px;
  }
  
  .bot-invite-btn {
    font-size: 12px !important;
  }
  
  .setup-info {
    padding: 14px;
    margin-top: 14px;
  }
  
  .setup-info h3 {
    font-size: 15px;
  }
  
  .setup-info p {
    font-size: 13px;
  }
  
  .warning {
    padding: 10px;
    font-size: 13px;
  }
}

@media (max-width: 480px) {
  .title {
    font-size: 22px;
    margin: 4px 0 6px;
  }
  
  .description {
    font-size: 13px;
  }
  
  .cards {
    gap: 14px;
  }
  
  .connection-card {
    padding: 14px;
    row-gap: 12px;
  }
  
  .service-info {
    grid-template-columns: 48px 1fr;
    gap: 10px;
  }
  
  .service-icon {
    width: 48px;
    height: 48px;
  }
  
  .service-icon img.brand,
  .service-icon .brand {
    width: 24px;
    height: 24px;
  }
  
  .service-details h3 {
    font-size: 14px;
  }
  
  .service-details p {
    font-size: 11px;
    margin: 3px 0 6px;
  }
  
  .status {
    font-size: 10px;
    padding: 2px 7px;
  }
  
  .connection-actions {
    gap: 8px;
  }
  
  .connection-actions .btn {
    height: 38px;
    font-size: 13px;
    padding: 0 12px;
  }
  
  .bot-invite-btn {
    font-size: 11px !important;
  }
  
  .setup-info {
    padding: 12px;
  }
  
  .setup-info h3 {
    font-size: 14px;
  }
  
  .setup-info p {
    font-size: 12px;
  }
  
  .setup-info code {
    font-size: 11px;
  }
}
</style>
