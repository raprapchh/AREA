import React, { useEffect, useMemo, useRef, useState, useCallback } from 'react'
import { View, Text, StyleSheet, ActivityIndicator, TouchableOpacity, TextInput, ScrollView, Modal, Image, useWindowDimensions, KeyboardAvoidingView, Platform, ImageSourcePropType, Animated, Easing } from 'react-native'
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context'
import { useBottomTabBarHeight } from '@react-navigation/bottom-tabs'
import { LinearGradient } from 'expo-linear-gradient'
import { apiService, type Action, type Reaction, type Service, getAssetsBaseUrl } from '../services/api'
import { useAuth } from '../contexts/AuthContext'
import { useToast } from '../toast/ToastContext'
import { useNavigation, useFocusEffect, CommonActions } from '@react-navigation/native'
import { localizeActions, localizeReactions, localizeServices } from '../i18n'

type Param = {
  name: string
  type: 'string' | 'number' | 'textarea' | 'select' | 'datetime'
  description: string
  example?: string | number
  min?: number
  max?: number
  required?: boolean
  options?: Array<{ label: string; value: string | number }>
}

const Chip: React.FC<React.PropsWithChildren<{ active?: boolean; onPress?: () => void }>> = ({ active, onPress, children }) => (
  <TouchableOpacity onPress={onPress} style={[styles.chip, active && styles.chipActive]}>
    <Text style={[styles.chipText, active && styles.chipTextActive]}>{children}</Text>
  </TouchableOpacity>
)

const CreateAreaScreen: React.FC = () => {
  const [loading, setLoading] = useState(true)
  const navigation = useNavigation<any>()
  const toast = useToast()
  const [actions, setActions] = useState<Action[]>([])
  const [reactions, setReactions] = useState<Reaction[]>([])
  const [services, setServices] = useState<Service[]>([])
  const [connections, setConnections] = useState<string[]>([])

  const [selectedAction, setSelectedAction] = useState('')
  const [selectedReaction, setSelectedReaction] = useState('')
  const [actionParams, setActionParams] = useState<Param[]>([])
  const [reactionParams, setReactionParams] = useState<Param[]>([])
  const [actionParamsValues, setActionParamsValues] = useState<Record<string, any>>({})
  const [reactionParamsValues, setReactionParamsValues] = useState<Record<string, any>>({})
  const [dtPicker, setDtPicker] = useState<{ open: boolean; field?: string; y: number; m: number; d: number; hh: number; mm: number; apply?: (iso: string) => void } | null>(null)

  const [name, setName] = useState('')
  const [description, setDescription] = useState('')

  type Step = 1 | 2 | 3
  const [currentStep, setCurrentStep] = useState<Step>(1)
  const animX = useRef(new Animated.Value(0)).current
  const animOpacity = useRef(new Animated.Value(1)).current
  const [actionQuery, setActionQuery] = useState('')
  const [reactionQuery, setReactionQuery] = useState('')
  const [selectedActionServiceId, setSelectedActionServiceId] = useState('')
  const [selectedReactionServiceId, setSelectedReactionServiceId] = useState('')
  const [showActionModal, setShowActionModal] = useState(false)
  const [showReactionModal, setShowReactionModal] = useState(false)
  const [modalActionQuery, setModalActionQuery] = useState('')
  const [modalReactionQuery, setModalReactionQuery] = useState('')
  const [showActionParams, setShowActionParams] = useState(false)
  const [showReactionParams, setShowReactionParams] = useState(false)
  const [showActionErrors, setShowActionErrors] = useState(false)
  const [showReactionErrors, setShowReactionErrors] = useState(false)

  const resetForm = () => {
    setSelectedAction('')
    setSelectedReaction('')
    setSelectedActionServiceId('')
    setSelectedReactionServiceId('')
    setActionParams([])
    setReactionParams([])
    setActionParamsValues({})
    setReactionParamsValues({})
    setName('')
    setDescription('')
    setCurrentStep(1)
    setActionQuery('')
    setReactionQuery('')
    setShowActionParams(false)
    setShowReactionParams(false)
    setShowActionErrors(false)
    setShowReactionErrors(false)
  }

  const { width: winWidth } = useWindowDimensions()
  const insets = useSafeAreaInsets()
  const tabBarHeight = useBottomTabBarHeight()
  const isSmall = winWidth < 360
  const horizontalPadding = 16
  const gridGap = 10
  const [gridWAction, setGridWAction] = useState(0)
  const [gridWReaction, setGridWReaction] = useState(0)
  const approxInner = winWidth - horizontalPadding * 2 - 12 * 2
  const tileWidthAction = useMemo(() => {
    const w = gridWAction || approxInner
    return Math.max(120, Math.floor((w - gridGap) / 2))
  }, [gridWAction, approxInner])
  const tileWidthReaction = useMemo(() => {
    const w = gridWReaction || approxInner
    return Math.max(120, Math.floor((w - gridGap) / 2))
  }, [gridWReaction, approxInner])

  const { isAuthenticated } = useAuth()

  const tDisplay = useCallback((svc: Service | undefined, label: string): string => {
    const key = String(label || '').trim().toLowerCase()
    const svcName = String(svc?.name || '').toLowerCase()
    if (svcName === 'x' || svcName === 'twitter') {
      if (key === 'new mention') return 'Nouvelle mention'
    }
    return label
  }, [])

  useEffect(() => {
    const run = async () => {
      setLoading(true)
      try {
        const [a, r, s] = await Promise.all([
          apiService.getActions(),
          apiService.getReactions(),
          apiService.getServices(),
        ])
        try { console.log('[CreateArea] fetched actions:', a.length, 'reactions:', r.length, 'services:', s.length) } catch {}
        const svcMap: Record<string, string> = {}
        s.forEach((svc) => { svcMap[svc.id] = String(svc.name || '').toLowerCase() })
        const bannedActions: Record<string, Set<string>> = {
          gmail: new Set(['email_labeled']),
          linkedin: new Set(['new_post']),
        }
        const bannedReactions: Record<string, Set<string> | '*'> = {
          dribbble: '*',
          dropbox: new Set(['upload_to_dropbox', 'create_shared_link']),
          gmail: new Set(['add_gmail_label']),
          linkedin: new Set(['get_profile']),
          reddit: new Set(['get_user_info']),
        }
        const fa = a.filter(act => {
          const svc = svcMap[(act as any).service_id] || ''
          const ban = bannedActions[svc]
          return !(ban && (ban as Set<string>).has(String((act as any).name)))
        })
        const fr = r.filter(react => {
          const svc = svcMap[(react as any).service_id] || ''
          const ban = bannedReactions[svc]
          if (!ban) return true
          if (ban === '*') return false
          return !(ban as Set<string>).has(String((react as any).name))
        })
        setActions(localizeActions(fa)); setReactions(localizeReactions(fr)); setServices(localizeServices(s))
        try {
          const conn = await apiService.getConnections()
          const names = (conn.connections || []).map((c: any) => String(c.service || '').toLowerCase())
          setConnections(names)
        } catch {}
      } catch (e) {
        try { console.error('[CreateArea] load error:', e) } catch {}
        toast.error('Impossible de charger les données')
      } finally {
        setLoading(false)
      }
    }
    if (isAuthenticated) run()
  }, [isAuthenticated])

  useFocusEffect(
    useCallback(() => {
      const refreshConns = async () => {
        try {
          const conn = await apiService.getConnections()
          const names = (conn.connections || []).map((c: any) => String(c.service || '').toLowerCase())
          setConnections(names)
        } catch {}
      }
      if (isAuthenticated) refreshConns()
      resetForm()
    }, [])
  )

  const groupedActions = useMemo(() => groupByService(actions, services), [actions, services])
  const groupedReactions = useMemo(() => groupByService(reactions, services), [reactions, services])

  const actionServices = useMemo(() => groupedActions.map(g => g.service), [groupedActions])
  const reactionServices = useMemo(() => groupedReactions.map(g => g.service), [groupedReactions])

  const filteredActionServices = useMemo(() => {
    const q = actionQuery.trim().toLowerCase()
    if (!q) return actionServices
    return actionServices.filter(s => s.display_name.toLowerCase().includes(q) || s.name.toLowerCase().includes(q))
  }, [actionServices, actionQuery])

  const filteredReactionServices = useMemo(() => {
    const q = reactionQuery.trim().toLowerCase()
    if (!q) return reactionServices
    return reactionServices.filter(s => s.display_name.toLowerCase().includes(q) || s.name.toLowerCase().includes(q))
  }, [reactionServices, reactionQuery])

  const serviceOrder = ['discord', 'github', 'timer', 'gmail', 'google_calendar', 'google_drive', 'google_tasks', 'google_sheets', 'weather', 'outlook']
  const rank = (name: string) => {
    const i = serviceOrder.indexOf(name)
    return i === -1 ? Number.MAX_SAFE_INTEGER : i
  }
  const sortServices = (list: Service[]) => [...list].sort((a, b) => {
    const ra = rank(a.name)
    const rb = rank(b.name)
    if (ra !== rb) return ra - rb
    return a.display_name.localeCompare(b.display_name)
  })
  const sortedActionServices = useMemo(() => sortServices(filteredActionServices), [filteredActionServices])
  const sortedReactionServices = useMemo(() => sortServices(filteredReactionServices), [filteredReactionServices])

  const selectedActionDetails = useMemo(() => actions.find(a => a.id === selectedAction), [actions, selectedAction])
  const selectedReactionDetails = useMemo(() => reactions.find(r => r.id === selectedReaction), [reactions, selectedReaction])
  const selectedActionService = useMemo(
    () => services.find(s => s.id === (selectedActionDetails?.service_id || selectedActionServiceId)),
    [services, selectedActionDetails?.service_id, selectedActionServiceId]
  )
  const selectedReactionService = useMemo(
    () => services.find(s => s.id === (selectedReactionDetails?.service_id || selectedReactionServiceId)),
    [services, selectedReactionDetails?.service_id, selectedReactionServiceId]
  )

  const loadActionParams = async (id: string) => {
    if (!id) return
    try {
      const res = await apiService.getActionParams(id)
      setActionParams(localizeParamLabels(res.parameters as Param[]))
      setActionParamsValues({})
    } catch (e) {
      setActionParams([])
    }
  }

  const loadReactionParams = async (id: string) => {
    if (!id) return
    try {
      const res = await apiService.getReactionParams(id)
      setReactionParams(localizeParamLabels(res.parameters as Param[]))
      setReactionParamsValues({})
    } catch (e) {
      setReactionParams([])
    }
  }

  const localizeParamLabels = (params: Param[]): Param[] => {
    const map: Record<string, string> = {
      'Folder path': 'Chemin du dossier',
      'Path': 'Chemin',
      'File name': 'Nom du fichier',
      'File ID': 'ID du fichier',
      'Content': 'Contenu',
      'Post Text': 'Texte du post',
      'Tweet Text': 'Texte du tweet',
      'Page ID': 'ID de page',
      'Title': 'Titre',
      'New Title': 'Nouveau titre',
      'Owner': 'Propriétaire',
      'Repository': 'Dépôt',
      'Issue Number': "Numéro d'issue",
      'Label': 'Étiquette',
      'Body': 'Contenu',
      'Branch': 'Branche',
      'Head Branch': 'Branche source',
      'Base Branch': 'Branche de base',
      'Channel ID': 'ID du salon',
      'Message': 'Message',
      'Subject': 'Sujet',
      'Username': "Nom d’utilisateur",
      'To': 'Destinataire',
      'Text': 'Message',
      'Subreddit': 'Subreddit',
      'Post Title': 'Titre du post',
      'Post Content': 'Contenu du post',
      'Comment Text': 'Texte du commentaire',
      'Post ID': 'ID du post',
      'Tweet text': 'Texte du tweet',
      'Board ID': 'ID du tableau',
      'List name (optional)': 'Nom de la liste (optionnel)',
      'Card title': 'Titre de la carte',
      'Card ID': 'ID de la carte',
      'Comment': 'Commentaire',
      'Ignore cards with name starting (optional)': 'Ignorer les cartes commençant par (optionnel)',
      'Project ID or path': 'ID ou chemin du projet',
      'Issue IID': "IID de l'issue",
      'Note': 'Note',
      'Task Content': 'Contenu de la tâche',
      'Task ID': 'ID de la tâche',
      'Project ID': 'ID du projet',
      'Project ID (optional)': 'ID du projet (optionnel)',
      'Due Date': 'Date d’échéance',
      'Priority (1-4)': 'Priorité (1-4)',
      'Labels': 'Étiquettes',
      'Project Name': 'Nom du projet',
      'Color': 'Couleur',
      'Range': 'Plage',
      'Value': 'Valeur',
      'Event Title': "Titre de l’événement",
      'Start Date': 'Date de début',
      'End Date': 'Date de fin',
      'Start Time': 'Heure de début',
      'End Time': 'Heure de fin',
    }
    const placeholderMap: Record<string, string> = {
      'Leave empty for all projects': 'Laisser vide pour tous les projets',
      'Task name': 'Nom de la tâche',
      'Task description': 'Description de la tâche',
      'Project ID (optional)': 'ID du projet (optionnel)',
      'Project name': 'Nom du projet',
      'Color code': 'Code couleur',
      'Task ID': 'ID de la tâche',
      'Enter the message to send in chat': 'Saisissez le message à envoyer dans le chat',
      'Enter the new stream title': 'Saisissez le nouveau titre du stream',
      'Enter the text you want to share on LinkedIn (max 3000 characters)': 'Saisissez le texte à partager sur LinkedIn (max 3000 caractères)',
      'Hello from AREA bot!': 'Bonjour de la part du bot AREA !',
      'Your post title': 'Votre titre de post',
      'Your post content (optional)': 'Contenu du post (optionnel)',
      'e.g., programming': 'ex. programming',
      'e.g., reddit_user': 'ex. reddit_user',
      'e.g., abc123': 'ex. abc123',
      'Message subject': 'Sujet du message',
      'Your message': 'Votre message',
      'Your comment': 'Votre commentaire',
      'username': "Nom d’utilisateur",
      'repository-name': 'Nom du dépôt',
      'Issue title': "Titre de l’issue",
      'Issue description': "Description de l’issue",
      'PR title': 'Titre de la PR',
      'PR description': 'Description de la PR',
      'feature-branch': 'branche-fonctionnelle',
      '[AREA]': '[AREA]',
      '/new-folder': '/nouveau-dossier',
      '/path/file.txt': '/chemin/fichier.txt',
      'note.txt': 'note.txt',
      'Hello': 'Bonjour',
      'Hello from AREA': 'Bonjour de la part d’AREA !',
    }
    return (params || []).map((p) => {
      const raw = (p?.description || (p as any)?.label || '') as string
      const repl = map[raw]
      const np: Param = { ...p }
      if (repl) { np.description = repl; (np as any).label = repl }
      const curPh = (np as any).placeholder
      if (typeof curPh === 'string' && placeholderMap[curPh]) {
        ;(np as any).placeholder = placeholderMap[curPh]
      }
      const curEx = (np as any).example
      if (typeof curEx === 'string' && placeholderMap[curEx]) {
        ;(np as any).example = placeholderMap[curEx]
      }
      if ((np as any).options && Array.isArray((np as any).options)) {
        ;(np as any).options = (np as any).options.map((opt: any) => ({
          ...opt,
          label: map[String(opt?.label)] || opt?.label,
        }))
      }
      return np
    })
  }

  const isFilled = (v: any) => {
    if (v === null || v === undefined) return false
    if (typeof v === 'string') return v.trim().length > 0
    return true
  }

  const validateRequiredParams = (params: Param[], values: Record<string, any>, kind: 'Action' | 'Réaction'): boolean => {
    const missing: string[] = []
    for (const p of params) {
      if (p.required && !isFilled(values[p.name])) {
        missing.push(p.description || p.name)
      }
    }
    if (missing.length) {
      const list = missing.join(', ')
      toast.error(`Champs requis (${kind}) manquants : ${list}`)
      return false
    }
    return true
  }

  const isParamFilled = (v: any): boolean => {
    if (v === null || v === undefined) return false
    if (typeof v === 'string') return v.trim().length > 0
    return true
  }

  const handleCreate = async () => {
    if (!selectedAction || !selectedReaction || !name.trim()) {
      toast.error("Veuillez sélectionner une action, une réaction et saisir un nom pour votre AREA.")
      return
    }
    const OAUTH_SERVICES = new Set(['gmail','google','discord','outlook','github','spotify','dropbox','x','google_calendar','google_drive','google_sheets','google_tasks','trello','gitlab','twitch'])
    const findServiceById = (id?: string) => services.find(s => s.id === (id || ''))
    const actionSvc = selectedActionDetails ? findServiceById(selectedActionDetails.service_id) : undefined
    const reactionSvc = selectedReactionDetails ? findServiceById(selectedReactionDetails.service_id) : undefined

    const normalize = (n?: string) => (String(n || '').toLowerCase())
    const serviceNames = [normalize(actionSvc?.name), normalize(reactionSvc?.name)]
    const requiresOAuth = (n?: string) => {
      if (!n) return false
      if (OAUTH_SERVICES.has(n)) return true
      if (n.startsWith('google_')) return true
      return false
    }
    const required = serviceNames.filter(n => requiresOAuth(n))

    const isConnectedTo = (n: string) => {
      if (n === 'google' || n === 'gmail') {
        return connections.includes('google') || connections.includes('gmail')
      }
      if (n.startsWith('google_')) {
        return connections.includes('google') || connections.includes('gmail')
      }
      return connections.includes(n)
    }
    const missing = Array.from(new Set(required.filter(n => !isConnectedTo(n))))
    if (missing.length) {
      const labelFor = (n: string) => {
        if (n.startsWith('google_')) {
          const gmail = services.find(s => s.name === 'gmail' || s.name === 'google')
          return gmail?.display_name || 'Google (Gmail)'
        }
        const svc = services.find(s => s.name === n || (n === 'gmail' && s.name === 'google') || (n === 'google' && s.name === 'gmail'))
        return svc?.display_name || (n.charAt(0).toUpperCase() + n.slice(1))
      }
      const list = missing.map(labelFor).join(', ')
      toast.error(`Connexion requise : veuillez vous connecter au(x) service(s) suivant(s) avant de créer cette AREA : ${list}`)
      return
    }

    if (!validateRequiredParams(actionParams, actionParamsValues, 'Action')) return
    if (!validateRequiredParams(reactionParams, reactionParamsValues, 'Réaction')) return
    try {
      await apiService.createArea({
        action_id: selectedAction,
        reaction_id: selectedReaction,
        name,
        description: description || undefined,
        action_params: Object.keys(actionParamsValues).length ? actionParamsValues : undefined,
        reaction_params: Object.keys(reactionParamsValues).length ? reactionParamsValues : undefined,
      })
      toast.success('AREA créée avec succès !')
      // Réinitialise l’écran pour la prochaine création
      resetForm()
      // Redirige vers la liste des applets et force l’actualisation
      try {
        navigation.dispatch(CommonActions.navigate({ name: 'Applets', params: { refresh: Date.now() } as any }))
      } catch {}
    } catch (e) {
      toast.error("Erreur lors de la création de l'AREA")
    }
  }

  const mapIconName = (name: string): string => {
    if (name === 'google') return 'gmail'
    if (name === 'microsoft' || name === 'office' || name === 'ms_outlook') return 'outlook'
    return name
  }

  const resolveServiceIcon = (svc: Service): string | undefined => {
    const base = getAssetsBaseUrl()
    const url = (svc as any).icon_url as string | undefined
    if (url && /^https?:\/\//i.test(url)) return url
    if (url) return `${base}${url.startsWith('/') ? '' : '/'}${url}`
    const iconName = mapIconName(svc.name)
    return `${base}/icons/${iconName}.png`
  }

  const localIconMap: Record<string, ImageSourcePropType> = {
    discord: require('../../assets/images/discord.png'),
    github: require('../../assets/images/github.png'),
    gmail: require('../../assets/images/gmail.png'),
    spotify: require('../../assets/images/spotify.png'),
    google_calendar: require('../../assets/images/google_calendar.png'),
    google_drive: require('../../assets/images/google_drive.png'),
    google_sheets: require('../../assets/images/google_sheets.png'),
    google_tasks: require('../../assets/images/google_task.png'),
    outlook: require('../../assets/images/outlook.png'),
    timer: require('../../assets/images/timer.png'),
    weather: require('../../assets/images/weather.png'),
    todoist: require('../../assets/images/todoist.png'),
  }

  const getServiceImageSource = (svc: Service): ImageSourcePropType => {
    const key = mapIconName(svc.name)
    return localIconMap[key] ?? ({ uri: resolveServiceIcon(svc) } as any)
  }

  const renderParamField = (param: Param, values: Record<string, any>, setValues: (v: Record<string, any>) => void, showErrors?: boolean) => {
    const invalid = !!showErrors && !!param.required && !isParamFilled(values[param.name])
    const commonProps = {
      style: [styles.input, invalid && styles.inputInvalid],
      placeholder: (((param as any).placeholder ?? param.example ?? param.description) ?? '').toString(),
      value: values[param.name]?.toString?.() ?? '',
      onChangeText: (v: string) => {
        if (param.type === 'number') {
          // Supprime tout sauf chiffres
          const digits = v.replace(/[^0-9]/g, '')
          if (digits === '') { setValues({ ...values, [param.name]: '' }); return }
          let n = parseInt(digits, 10)
          if (typeof param.min === 'number') n = Math.max(param.min, n)
          if (typeof param.max === 'number') n = Math.min(param.max, n)
          setValues({ ...values, [param.name]: n })
        } else {
          setValues({ ...values, [param.name]: coerceValue(param.type, v) })
        }
      },
    }
    if (param.type === 'select' && param.options?.length) {
      return (
        <View key={param.name} style={{ marginBottom: 12 }}>
          <Text style={[styles.label, invalid && styles.labelInvalid]}>{param.description}</Text>
          <View style={[styles.chipsRow, invalid && styles.invalidBox]}>
            {param.options.map(opt => (
              <Chip
                key={String(opt.value)}
                active={values[param.name] === opt.value}
                onPress={() => setValues({ ...values, [param.name]: opt.value })}
              >
                {opt.label}
              </Chip>
            ))}
          </View>
        </View>
      )
    }
    if (param.type === 'datetime') {
      const display = values[param.name]?.toString?.() || ''
      return (
        <View key={param.name} style={{ marginBottom: 12 }}>
          <Text style={[styles.label, invalid && styles.labelInvalid]}>{param.description}</Text>
          <TouchableOpacity
            activeOpacity={0.85}
            onPress={() => {
              const now = new Date()
              let y = now.getFullYear(), m = now.getMonth() + 1, d = now.getDate(), hh = now.getHours(), mmv = now.getMinutes()
              const cur = String(display)
              const m1 = cur.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})/)
              if (m1) { y = parseInt(m1[1],10); m = parseInt(m1[2],10); d = parseInt(m1[3],10); hh = parseInt(m1[4],10); mmv = parseInt(m1[5],10) }
              setDtPicker({
                open: true,
                field: param.name,
                y, m, d, hh, mm: mmv,
                apply: (iso: string) => setValues({ ...values, [param.name]: iso })
              })
            }}
          >
            <View style={[styles.input, invalid && styles.inputInvalid, { height: 44, justifyContent: 'center' }]}>
              <Text style={{ color: display ? '#0f172a' : '#94a3b8' }}>{display || 'mm/dd/yyyy,  --:--  --'}</Text>
            </View>
          </TouchableOpacity>
        </View>
      )
    }
    return (
      <View key={param.name} style={{ marginBottom: 12 }}>
        <Text style={[styles.label, invalid && styles.labelInvalid]}>{param.description}</Text>
        {param.type === 'textarea' ? (
          <TextInput {...commonProps} multiline numberOfLines={4} />
        ) : (
          <TextInput
            {...commonProps}
            keyboardType={param.type === 'number' ? 'numeric' : 'default'}
            // Empêche les dépassements via le clavier virtuel (retouche finale à l'édition)
            onEndEditing={(e) => {
              const raw = e.nativeEvent.text || ''
              if (param.type === 'number') {
                const digits = raw.replace(/[^0-9]/g, '')
                if (digits === '') { setValues({ ...values, [param.name]: '' }); return }
                let n = parseInt(digits, 10)
                if (typeof param.min === 'number') n = Math.max(param.min, n)
                if (typeof param.max === 'number') n = Math.min(param.max, n)
                setValues({ ...values, [param.name]: n })
                return
              }
              try {
                const svcName = (selectedReactionService as any)?.name || (selectedReactionDetails as any)?.service?.name
                if (String(svcName).toLowerCase() === 'trello' && param.name === 'card_id') {
                  let v = raw.trim()
                  const low = v.toLowerCase()
                  if (low.includes('trello.com/')) {
                    const segs = v.replace(/^https?:\/\//i, '').split('/')
                    const idx = segs.findIndex(s => ['c','card','cards'].includes(s.toLowerCase()))
                    if (idx >= 0 && segs[idx+1]) {
                      v = segs[idx+1]
                    }
                    v = v.split('?')[0].split('#')[0]
                  }
                  setValues({ ...values, [param.name]: v })
                }
              } catch {}
            }}
          />
        )}
      </View>
    )
  }

  const actionsOfSelectedService = useMemo(() => {
    if (!selectedActionServiceId) return [] as Action[]
    return actions.filter(a => a.service_id === selectedActionServiceId)
  }, [actions, selectedActionServiceId])

  const reactionsOfSelectedService = useMemo(() => {
    if (!selectedReactionServiceId) return [] as Reaction[]
    return reactions.filter(r => r.service_id === selectedReactionServiceId)
  }, [reactions, selectedReactionServiceId])

  const filteredModalActions = useMemo(() => {
    const q = modalActionQuery.trim().toLowerCase()
    if (!q) return actionsOfSelectedService
    return actionsOfSelectedService.filter(a => a.display_name.toLowerCase().includes(q))
  }, [actionsOfSelectedService, modalActionQuery])

  const filteredModalReactions = useMemo(() => {
    const q = modalReactionQuery.trim().toLowerCase()
    if (!q) return reactionsOfSelectedService
    return reactionsOfSelectedService.filter(r => r.display_name.toLowerCase().includes(q))
  }, [reactionsOfSelectedService, modalReactionQuery])

  const openActionService = (serviceId: string) => {
    setSelectedActionServiceId(serviceId)
    setSelectedAction('')
    setActionParams([])
    setActionParamsValues({})
    setShowActionParams(false)
    setModalActionQuery('')
    setShowActionModal(true)
  }

  const openReactionService = (serviceId: string) => {
    setSelectedReactionServiceId(serviceId)
    setSelectedReaction('')
    setReactionParams([])
    setReactionParamsValues({})
    setShowReactionParams(false)
    setModalReactionQuery('')
    setShowReactionModal(true)
  }

  const pickAction = async (actionId: string) => {
    setSelectedAction(actionId)
    await loadActionParams(actionId)
    setShowActionParams(true)
  }

  const pickReaction = async (reactionId: string) => {
    setSelectedReaction(reactionId)
    await loadReactionParams(reactionId)
    setShowReactionParams(true)
  }

  const run = (animation: Animated.CompositeAnimation) => new Promise<void>((resolve) => animation.start(() => resolve()))

  const animateToStep = async (direction: 'next' | 'back', to: Step) => {
    const outX = direction === 'next' ? -40 : 40
    await run(Animated.parallel([
      Animated.timing(animX, { toValue: outX, duration: 350, easing: Easing.ease, useNativeDriver: true }),
      Animated.timing(animOpacity, { toValue: 0, duration: 350, easing: Easing.ease, useNativeDriver: true }),
    ]))
    setCurrentStep(to)
    animX.setValue(direction === 'next' ? 40 : -40)
    animOpacity.setValue(0)
    await run(Animated.parallel([
      Animated.timing(animX, { toValue: 0, duration: 350, easing: Easing.ease, useNativeDriver: true }),
      Animated.timing(animOpacity, { toValue: 1, duration: 350, easing: Easing.ease, useNativeDriver: true }),
    ]))
  }

  const confirmActionSelection = () => {
    const missing: string[] = []
    for (const p of actionParams) {
      if (p?.required && !isParamFilled(actionParamsValues[p.name])) missing.push(p.description || p.name)
    }
    if (missing.length) {
      setShowActionErrors(true)
      toast.error(`Champs requis (Action) manquants : ${missing.join(', ')}`)
      return
    }
    setShowActionErrors(false)
    setShowActionModal(false)
    animateToStep('next', 2)
  }

  const confirmReactionSelection = () => {
    const missing: string[] = []
    for (const p of reactionParams) {
      if (p?.required && !isParamFilled(reactionParamsValues[p.name])) missing.push(p.description || p.name)
    }
    if (missing.length) {
      setShowReactionErrors(true)
      toast.error(`Champs requis (Réaction) manquants : ${missing.join(', ')}`)
      return
    }
    setShowReactionErrors(false)
    setShowReactionModal(false)
    animateToStep('next', 3)
  }

  const canNext = useMemo(() => {
    if (currentStep === 1) return !!selectedAction
    if (currentStep === 2) return !!selectedReaction
    return false
  }, [currentStep, selectedAction, selectedReaction])

  const canCreate = useMemo(() => !!selectedAction && !!selectedReaction && !!name.trim(), [selectedAction, selectedReaction, name])

  const goNext = () => {
    if (currentStep === 1 && !selectedAction) return
    if (currentStep === 2 && !selectedReaction) return
    const to = currentStep === 1 ? 2 : 3
    animateToStep('next', to as Step)
  }

  const goBack = () => {
    const to = currentStep === 3 ? 2 : 1
    animateToStep('back', to as Step)
  }

  if (loading) {
    return (
      <SafeAreaView style={[styles.safe, { justifyContent: 'center', alignItems: 'center' }]} edges={['top', 'left', 'right']}>
        <ActivityIndicator size="large" />
      </SafeAreaView>
    )
  }

  const bottomOffset = Math.max(0, tabBarHeight - 87)
  return (
    <SafeAreaView style={styles.safe} edges={['top', 'left', 'right']}>
      <ScrollView style={styles.container} contentContainerStyle={{ padding: 16, paddingTop: 8, paddingBottom: 120 }}>
        <Text style={styles.title}>Composer une nouvelle AREA</Text>
        <Text style={styles.subtitle}>Assemble une <Text style={styles.bold}>Action</Text> et une <Text style={styles.bold}>Réaction</Text> entre tes services favoris.</Text>

        <View style={styles.stepper}>
          <View style={[styles.step, (currentStep >= 1) && styles.stepDone]}>
            <View style={styles.stepNum}><Text style={styles.stepNumInner}>1</Text></View>
            <Text style={styles.stepText}>Action</Text>
          </View>
          <View style={[styles.stepLine, (selectedAction ? styles.stepLineDone : null)]} />
          <View style={[styles.step, (currentStep >= 2) && styles.stepDone]}>
            <View style={styles.stepNum}><Text style={styles.stepNumInner}>2</Text></View>
            <Text style={styles.stepText}>Réaction</Text>
          </View>
          <View style={[styles.stepLine, (selectedReaction ? styles.stepLineDone : null)]} />
          <View style={[styles.step, (currentStep >= 3) && styles.stepDone]}>
            <View style={styles.stepNum}><Text style={styles.stepNumInner}>3</Text></View>
            <Text style={styles.stepText}>Détails</Text>
          </View>
        </View>

        <Animated.View style={{ transform: [{ translateX: animX }], opacity: animOpacity }}>
        {currentStep === 1 && (
          <View style={styles.card}>
            <Text style={styles.cardTitle}>Choisir l'Action</Text>
            <TextInput
              style={[styles.input, { marginBottom: 10 }]}
              placeholder="🔎 Rechercher action/service"
              value={actionQuery}
              onChangeText={setActionQuery}
            />
            <View style={styles.grid} onLayout={(e) => setGridWAction(e.nativeEvent.layout.width)}>
              {sortedActionServices.map(svc => (
                <TouchableOpacity key={svc.id} onPress={() => openActionService(svc.id)} style={[styles.svcTile, { width: tileWidthAction }, selectedActionServiceId === svc.id && styles.svcTileSelected]}>
                  <Image source={getServiceImageSource(svc)} style={styles.svcIcon} />
                  <Text style={styles.svcName}>{svc.display_name}</Text>
                </TouchableOpacity>
              ))}
            </View>
            {selectedActionDetails && (
              <View style={{ marginTop: 10 }}>
                <Text style={styles.meta}>Sélection: {selectedActionService?.display_name} — {selectedActionDetails.display_name}</Text>
              </View>
            )}
          </View>
        )}

        {currentStep === 2 && (
          <View style={styles.card}>
            <Text style={styles.cardTitle}>Choisir la Réaction</Text>
            <TextInput
              style={[styles.input, { marginBottom: 10 }]}
              placeholder="🔎 Rechercher réaction/service"
              value={reactionQuery}
              onChangeText={setReactionQuery}
            />
            <View style={styles.grid} onLayout={(e) => setGridWReaction(e.nativeEvent.layout.width)}>
              {sortedReactionServices.map(svc => (
                <TouchableOpacity key={svc.id} onPress={() => openReactionService(svc.id)} style={[styles.svcTile, { width: tileWidthReaction }, selectedReactionServiceId === svc.id && styles.svcTileSelected]}>
                  <Image source={getServiceImageSource(svc)} style={styles.svcIcon} />
                  <Text style={styles.svcName}>{svc.display_name}</Text>
                </TouchableOpacity>
              ))}
            </View>
            {selectedReactionDetails && (
              <View style={{ marginTop: 10 }}>
                <Text style={styles.meta}>Sélection: {selectedReactionService?.display_name} — {selectedReactionDetails.display_name}</Text>
              </View>
            )}
          </View>
        )}

        {currentStep === 3 && (
          <KeyboardAvoidingView behavior={Platform.select({ ios: 'padding', android: undefined })}>
          <View style={styles.card}>
            <Text style={styles.cardTitle}>Détails & résumé</Text>
            <View style={[styles.summaryRow, isSmall && { flexDirection: 'column' }]}>
              <View style={styles.summaryCol}>
                <Text style={styles.summaryTitle}>Action</Text>
                {selectedActionDetails && (
                  <View style={styles.summaryChip}>
                    {selectedActionService ? (
                      <Image source={getServiceImageSource(selectedActionService)} style={styles.svcIconSmall} />
                    ) : null}
                    <View style={styles.summaryTextWrap}>
                      <Text style={styles.summaryService} numberOfLines={1} ellipsizeMode='tail'>{selectedActionService?.display_name}</Text>
                      <Text style={styles.summarySub} numberOfLines={2} ellipsizeMode='tail'>{tDisplay(selectedActionService, selectedActionDetails.display_name)}</Text>
                    </View>
                  </View>
                )}
              </View>
              <View style={styles.summaryCol}>
                <Text style={styles.summaryTitle}>Réaction</Text>
                {selectedReactionDetails && (
                  <View style={styles.summaryChip}>
                    {selectedReactionService ? (
                      <Image source={getServiceImageSource(selectedReactionService)} style={styles.svcIconSmall} />
                    ) : null}
                    <View style={styles.summaryTextWrap}>
                      <Text style={styles.summaryService} numberOfLines={1} ellipsizeMode='tail'>{selectedReactionService?.display_name}</Text>
                      <Text style={styles.summarySub} numberOfLines={2} ellipsizeMode='tail'>{tDisplay(selectedReactionService, selectedReactionDetails.display_name)}</Text>
                    </View>
                  </View>
                )}
              </View>
            </View>

            <Text style={[styles.label, { marginTop: 8 }]} accessibilityRole="header">Nom de l'AREA</Text>
            <TextInput style={styles.input} value={name} onChangeText={setName} placeholder="Nom de votre AREA" accessibilityLabel="Nom de l'AREA" />
            <Text style={[styles.label, { marginTop: 8 }]} accessibilityRole="header">Description (optionnel)</Text>
            <TextInput style={styles.input} value={description} onChangeText={setDescription} placeholder="Description de votre AREA" accessibilityLabel="Description de l'AREA" />
          </View>
          </KeyboardAvoidingView>
        )}
        </Animated.View>
      </ScrollView>

      <View style={[styles.sticky, { bottom: bottomOffset }]}>
        <View style={[styles.stickyInner, styles.stickyInnerOverflow]}>
          <View style={styles.badgeRow}>
            <View style={styles.badge}>
              <Text numberOfLines={1} ellipsizeMode='tail' style={[styles.badgeText, canCreate && { color: '#166534' }]}>{canCreate ? 'Prêt à créer' : 'Complète les étapes'}</Text>
            </View>
          </View>
          <View style={styles.actionsRow}>
            <TouchableOpacity disabled={currentStep === 1} onPress={goBack} style={[styles.btnGhost, styles.btnGhostSm, styles.half, currentStep === 1 && { opacity: 0.6 }]}>
              <Text style={[styles.btnGhostText, isSmall ? styles.btnTextSm : styles.btnTextMd]}>Retour</Text>
            </TouchableOpacity>
            {currentStep < 3 ? (
              <TouchableOpacity disabled={!canNext} onPress={goNext} style={styles.half}>
                <LinearGradient colors={['#3b82f6', '#1d4ed8']} style={[styles.primaryBtn, styles.fill, !canNext && { opacity: 0.6 }]}>
                  <Text style={[styles.primaryBtnText, isSmall ? styles.btnTextSm : styles.btnTextMd]}>Suivant</Text>
                </LinearGradient>
              </TouchableOpacity>
            ) : (
              <TouchableOpacity disabled={!canCreate} onPress={handleCreate} style={styles.half}>
                <LinearGradient colors={['#3b82f6', '#1d4ed8']} style={[styles.primaryBtn, styles.fill, !canCreate && { opacity: 0.6 }]}>
                  <Text style={[styles.primaryBtnText, isSmall ? styles.btnTextSm : styles.btnTextMd]}>Créer l'AREA</Text>
                </LinearGradient>
              </TouchableOpacity>
            )}
          </View>
        </View>
      </View>

      <Modal visible={showActionModal} transparent animationType="fade" onRequestClose={() => setShowActionModal(false)}>
        <View style={styles.modalBackdrop}>
          <View style={styles.modalCard}>
            <View style={styles.modalHeader}>
              <View style={styles.modalHeaderLeft}>
                {selectedActionService ? (
                  <Image source={getServiceImageSource(selectedActionService)} style={styles.modalIcon} />
                ) : null}
                <Text style={styles.modalTitle}>{selectedActionService?.display_name || 'Action'}</Text>
              </View>
            </View>
            {!showActionParams ? (
              <>
                <TextInput style={[styles.input, { marginBottom: 10 }]} placeholder="Rechercher une action" value={modalActionQuery} onChangeText={setModalActionQuery} />
                <View style={styles.modalGrid}>
                  {filteredModalActions.map(act => (
                    <TouchableOpacity key={act.id} style={[styles.tile, styles.tileTwoCol, selectedAction === act.id && styles.tileSelected]} onPress={() => pickAction(act.id)}>
                      <Text style={styles.tileText}>{tDisplay(selectedActionService, act.display_name)}</Text>
                    </TouchableOpacity>
                  ))}
                </View>
                <View style={{ height: 6 }} />
                <TouchableOpacity onPress={() => setShowActionModal(false)} style={styles.btnGhost}><Text style={styles.btnGhostText}>Fermer</Text></TouchableOpacity>
              </>
            ) : (
              <>
                <Text style={styles.paramsTitle} accessibilityRole="header">Paramètres de l'Action</Text>
                <ScrollView style={{ maxHeight: 280 }}>
                  {actionParams.map(p => renderParamField(p, actionParamsValues, setActionParamsValues, showActionErrors))}
                </ScrollView>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 12 }}>
                  <TouchableOpacity onPress={() => setShowActionParams(false)} style={styles.btnGhost}><Text style={styles.btnGhostText}>Retour</Text></TouchableOpacity>
                  <TouchableOpacity onPress={confirmActionSelection}>
                    <LinearGradient colors={['#3b82f6', '#1d4ed8']} style={styles.primaryBtn}>
                      <Text style={styles.primaryBtnText}>Valider</Text>
                    </LinearGradient>
                  </TouchableOpacity>
                </View>
              </>
            )}
          </View>
        </View>
      </Modal>
      <Modal visible={!!dtPicker?.open} transparent animationType="fade" onRequestClose={() => setDtPicker(null)}>
        <View style={styles.modalBackdrop}>
            <View style={[styles.modalCard, { maxWidth: 360 }]}>
              <Text style={styles.modalTitle}>Sélectionner la date et l’heure</Text>
            <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 8 }}>
              <View style={{ flex: 1, marginRight: 4 }}>
                <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Jour</Text>
                <View style={styles.stepRow}>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, d: Math.max(1, p.d - 1) })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                  <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.d ?? 1).padStart(2, '0')}</Text>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, d: Math.min(31, p.d + 1) })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                </View>
              </View>
              <View style={{ flex: 1, marginHorizontal: 4 }}>
                <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Mois</Text>
                <View style={styles.stepRow}>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, m: Math.max(1, p.m - 1) })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                  <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.m ?? 1).padStart(2, '0')}</Text>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, m: Math.min(12, p.m + 1) })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                </View>
              </View>
              <View style={{ flex: 1, marginLeft: 4 }}>
                <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Année</Text>
                <View style={[styles.stepRow, styles.stepRowTight]}>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, y: Math.max(1970, p.y - 1) })} style={[styles.stepBtn, styles.stepBtnSm]}><Text>-</Text></TouchableOpacity>
                  <Text style={[styles.stepVal, styles.stepValTight]} numberOfLines={1}>{dtPicker?.y ?? 2025}</Text>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, y: Math.min(2100, p.y + 1) })} style={[styles.stepBtn, styles.stepBtnSm]}><Text>+</Text></TouchableOpacity>
                </View>
              </View>
            </View>
            <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 12 }}>
              <View style={{ flex: 1, marginRight: 4 }}>
                <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Heure</Text>
                <View style={styles.stepRow}>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, hh: (p.hh + 23) % 24 })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                  <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.hh ?? 0).padStart(2, '0')}</Text>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, hh: (p.hh + 1) % 24 })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                </View>
              </View>
              <View style={{ flex: 1, marginLeft: 4 }}>
                <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Minutes</Text>
                <View style={styles.stepRow}>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, mm: (p.mm + 55) % 60 })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                  <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.mm ?? 0).padStart(2, '0')}</Text>
                  <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, mm: (p.mm + 5) % 60 })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                </View>
              </View>
            </View>
            <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: 12 }}>
              <TouchableOpacity onPress={() => { const t = new Date(); setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth()+1, d: t.getDate(), hh: 9, mm: 0 }) }} style={styles.chip}><Text style={styles.chipText}>Aujourd’hui 09:00</Text></TouchableOpacity>
              <TouchableOpacity onPress={() => { const t = new Date(); t.setDate(t.getDate()+1); setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth()+1, d: t.getDate(), hh: 9, mm: 0 }) }} style={styles.chip}><Text style={styles.chipText}>Demain 09:00</Text></TouchableOpacity>
              <TouchableOpacity onPress={() => { const t = new Date(); setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth()+1, d: t.getDate(), hh: t.getHours(), mm: Math.floor(t.getMinutes()/5)*5 }) }} style={styles.chip}><Text style={styles.chipText}>Maintenant</Text></TouchableOpacity>
            </View>
            <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 8, marginTop: 16 }}>
              <TouchableOpacity style={[styles.btnGhost, { flex: 1, marginRight: 6 }]} onPress={() => setDtPicker(null)}>
                <Text style={styles.btnGhostText}>Annuler</Text>
              </TouchableOpacity>
              <TouchableOpacity style={[styles.primaryBtn, { flex: 1, marginLeft: 6 }]} onPress={() => {
                if (!dtPicker) return
                const pad = (n:number)=>String(n).padStart(2,'0')
                const iso = `${dtPicker.y}-${pad(dtPicker.m)}-${pad(dtPicker.d)}T${pad(dtPicker.hh)}:${pad(dtPicker.mm)}`
                dtPicker.apply && dtPicker.apply(iso)
                setDtPicker(null)
              }}>
                <Text style={styles.primaryBtnText}>Valider</Text>
              </TouchableOpacity>
            </View>
          </View>
        </View>
      </Modal>

      <Modal visible={showReactionModal} transparent animationType="fade" onRequestClose={() => setShowReactionModal(false)}>
        <View style={styles.modalBackdrop}>
          <View style={styles.modalCard}>
            <View style={styles.modalHeader}>
              <View style={styles.modalHeaderLeft}>
                {selectedReactionService ? (
                  <Image source={getServiceImageSource(selectedReactionService)} style={styles.modalIcon} />
                ) : null}
                <Text style={styles.modalTitle}>{selectedReactionService?.display_name || 'Réaction'}</Text>
              </View>
            </View>
            {!showReactionParams ? (
              <>
                <TextInput style={[styles.input, { marginBottom: 10 }]} placeholder="Rechercher une réaction" value={modalReactionQuery} onChangeText={setModalReactionQuery} />
                <View style={styles.modalGrid}>
                  {filteredModalReactions.map(r => (
                    <TouchableOpacity key={r.id} style={[styles.tile, styles.tileTwoCol, selectedReaction === r.id && styles.tileSelected]} onPress={() => pickReaction(r.id)}>
                      <Text style={styles.tileText}>{tDisplay(selectedReactionService, r.display_name)}</Text>
                    </TouchableOpacity>
                  ))}
                </View>
                <View style={{ height: 6 }} />
                <TouchableOpacity onPress={() => setShowReactionModal(false)} style={styles.btnGhost}><Text style={styles.btnGhostText}>Fermer</Text></TouchableOpacity>
              </>
            ) : (
              <>
                <Text style={styles.paramsTitle} accessibilityRole="header">Paramètres de la Réaction</Text>
                <ScrollView style={{ maxHeight: 280 }}>
                  {reactionParams.map(p => renderParamField(p, reactionParamsValues, setReactionParamsValues, showReactionErrors))}
                </ScrollView>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 12 }}>
                  <TouchableOpacity onPress={() => setShowReactionParams(false)} style={styles.btnGhost}><Text style={styles.btnGhostText}>Retour</Text></TouchableOpacity>
                  <TouchableOpacity onPress={confirmReactionSelection}>
                    <LinearGradient colors={['#3b82f6', '#1d4ed8']} style={styles.primaryBtn}>
                      <Text style={styles.primaryBtnText}>Valider</Text>
                    </LinearGradient>
                  </TouchableOpacity>
                </View>
              </>
            )}
          </View>
        </View>
      </Modal>
      </SafeAreaView>
  )
}

function groupByService<T extends { service_id: string }>(list: T[], services: Service[]) {
  const map = new Map<string, { service: Service; items: T[] }>()
  for (const item of list) {
    const svc = services.find(s => s.id === item.service_id)
    if (!svc) continue
    if (!map.has(svc.id)) map.set(svc.id, { service: svc, items: [] })
    map.get(svc.id)!.items.push(item)
  }
  return Array.from(map.values()).sort((a, b) => a.service.display_name.localeCompare(b.service.display_name))
}

function coerceValue(type: Param['type'], v: string) {
  if (type === 'number') {
    const n = Number(v)
    return isNaN(n) ? '' : n
  }
  return v
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: '#ffffff' },
  container: { flex: 1 },
  title: { fontSize: 28, fontWeight: '900', color: '#0f172a', textAlign: 'center', marginBottom: 4 },
  subtitle: { textAlign: 'center', color: '#64748b', marginBottom: 12 },
  bold: { fontWeight: '900', color: '#0f172a' },
  card: { backgroundColor: '#fff', borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 16, padding: 12, marginBottom: 12, shadowColor: '#000', shadowOpacity: 0.05, shadowRadius: 8, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
  cardTitle: { fontSize: 16, fontWeight: '800', color: '#0f172a', marginBottom: 8 },
  label: { fontSize: 13, fontWeight: '600', color: '#334155', marginBottom: 6 },
  input: { borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 8, paddingVertical: 8, paddingHorizontal: 10, fontSize: 14, backgroundColor: '#f8fafc' },
  inputInvalid: { borderColor: '#ef4444' },
  labelInvalid: { color: '#b91c1c' },
  row: { flexDirection: 'row', gap: 8 },
  chipsRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
  invalidBox: { borderWidth: 1, borderColor: '#ef4444', borderRadius: 8, padding: 6 },
  chip: { paddingHorizontal: 10, paddingVertical: 8, borderRadius: 999, backgroundColor: '#eef2ff', borderWidth: 1, borderColor: '#e5e7eb' },
  chipActive: { backgroundColor: '#dbeafe', borderColor: '#bfdbfe' },
  chipText: { color: '#334155', fontWeight: '700' },
  chipTextActive: { color: '#1d4ed8' },
  smallLabel: { fontSize: 12, color: '#475569', marginBottom: 3, fontWeight: '700', flexShrink: 1 },
  stepRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 8, paddingHorizontal: 3, paddingVertical: 5, backgroundColor: '#fff', flexShrink: 1 },
  stepBtn: { width: 24, height: 24, borderRadius: 6, backgroundColor: '#f1f5f9', alignItems: 'center', justifyContent: 'center' },
  stepVal: { fontWeight: '800', color: '#0f172a', minWidth: 36, textAlign: 'center', flexShrink: 1 },
  stepBtnSm: { width: 20, height: 24 },
  stepValTight: { minWidth: 40, letterSpacing: 0 },
  stepRowTight: { paddingHorizontal: 2 },
  group: { marginBottom: 8 },
  groupTitle: { fontSize: 13, fontWeight: '800', color: '#1f2937', marginBottom: 6 },
  groupItems: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
  paramsTitle: { fontWeight: '800', color: '#0f172a', marginBottom: 8 },
  wrapList: { gap: 10 },
  createBtn: { marginTop: 12, paddingVertical: 12, borderRadius: 10, alignItems: 'center' },
  createBtnText: { color: '#ffffff', fontWeight: '800' },
  stepper: { flexDirection: 'row', alignItems: 'center', gap: 6, justifyContent: 'center', marginBottom: 12 },
  step: { flexDirection: 'row', alignItems: 'center', gap: 4, paddingHorizontal: 6, paddingVertical: 4, borderRadius: 14, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#f8fafc' },
  stepDone: { backgroundColor: '#eff6ff', borderColor: '#bfdbfe' },
  stepNum: { width: 20, height: 20, borderRadius: 999, borderWidth: 2, borderColor: '#bfdbfe', alignItems: 'center', justifyContent: 'center' },
  stepNumInner: { fontWeight: '900', fontSize: 12, color: '#1d4ed8', includeFontPadding: true, textAlign: 'center', textAlignVertical: 'center', transform: [{ translateY: -2 }] },
  stepText: { fontWeight: '800', color: '#0f172a', fontSize: 13 },
  stepLine: { width: 18, height: 2, backgroundColor: '#e5e7eb' },
  stepLineDone: { backgroundColor: '#3b82f6' },
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: 10, justifyContent: 'space-between' },
  svcTile: { padding: 14, borderRadius: 14, borderWidth: 1, borderColor: '#e5e7eb', alignItems: 'center', backgroundColor: '#ffffff' },
  svcTileSelected: { borderColor: '#bfdbfe', backgroundColor: '#eff6ff' },
  svcIcon: { width: 42, height: 42, marginBottom: 8, borderRadius: 8 },
  svcIconSmall: { width: 24, height: 24, marginRight: 8, borderRadius: 6 },
  svcName: { fontWeight: '800', color: '#0f172a' },
  meta: { color: '#64748b' },
  summaryRow: { flexDirection: 'row', gap: 12 },
  summaryCol: { flex: 1, minWidth: '48%' },
  summaryTitle: { fontWeight: '800', color: '#0f172a', marginBottom: 6 },
  summaryChip: { flexDirection: 'row', alignItems: 'center', gap: 8, borderWidth: 1, borderColor: '#e5e7eb', padding: 12, borderRadius: 12, backgroundColor: '#f8fafc', minHeight: 68 },
  summaryService: { fontWeight: '800', color: '#0f172a' },
  summarySub: { color: '#64748b', fontWeight: '600' },
  summaryTextWrap: { flex: 1, minWidth: 0 },
  sticky: { position: 'absolute', left: 16, right: 16, bottom: 12 },
  stickyInner: { flexDirection: 'column', alignItems: 'stretch', gap: 8, padding: 12, borderRadius: 14, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: 'rgba(255,255,255,0.95)' },
  stickyInnerOverflow: { overflow: 'hidden' },
  badgeRow: { width: '100%' },
  badge: { paddingHorizontal: 12, paddingVertical: 8, borderRadius: 999, backgroundColor: '#f1f5f9', borderWidth: 1, borderColor: '#e5e7eb' },
  badgeText: { fontWeight: '800', color: '#334155' },
  primaryBtn: { height: 40, paddingHorizontal: 14, borderRadius: 10, alignItems: 'center', justifyContent: 'center', backgroundColor: '#3b82f6' },
  fill: { width: '100%' },
  primaryBtnText: { color: '#ffffff', fontWeight: '800' },
  btnGhost: { height: 40, paddingHorizontal: 14, borderRadius: 10, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#f8fafc', alignItems: 'center', justifyContent: 'center' },
  btnGhostSm: { height: 36, paddingHorizontal: 12, borderRadius: 10, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#f8fafc', alignItems: 'center', justifyContent: 'center' },
  btnFlex: { flex: 1 },
  btnGhostText: { fontWeight: '800', color: '#0f172a' },
  actionsRow: { width: '100%', flexDirection: 'row', gap: 10, alignItems: 'stretch', justifyContent: 'space-between' },
  half: { width: '48%' },
  btnTextMd: { fontSize: 14 },
  btnTextSm: { fontSize: 14 },
  modalBackdrop: { flex: 1, backgroundColor: 'rgba(0,0,0,0.4)', justifyContent: 'center', padding: 16 },
  modalCard: { backgroundColor: '#ffffff', borderRadius: 16, borderWidth: 1, borderColor: '#e5e7eb', padding: 14, maxHeight: '85%' },
  modalHeader: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 8 },
  modalHeaderLeft: { flexDirection: 'row', alignItems: 'center', gap: 8 },
  modalIcon: { width: 28, height: 28, borderRadius: 6 },
  modalTitle: { fontWeight: '900', color: '#0f172a', fontSize: 18 },
  modalGrid: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, justifyContent: 'space-between' },
  tile: { paddingVertical: 12, paddingHorizontal: 14, borderRadius: 12, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#f8fafc' },
  tileTwoCol: { width: '48%' },
  tileSelected: { borderColor: '#bfdbfe', backgroundColor: '#eff6ff' },
  tileText: { fontWeight: '800', color: '#0f172a' },
})

export default CreateAreaScreen
