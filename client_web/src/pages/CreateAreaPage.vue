<template>
  <div>
    <AppHeader />
    <div class="hero">
      <div class="hero-inner container">
        <div class="hero-left">
          <h1>Composer une nouvelle AREA</h1>
          <p>Assemble une <strong>Action</strong> et une <strong>Réaction</strong> entre tes services favoris. Simple, beau, efficace.</p>
          <div class="hero-chips">
            <span v-if="selectedActionDetails" class="chip">
              <img v-if="selectedActionService" :src="serviceIcon(selectedActionService)" alt="" @error="onIconError($event, selectedActionService)" />
              {{ selectedActionService?.display_name }} — {{ selectedActionDetails?.display_name }}
            </span>
            <span v-if="selectedReactionDetails" class="chip">
              <img v-if="selectedReactionService" :src="serviceIcon(selectedReactionService)" alt="" @error="onIconError($event, selectedReactionService)" />
              {{ selectedReactionService?.display_name }} — {{ selectedReactionDetails?.display_name }}
            </span>
          </div>
        </div>
        <div class="hero-right elev-card glass">
          <div class="stepper">
            <div class="step" :class="{active: currentStep===1, done: stepDone(1)}"><span>1</span> Action</div>
            <div class="line" :class="{done: stepDone(1)}"></div>
            <div class="step" :class="{active: currentStep===2, done: stepDone(2)}"><span>2</span> Réaction</div>
            <div class="line" :class="{done: stepDone(2)}"></div>
            <div class="step" :class="{active: currentStep===3, done: stepDone(3)}"><span>3</span> Détails</div>
          </div>
        </div>
      </div>
    </div>

    <main id="main-content" class="container" role="main">
      <div v-if="loading" class="loading" role="status" aria-live="polite">Chargement...</div>

      <div v-else class="wizard">
        <Transition :name="transitionName" mode="out-in">
          <section v-if="currentStep===1" key="step-1" class="panel elev-card glass" aria-labelledby="step1-heading">
            <header class="panel-head">
              <h2 id="step1-heading">Choisir l'Action</h2>
              <SearchBar v-model="actionQuery" placeholder="Rechercher une action ou un service" />
            </header>
            <ServiceGrid
              :services="filteredActionServices"
              :selected-id="selectedActionServiceId"
              @select="selectActionService"
            />
          </section>

          <section v-else-if="currentStep===2" key="step-2" class="panel elev-card glass" aria-labelledby="step2-heading">
            <header class="panel-head">
              <h2>Choisir la Réaction</h2>
              <SearchBar v-model="reactionQuery" placeholder="Rechercher une réaction ou un service" />
            </header>
            <ServiceGrid
              :services="filteredReactionServices"
              :selected-id="selectedReactionServiceId"
              @select="selectReactionService"
            />
          </section>
        </Transition>

        <section v-show="currentStep===3" class="panel elev-card glass">
          <header class="panel-head">
            <h2>Détails & résumé</h2>
          </header>
          <div class="summary">
            <div class="summary-row">
              <div class="summary-col">
                <h3>Action</h3>
                <div class="summary-chip" v-if="selectedActionDetails">
                  <img v-if="selectedActionService" :src="serviceIcon(selectedActionService)" alt="" />
                  <div>
                    <div class="summary-title">{{ selectedActionService?.display_name }}</div>
                    <div class="summary-sub">{{ selectedActionDetails?.display_name }}</div>
                  </div>
                </div>
              </div>
              <div class="summary-col">
                <h3>Réaction</h3>
                <div class="summary-chip" v-if="selectedReactionDetails">
                  <img v-if="selectedReactionService" :src="serviceIcon(selectedReactionService)" alt="" />
                  <div>
                    <div class="summary-title">{{ selectedReactionService?.display_name }}</div>
                    <div class="summary-sub">{{ selectedReactionDetails?.display_name }}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="details-grid">
            <div class="block span-2">
              <label class="field-label">Nom de l'AREA</label>
              <input v-model="areaName" type="text" placeholder="Nom de votre AREA" class="input big" required />
            </div>

            <div class="block span-2">
              <label class="field-label">Description (optionnel)</label>
              <input v-model="areaDescription" type="text" placeholder="Description de votre AREA" class="input big" />
            </div>
          </div>
        </section>

        <StickyBar>
          <template #left>
            <span class="badge" :class="{ok: canCreate}">
              {{ canCreate ? 'Prêt à créer' : 'Complète les étapes' }}
            </span>
          </template>
          <template #right>
            <button class="btn ghost" :disabled="currentStep===1" @click="goBack">Retour</button>
            <button v-if="currentStep<3" class="btn primary" :disabled="!canNext" @click="goNext">Suivant</button>
            <button v-else class="btn primary" :disabled="!canCreate" @click="createArea">Créer l'AREA</button>
          </template>
        </StickyBar>

        <Modal v-if="showActionModal" @close="closeActionModal">
          <template #title>
            <div class="mh-left">
              <img v-if="actionModalService" :src="serviceIcon(actionModalService)" class="svc-icon big" alt="" />
              <div class="mh-title">
                <h3>{{ actionModalService?.display_name }}</h3>
                <p v-if="!showActionParams">Choisis une action</p>
                <p v-else>Paramètres de l'action — {{ selectedActionDetails?.display_name }}</p>
              </div>
            </div>
          </template>
          
          <div v-if="!showActionParams" class="tile-grid modal-grid">
            <button
              v-for="action in filteredModalActions"
              :key="action.id"
              class="tile big"
              :class="{ selected: action.id === selectedAction }"
              @click="pickAction(action.id)"
            >
              <span class="tile-text">{{ action.display_name }}</span>
            </button>
          </div>
          <div v-else class="modal-grow">
            <ParamGrid
              title="Paramètres de l'Action"
              :params="actionParams"
              :model="actionParamsValues"
              :showErrors="showActionErrors"
              :key="selectedAction"
            />
            <div class="modal-actions-row">
              <div class="left"><button class="btn ghost" @click="backToActionList">Retour</button></div>
              <div class="right"><button class="btn primary" @click="confirmActionSelection">Valider</button></div>
            </div>
          </div>
        </Modal>

        <Modal v-if="showReactionModal" @close="closeReactionModal">
          <template #title>
            <div class="mh-left">
              <img v-if="reactionModalService" :src="serviceIcon(reactionModalService)" class="svc-icon big" alt="" />
              <div class="mh-title">
                <h3>{{ reactionModalService?.display_name }}</h3>
                <p v-if="!showReactionParams">Choisis une réaction</p>
                <p v-else>Paramètres de la réaction — {{ selectedReactionDetails?.display_name }}</p>
              </div>
            </div>
          </template>
          
          <div v-if="!showReactionParams" class="tile-grid modal-grid">
            <button
              v-for="reaction in filteredModalReactions"
              :key="reaction.id"
              class="tile big"
              :class="{ selected: reaction.id === selectedReaction }"
              @click="pickReaction(reaction.id)"
            >
              <span class="tile-text">{{ reaction.display_name }}</span>
            </button>
          </div>
          <div v-else class="modal-grow">
            <ParamGrid
              title="Paramètres de la Réaction"
              :params="reactionParams"
              :model="reactionParamsValues"
              :showErrors="showReactionErrors"
              :key="selectedReaction"
            />
            <div class="modal-actions-row">
              <div class="left"><button class="btn ghost" @click="backToReactionList">Retour</button></div>
              <div class="right"><button class="btn primary" @click="confirmReactionSelection">Valider</button></div>
            </div>
          </div>
        </Modal>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '../components/layout/AppHeader.vue'
import SearchBar from '../components/ui/SearchBar.vue'
import Modal from '../components/ui/Modal.vue'
import ServiceGrid from '../components/ui/ServiceGrid.vue'
import ParamGrid from '../components/ui/ParamGrid.vue'
import StickyBar from '../components/ui/StickyBar.vue'
import { apiService, type Action, type Reaction, type Service } from '../services/api'
import toast from '../services/toast'
import { localizeActions, localizeReactions, localizeServices } from '../services/i18n'

const router = useRouter()

function serviceIcon(svc: Service): string {
  const url = (svc as any).icon_url as string | undefined
  if (url && /^https?:\/\//i.test(url)) return url
  if (url) return url
  const name = svc.name.toLowerCase()
  const mapped = name === 'google_tasks' ? 'google_task' : name
  return `/icons/${mapped}.png`
}

function onIconError(e: Event, svc?: Service | null) {
  const img = e.target as HTMLImageElement
  const name = (svc?.name || '').toLowerCase()
  const cdnFallbacks: Record<string, string> = {
    google_tasks: 'https://static-00.iconduck.com/assets.00/google-tasks-icon-2048x2048-e90f8248.png',
  }
  if (name && cdnFallbacks[name]) {
    img.src = cdnFallbacks[name]
    return
  }
  img.src = '/icons/gmail.png'
}

const actions = ref<Action[]>([])
const reactions = ref<Reaction[]>([])
const services = ref<Service[]>([])
const connections = ref<string[]>([])
const loading = ref(false)
const selectedAction = ref('')
const selectedReaction = ref('')
const areaName = ref('')
const areaDescription = ref('')
const actionParams = ref<any[]>([])
const reactionParams = ref<any[]>([])
const actionParamsValues = ref<Record<string, any>>({})
const reactionParamsValues = ref<Record<string, any>>({})

const actionQuery = ref('')
const reactionQuery = ref('')

const canCreate = computed(() => {
  return selectedAction.value && selectedReaction.value && areaName.value.trim()
})

const currentStep = ref(1)
const stepDirection = ref<'forward' | 'back'>('forward')
const transitionName = computed(() => (stepDirection.value === 'forward' ? 'slide-fwd' : 'slide-back'))
const canNext = computed(() => {
  if (currentStep.value === 1) return !!selectedAction.value
  if (currentStep.value === 2) return !!selectedReaction.value
  return false
})

function stepDone(step: number) {
  if (step === 1) return !!selectedAction.value
  if (step === 2) return !!selectedReaction.value
  if (step === 3) return canCreate.value
  return false
}

function goNext() {
  if (currentStep.value === 1 && !selectedAction.value) return
  if (currentStep.value === 2 && !selectedReaction.value) return
  stepDirection.value = 'forward'
  currentStep.value = Math.min(3, currentStep.value + 1)
}

function goBack() {
  stepDirection.value = 'back'
  currentStep.value = Math.max(1, currentStep.value - 1)
}

const loadData = async () => {
  loading.value = true
  try {
    const [actionsData, reactionsData, servicesData] = await Promise.all([
      apiService.getActions(),
      apiService.getReactions(),
      apiService.getServices()
    ])
    const svcMap: Record<string, string> = {}
    for (const s of servicesData) svcMap[s.id] = String(s.name || '').toLowerCase()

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

    const filteredActions = actionsData.filter(a => {
      const svc = svcMap[a.service_id] || ''
      const ban = bannedActions[svc]
      return !(ban && (ban as Set<string>).has(String(a.name)))
    })
    const filteredReactions = reactionsData.filter(r => {
      const svc = svcMap[r.service_id] || ''
      const ban = bannedReactions[svc]
      if (!ban) return true
      if (ban === '*') return false
      return !(ban as Set<string>).has(String(r.name))
    })

    actions.value = localizeActions(filteredActions)
    reactions.value = localizeReactions(filteredReactions)
    services.value = localizeServices(servicesData)
    try {
      const conn = await apiService.getConnections()
      connections.value = (conn.connections || []).map((c: any) => String(c.service || '').toLowerCase())
    } catch {}
  } catch (error) {
    console.error('Erreur lors du chargement:', error)
    toast.error('Erreur lors du chargement des données')
  } finally {
    loading.value = false
  }
}

const loadActionParams = async () => {
  if (!selectedAction.value) return
  try {
    const response = await apiService.getActionParams(selectedAction.value)
    let params = localizeParamLabels(response.parameters)
    
    const selectedActionObj = actions.value.find(a => a.id === selectedAction.value)
    if (selectedActionObj?.service_id) {
      const service = services.value.find(s => s.id === selectedActionObj.service_id)
      if (service?.name === 'todoist') {
        try {
          const projectsRes: { projects: Array<{ id: string; name: string; color: string }> } = await (apiService as any).getTodoistProjects()
          const projectParam = params.find((p: any) => p.name === 'project_id')
          if (projectParam) {
            projectParam.type = 'select'
            projectParam.options = [
              { value: '', label: '(Tous les projets)' },
              ...projectsRes.projects.map((p: any) => ({ value: p.id, label: p.name }))
            ]
          }
        } catch (err) {
          console.error('Erreur lors du chargement des projets Todoist:', err)
        }
      }
    }
    
    actionParams.value = params
    for (const k in actionParamsValues.value) delete actionParamsValues.value[k]
  } catch (error) {
    console.error("Erreur lors du chargement des paramètres d'action:", error)
  }
}

const loadReactionParams = async () => {
  if (!selectedReaction.value) return
  try {
    const response = await apiService.getReactionParams(selectedReaction.value)
    let params = localizeParamLabels(response.parameters)
    
    const selectedReactionObj = reactions.value.find(r => r.id === selectedReaction.value)
    if (selectedReactionObj?.service_id) {
      const service = services.value.find(s => s.id === selectedReactionObj.service_id)
      if (service?.name === 'todoist') {
        try {
          const projectsRes: { projects: Array<{ id: string; name: string; color: string }> } = await (apiService as any).getTodoistProjects()
          const projectParam = params.find((p: any) => p.name === 'project_id')
          if (projectParam) {
            projectParam.type = 'select'
            projectParam.options = [
              { value: '', label: '(Aucun projet)' },
              ...projectsRes.projects.map((p: any) => ({ value: p.id, label: p.name }))
            ]
          }

          const taskIdParam = params.find((p: any) => p.name === 'task_id')
          const needsTaskId = ['complete_task', 'update_task', 'delete_task', 'add_comment'].includes(selectedReactionObj.name)
          if (taskIdParam && needsTaskId) {
            const loadTasks = async (projectId?: string) => {
              try {
                const tasksRes: { tasks: Array<{ id: string; content: string; description: string; project_id: string }> } = await (apiService as any).getTodoistTasks(projectId)
                taskIdParam.type = 'select'
                taskIdParam.options = tasksRes.tasks.map((t: any) => ({
                  value: t.id,
                  label: `${t.content}${t.description ? ' - ' + t.description.substring(0, 50) : ''}`
                }))
                if (taskIdParam.options.length === 0) {
                  taskIdParam.options = [{ value: '', label: '(Aucune tâche disponible)' }]
                }
              } catch (err) {
                console.error('Erreur lors du chargement des tâches Todoist:', err)
                taskIdParam.options = [{ value: '', label: '(Erreur lors du chargement)' }]
              }
            }
            await loadTasks()
            
            if (projectParam) {
              watch(() => reactionParamsValues.value['project_id'], async (newProjectId: string | undefined) => {
                if (taskIdParam) {
                  await loadTasks(newProjectId || undefined)
                  reactionParamsValues.value['task_id'] = ''
                }
              }, { immediate: false })
            }
          }
        } catch (err) {
          console.error('Erreur lors du chargement des données Todoist:', err)
        }
      }
    }
    
    reactionParams.value = params
    for (const k in reactionParamsValues.value) delete reactionParamsValues.value[k]
  } catch (error) {
    console.error('Erreur lors du chargement des paramètres de réaction:', error)
    toast.error("Erreur lors du chargement des paramètres de réaction")
  }
}

const createArea = async () => {
  if (!canCreate.value) {
    toast.error("Veuillez sélectionner une action, une réaction et saisir un nom pour votre AREA.")
    return
  }
  const OAUTH_SERVICES = new Set(['gmail','google','discord','outlook','github','spotify','dropbox','x','notion','google_calendar','google_drive','google_sheets','google_tasks','todoist'])
  const actionSvc = selectedActionService.value
  const reactionSvc = selectedReactionService.value
  const normalize = (n?: string) => String(n || '').toLowerCase()
  const names = [normalize(actionSvc?.name), normalize(reactionSvc?.name)]
  const isConnectedTo = (n: string) => {
    if (n === 'google' || n === 'gmail') {
      return connections.value.includes('google') || connections.value.includes('gmail')
    }
    if (n.startsWith('google_')) {
      return connections.value.includes('google') || connections.value.includes('gmail')
    }
    return connections.value.includes(n)
  }
  const requiresOAuth = (n?: string) => {
    if (!n) return false
    if (OAUTH_SERVICES.has(n)) return true
    if (n.startsWith('google_')) return true
    return false
  }
  const missing = Array.from(new Set(names.filter(n => requiresOAuth(n) && !isConnectedTo(n!))))
  if (missing.length) {
    const labelFor = (n: string) => {
      if (n.startsWith('google_')) {
        const gmail = services.value.find(s => s.name === 'gmail' || s.name === 'google')
        return gmail?.display_name || 'Google (Gmail)'
      }
      const svc = services.value.find(s => s.name === n || (n === 'gmail' && s.name === 'google') || (n === 'google' && s.name === 'gmail'))
      return svc?.display_name || (n.charAt(0).toUpperCase() + n.slice(1))
    }
    const list = missing.map(labelFor).join(', ')
    toast.error(`Connexion requise : veuillez vous connecter au(x) service(s) suivant(s) avant de créer cette AREA : ${list}`)
    return
  }

  const isFilled = (v: any) => {
    if (v === null || v === undefined) return false
    if (typeof v === 'string') return v.trim().length > 0
    return true
  }
  const validateRequiredParams = (params: Array<any>, values: Record<string, any>, kind: 'Action' | 'Réaction') => {
    const missing: string[] = []
    for (const p of params) {
      if (p?.required && !isFilled(values[p.name])) missing.push(p.description || p.name)
    }
    if (missing.length) {
      toast.error(`Champs requis (${kind}) manquants : ${missing.join(', ')}`)
      return false
    }
    return true
  }
  if (!validateRequiredParams(actionParams.value, actionParamsValues.value, 'Action')) return
  if (!validateRequiredParams(reactionParams.value, reactionParamsValues.value, 'Réaction')) return
  try {
    await apiService.createArea({
      action_id: selectedAction.value,
      reaction_id: selectedReaction.value,
      name: areaName.value,
      description: areaDescription.value,
      action_params: Object.keys(actionParamsValues.value).length > 0 ? actionParamsValues.value : undefined,
      reaction_params: Object.keys(reactionParamsValues.value).length > 0 ? reactionParamsValues.value : undefined
    })
    router.push('/applets?created=true')
  } catch (error) {
    console.error('Erreur lors de la création:', error)
    toast.error("Erreur lors de la création de l'AREA")
  }
}

onMounted(() => { loadData() })

const actionGroups = computed(() => groupByService(actions.value))
const reactionGroups = computed(() => groupByService(reactions.value))

const selectedActionServiceId = ref<string>('')
const selectedReactionServiceId = ref<string>('')

const actionsOfSelectedActionService = computed(() => {
  if (!selectedActionServiceId.value) return [] as Action[]
  return actions.value.filter(a => a.service_id === selectedActionServiceId.value)
})
const reactionsOfSelectedReactionService = computed(() => {
  if (!selectedReactionServiceId.value) return [] as Reaction[]
  return reactions.value.filter(r => r.service_id === selectedReactionServiceId.value)
})

function selectActionService(serviceId: string) {
  selectedActionServiceId.value = serviceId
  showActionParams.value = false
  modalActionQuery.value = ''
  selectedAction.value = ''
  actionParams.value = []
  for (const k in actionParamsValues.value) delete actionParamsValues.value[k]
  showActionModal.value = true
  actionModalService.value = services.value.find(s => s.id === serviceId) || null
}

function selectReactionService(serviceId: string) {
  selectedReactionServiceId.value = serviceId
  // reset modal state
  showReactionParams.value = false
  modalReactionQuery.value = ''
  selectedReaction.value = ''
  reactionParams.value = []
  for (const k in reactionParamsValues.value) delete reactionParamsValues.value[k]
  showReactionModal.value = true
  reactionModalService.value = services.value.find(s => s.id === serviceId) || null
}

function localizeParamLabels(params: Array<any>): Array<any> {
  const map: Record<string, string> = {
    'Folder path': 'Chemin du dossier',
    'Path': 'Chemin',
    'File name': 'Nom du fichier',
    'Content': 'Contenu',
    'Post Text': 'Texte du post',
    'Tweet text': 'Texte du tweet',
    'Page ID': 'ID de page',
    'Owner': 'Propriétaire',
    'Repository': 'Dépôt',
    'Issue Number': "Numéro d'issue",
    'Label': 'Étiquette',
    'Title': 'Titre',
    'Body': 'Contenu',
    'Branch': 'Branche',
    'Head Branch': 'Branche source',
    'Base Branch': 'Branche de base',
    // Trello
    'Board ID': 'ID du tableau',
    'List name (optional)': 'Nom de la liste (optionnel)',
    'Card title': 'Titre de la carte',
    'Card ID': 'ID de la carte',
    'Comment': 'Commentaire',
    'Ignore cards with name starting (optional)': 'Ignorer les cartes commençant par (optionnel)',
    'Likes threshold': 'Seuil de likes',
    'Views threshold': 'Seuil de vues',
    'Followers threshold': 'Seuil de followers',
    'Shot ID': 'ID du shot',
    'Limit': 'Limite',
    'Subreddit': 'Subreddit',
    'Post Title': 'Titre du post',
    'Post Content': 'Contenu du post',
    'Comment Text': 'Texte du commentaire',
    'Post ID': 'ID du post',
    'Username': "Nom d'utilisateur",
    'To': 'Destinataire',
    'Text': 'Message',
    'Project ID (optional)': 'ID du projet (optionnel)',
    'Subject': 'Sujet',
    'Message': 'Message',
    'Upvotes Threshold': "Seuil d'upvotes",
    'Project ID': 'ID du projet',
    'Task Content': 'Contenu de la tâche',
    'Due Date': 'Date d’échéance',
    'Priority (1-4)': 'Priorité (1-4)',
    'Labels': 'Étiquettes',
    'Task ID': 'ID de la tâche',
    'Project Name': 'Nom du projet',
    'Color': 'Couleur',
  }
  const exampleMap: Record<string, string> = {
    'Message subject': 'Sujet du message',
    'Your message': 'Votre message',
    'Your post title': 'Votre titre de post',
    'Your post content (optional)': 'Contenu du post (optionnel)',
    'Issue title': "Titre de l’issue",
    'Issue description': "Description de l’issue",
    'Your comment': 'Votre commentaire',
    'Enter the message to send in chat': 'Saisissez le message à envoyer dans le chat',
    'Enter the new stream title': 'Saisissez le nouveau titre du stream',
    'Hello from AREA': 'Bonjour d’AREA',
    'Enter the text you want to share on LinkedIn (max 3000 characters)': 'Saisissez le texte à partager sur LinkedIn (max 3000 caractères)',
    'Hello from AREA bot!': 'Bonjour de la part du bot AREA !',
    'username': "Nom d'utilisateur",
    'repository-name': 'Nom du dépôt',
    'e.g., abc123': 'ex. abc123',
    'e.g., test': 'ex. test',
    'e.g., programming': 'ex. programming',
    'e.g., reddit_user': 'ex. reddit_user',
    '[AREA]': '[AREA]',
    'feature-branch': 'branche-fonctionnelle',
    // Todoist
    'Project ID (optional)': 'ID du projet (optionnel)',
    'Task name': 'Nom de la tâche',
    'Task description': 'Description de la tâche',
    'YYYY-MM-DD': 'AAAA-MM-JJ',
    'Color code': 'Code couleur',
    'Comment text': 'Texte du commentaire',
    'Leave empty for all projects': 'Laisser vide pour tous les projets',
  }
  return (params || []).map((p: any) => {
    const raw = (p?.description || p?.label || '') as string
    const repl = map[raw]
    const np = { ...p }
    if (repl) { np.description = repl; (np as any).label = repl }
    if (typeof np.example === 'string' && exampleMap[np.example]) {
      np.example = exampleMap[np.example]
    }
    if (Array.isArray(np.options)) {
      np.options = np.options.map((opt: any) => ({
        ...opt,
        label: map[String(opt?.label)] || opt?.label,
      }))
    }
    return np
  })
}

const showActionModal = ref(false)
const showReactionModal = ref(false)
const actionModalService = ref<Service|null>(null)
const reactionModalService = ref<Service|null>(null)
const modalActionQuery = ref('')
const modalReactionQuery = ref('')

const filteredModalActions = computed(() => {
  const q = modalActionQuery.value.trim().toLowerCase()
  const list = actionsOfSelectedActionService.value
  if (!q) return list
  return list.filter(a => a.display_name.toLowerCase().includes(q))
})
const filteredModalReactions = computed(() => {
  const q = modalReactionQuery.value.trim().toLowerCase()
  const list = reactionsOfSelectedReactionService.value
  if (!q) return list
  return list.filter(r => r.display_name.toLowerCase().includes(q))
})

function closeActionModal() {
  showActionModal.value = false
  showActionParams.value = false
}
function closeReactionModal() {
  showReactionModal.value = false
  showReactionParams.value = false
}
async function pickAction(id: string) {
  selectedAction.value = id
  await loadActionParams()
  showActionParams.value = true
}
async function pickReaction(id: string) {
  selectedReaction.value = id
  await loadReactionParams()
  showReactionParams.value = true
}

const showActionParams = ref(false)
const showReactionParams = ref(false)
const showActionErrors = ref(false)
const showReactionErrors = ref(false)
function backToActionList() { showActionParams.value = false }
function backToReactionList() { showReactionParams.value = false }
function confirmActionSelection() {
  const missing: string[] = []
  for (const p of actionParams.value) {
    if (p?.required) {
      const v = actionParamsValues.value[p.name]
      if (v === undefined || v === null || (typeof v === 'string' && !v.trim())) missing.push(p.description || p.name)
    }
  }
  if (missing.length) {
    showActionErrors.value = true
    toast.error(`Champs requis (Action) manquants : ${missing.join(', ')}`)
    return
  }
  showActionErrors.value = false
  showActionParams.value = false
  closeActionModal()
}
function confirmReactionSelection() {
  const missing: string[] = []
  for (const p of reactionParams.value) {
    if (p?.required) {
      const v = reactionParamsValues.value[p.name]
      if (v === undefined || v === null || (typeof v === 'string' && !v.trim())) missing.push(p.description || p.name)
    }
  }
  if (missing.length) {
    showReactionErrors.value = true
    toast.error(`Champs requis (Réaction) manquants : ${missing.join(', ')}`)
    return
  }
  showReactionErrors.value = false
  showReactionParams.value = false
  closeReactionModal()
}

const filteredActionGroups = computed(() => {
  const q = actionQuery.value.trim().toLowerCase()
  if (!q) return actionGroups.value
  return actionGroups.value
    .map((grp: { service: Service; items: Action[] }) => ({
      service: grp.service,
      items: grp.items.filter((a: Action) =>
        a.display_name.toLowerCase().includes(q) ||
        grp.service.display_name.toLowerCase().includes(q)
      )
    }))
    .filter((grp: { service: Service; items: Action[] }) => grp.items.length > 0)
})

const filteredReactionGroups = computed(() => {
  const q = reactionQuery.value.trim().toLowerCase()
  if (!q) return reactionGroups.value
  return reactionGroups.value
    .map((grp: { service: Service; items: Reaction[] }) => ({
      service: grp.service,
      items: grp.items.filter((r: Reaction) =>
        r.display_name.toLowerCase().includes(q) ||
        grp.service.display_name.toLowerCase().includes(q)
      )
    }))
    .filter((grp: { service: Service; items: Reaction[] }) => grp.items.length > 0)
})

const filteredActionServices = computed<Service[]>(() => filteredActionGroups.value.map((grp: { service: Service }) => grp.service))
const filteredReactionServices = computed<Service[]>(() => filteredReactionGroups.value.map((grp: { service: Service }) => grp.service))

function groupByService<T extends { service_id: string }>(list: T[]) {
  const map = new Map<string, { service: Service; items: T[] }>()
  for (const item of list) {
    const svc = services.value.find(s => s.id === item.service_id)
    if (!svc) continue
    if (!map.has(svc.id)) map.set(svc.id, { service: svc, items: [] })
    map.get(svc.id)!.items.push(item)
  }
  return Array.from(map.values()).sort((a, b) => a.service.display_name.localeCompare(b.service.display_name))
}

const selectedActionDetails = computed(() => actions.value.find(a => a.id === selectedAction.value))
const selectedReactionDetails = computed(() => reactions.value.find(r => r.id === selectedReaction.value))
const selectedActionService = computed(() => services.value.find(s => s.id === selectedActionDetails.value?.service_id))
const selectedReactionService = computed(() => services.value.find(s => s.id === selectedReactionDetails.value?.service_id))
</script>

<style scoped>
.container { max-width: 1000px; margin: 0 auto; padding: 24px 16px; }
.title { font-size: 36px; font-weight: 900; color: var(--text); margin: 6px 0 32px; text-align: center; }
.loading { text-align: center; padding: 40px; color: var(--text-muted); }
.hero { padding: 32px 0; background: radial-gradient(600px 280px at 85% -60%, color-mix(in srgb, var(--primary) 10%, transparent), transparent); }
.hero-inner { display: grid; grid-template-columns: 1.3fr .7fr; gap: 18px; align-items: center; }
.hero-left h1 { margin: 0 0 8px; font-size: 38px; font-weight: 900; }
.hero-left p { margin: 0; color: var(--text-muted); font-weight: 600; }
.hero-chips { display: flex; gap: 10px; margin-top: 14px; flex-wrap: wrap; }
.chip { display: inline-flex; align-items: center; gap: 8px; padding: 8px 12px; border-radius: 999px; border: 1px solid var(--border); background: var(--bg-elev); font-weight: 700; font-size: 13px; }
.chip img { width: 18px; height: 18px; border-radius: 4px; }
.hero-right { padding: 14px; }
.stepper { display: grid; grid-template-columns: auto 1fr auto 1fr auto; gap: 10px; align-items: center; }
.step { display: inline-flex; align-items: center; gap: 8px; font-weight: 800; color: var(--text-muted); }
.step span { width: 26px; height: 26px; border-radius: 999px; display: grid; place-items: center; border: 2px solid var(--border); }
.step.active { color: var(--text); }
.step.active span { border-color: var(--primary-2); }
.step.done { color: var(--text); }
.step.done span { background: var(--primary); border-color: var(--primary); color: #fff; }
.line { height: 2px; background: var(--border); }
.line.done { background: var(--primary); }

.wizard { display: flex; flex-direction: column; gap: 18px; margin: 18px 0 88px; }
.panel { padding: 20px; }
.panel-head { display: flex; align-items: center; justify-content: space-between; gap: 14px; margin-bottom: 12px; }
.panel-head h2 { margin: 0; font-size: 18px; font-weight: 900; }
.svc-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 18px; }
.svc-grid.xl { grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); }
.svc-block { padding: 12px; border: 1px solid var(--border); border-radius: 14px; }
.svc-header { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; }
.svc-icon { width: 22px; height: 22px; border-radius: 6px; }
.svc-title { font-weight: 900; color: var(--text); font-size: 14px; }
.tile-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
.tile-grid.lg { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.tile { appearance: none; border: 1px solid var(--border); background: color-mix(in srgb, var(--bg-elev) 70%, transparent); backdrop-filter: blur(6px); -webkit-backdrop-filter: blur(6px); border-radius: 12px; padding: 14px 16px; text-align: left; cursor: pointer; color: var(--text); transition: border-color .2s ease, box-shadow .2s ease, background .2s ease; }
.tile.big { padding: 18px 20px; border-radius: 16px; }
.tile:hover { border-color: color-mix(in srgb, var(--primary-2) 50%, var(--border)); box-shadow: 0 10px 22px rgba(76,150,232,.12); }
.tile.selected { border-color: var(--primary-2); box-shadow: 0 0 0 4px color-mix(in srgb, var(--primary-2) 22%, transparent); }
.tile-text { font-weight: 800; font-size: 13px; }
.svc-service-tile { display: grid; place-items: center; gap: 10px; padding: 18px; border: 1px solid var(--border); border-radius: 14px; cursor: pointer; transition: border-color .2s ease, box-shadow .2s ease; }
.svc-service-tile.selected { border-color: var(--primary-2); box-shadow: 0 0 0 4px color-mix(in srgb, var(--primary-2) 22%, transparent); }
.svc-icon.big { width: 42px; height: 42px; border-radius: 10px; }
.actions-wrap { margin-top: 10px; }
.glass { background: linear-gradient( to bottom right, color-mix(in srgb, var(--bg-elev) 65%, transparent), color-mix(in srgb, var(--bg-elev) 85%, transparent) ); backdrop-filter: blur(8px); -webkit-backdrop-filter: blur(8px); }

.params { margin-top: 12px; }
.params-title { font-weight: 900; margin: 0 0 8px; color: var(--text); }
.params-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; align-items: start; }
.param-field .input, .param-field .select, .param-field .textarea { width: 100%; }
.param-field .textarea { min-height: 120px; }
.param-field label { display: block; }

.summary { margin-bottom: 12px; }
.summary-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.summary-col h3 { margin: 0 0 8px; font-size: 14px; font-weight: 900; }
.summary-chip { display: flex; gap: 10px; align-items: center; border: 1px solid var(--border); background: var(--bg-elev); border-radius: 12px; padding: 10px 12px; }
.summary-chip img { width: 22px; height: 22px; border-radius: 6px; }
.summary-title { font-weight: 900; }
.summary-sub { color: var(--text-muted); font-weight: 600; font-size: 13px; }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.details-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.block { display: flex; flex-direction: column; gap: 8px; }
.block .help { margin: 2px 0 0; color: var(--text-muted); font-size: 12px; }
.block.span-2 { grid-column: 1 / -1; }
.pill-row { display: flex; gap: 8px; flex-wrap: wrap; }
.pill { appearance: none; border: 1px solid var(--border); background: var(--bg-elev); color: var(--text); padding: 8px 12px; border-radius: 999px; font-weight: 700; cursor: pointer; }
.pill.selected { border-color: var(--primary-2); background: color-mix(in srgb, var(--primary-2) 15%, var(--bg-elev)); }
.no-resize { resize: none; }
.form-section.span-2 { grid-column: 1 / -1; }

.sticky { position: fixed; inset-inline: 0; bottom: 12px; z-index: 40; }
.sticky-inner { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 16px; border-radius: 14px; border: 1px solid var(--border); background: color-mix(in srgb, var(--bg-elev) 80%, transparent); backdrop-filter: blur(12px); -webkit-backdrop-filter: blur(12px); }
.badge { display: inline-flex; align-items: center; gap: 8px; padding: 6px 10px; border-radius: 999px; background: var(--muted); font-weight: 800; color: var(--text-muted); }
.badge.ok { color: var(--success-text); background: var(--success-bg); border: 1px solid var(--success-border); }
.right { display: flex; gap: 8px; }

.modal-actions-row { margin-top: 18px; display: grid; grid-template-columns: 1fr 1fr; gap: 28px; align-items: center; }
.modal-actions-row .left { justify-self: start; }
.modal-actions-row .right { justify-self: end; }
.modal-actions-row.single { grid-template-columns: 1fr; }

.modal-grow { display: flex; flex-direction: column; min-height: 0; }
.modal-grow > .params { flex: 1 1 auto; display: flex; flex-direction: column; min-height: 0; }
.modal-grow > .params .params-grid { flex: 1 1 auto; min-height: 0; }
.modal-grow .textarea-wrap { flex: 1 1 auto; min-height: 0; display: flex; }
.modal-grow .rich-area { height: 100%; display: flex; flex-direction: column; }

.modal { position: fixed; inset: 0; z-index: 50; display: grid; place-items: center; padding: 20px; background: color-mix(in srgb, #000 40%, transparent); }
.modal-card { width: min(960px, 92vw); max-height: 84vh; overflow: auto; border: 1px solid var(--border); border-radius: 16px; padding: 16px; }
.modal-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 12px; }
.mh-left { display: flex; align-items: center; gap: 10px; }
.mh-title h3 { margin: 0; font-size: 18px; font-weight: 900; }
.mh-title p { margin: 2px 0 0; color: var(--text-muted); font-weight: 600; font-size: 13px; }
.modal-search { margin: 10px 0 12px; }
.modal-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }

/* Step transitions (≈350ms) */
.slide-fwd-enter-active,
.slide-fwd-leave-active,
.slide-back-enter-active,
.slide-back-leave-active {
  transition: opacity .35s ease, transform .35s ease;
  will-change: transform, opacity;
}

/* Forward: Action -> Réaction */
.slide-fwd-enter-from { opacity: 0; transform: translateX(40px); }
.slide-fwd-enter-to   { opacity: 1; transform: translateX(0); }
.slide-fwd-leave-from { opacity: 1; transform: translateX(0); }
.slide-fwd-leave-to   { opacity: 0; transform: translateX(-40px); }

/* Backward: Réaction -> Action */
.slide-back-enter-from { opacity: 0; transform: translateX(-40px); }
.slide-back-enter-to   { opacity: 1; transform: translateX(0); }
.slide-back-leave-from { opacity: 1; transform: translateX(0); }
.slide-back-leave-to   { opacity: 0; transform: translateX(40px); }

/* Accessibility */
@media (prefers-reduced-motion: reduce) {
  .slide-fwd-enter-active,
  .slide-fwd-leave-active,
  .slide-back-enter-active,
  .slide-back-leave-active { transition: none; }
}

/* Responsive Design */
@media (max-width: 768px) {
  .container {
    padding: 16px 12px;
  }
  
  /* Hero Section */
  .hero {
    padding: 24px 0;
  }
  
  .hero-inner {
    grid-template-columns: 1fr;
    gap: 20px;
  }
  
  .hero-left h1 {
    font-size: 28px;
    margin-bottom: 10px;
  }
  
  .hero-left p {
    font-size: 14px;
  }
  
  .hero-chips {
    margin-top: 12px;
  }
  
  .chip {
    font-size: 12px;
    padding: 6px 10px;
  }
  
  .chip img {
    width: 16px;
    height: 16px;
  }
  
  /* Stepper */
  .hero-right {
    padding: 12px;
  }
  
  .stepper {
    grid-template-columns: auto 1fr auto 1fr auto;
    gap: 6px;
  }
  
  .step {
    font-size: 12px;
    gap: 6px;
  }
  
  .step span {
    width: 24px;
    height: 24px;
    font-size: 12px;
  }
  
  /* Panel */
  .panel {
    padding: 16px;
  }
  
  .panel-head {
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }
  
  .panel-head h2 {
    font-size: 16px;
  }
  
  /* Service Grid */
  .svc-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .svc-grid.xl {
    grid-template-columns: 1fr;
  }
  
  /* Tile Grid */
  .tile-grid {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .tile-grid.lg {
    grid-template-columns: 1fr;
  }
  
  .tile {
    padding: 12px 14px;
  }
  
  .tile.big {
    padding: 14px 16px;
  }
  
  /* Summary */
  .summary-row {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .summary-chip {
    padding: 10px;
  }
  
  .summary-chip img {
    width: 20px;
    height: 20px;
  }
  
  /* Details Grid */
  .details-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .form-grid {
    grid-template-columns: 1fr;
  }
  
  /* Params Grid */
  .params-grid {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  /* Sticky Bar */
  .sticky {
    bottom: 0;
    inset-inline: 0;
  }
  
  .sticky-inner {
    border-radius: 0;
    padding: 10px 12px;
    flex-wrap: wrap;
  }
  
  .badge {
    font-size: 12px;
    padding: 5px 8px;
  }
  
  .right {
    gap: 6px;
    width: 100%;
    justify-content: flex-end;
  }
  
  .btn {
    padding: 8px 12px;
    font-size: 13px;
  }
  
  /* Modal */
  .modal {
    padding: 12px;
  }
  
  .modal-card {
    width: 100%;
    max-height: 90vh;
    padding: 14px;
  }
  
  .modal-head {
    margin-bottom: 10px;
  }
  
  .mh-left {
    gap: 8px;
  }
  
  .mh-title h3 {
    font-size: 16px;
  }
  
  .mh-title p {
    font-size: 12px;
  }
  
  .svc-icon.big {
    width: 36px;
    height: 36px;
  }
  
  .modal-grid {
    grid-template-columns: 1fr;
  }
  
  .modal-actions-row {
    grid-template-columns: 1fr;
    gap: 10px;
    margin-top: 14px;
  }
  
  .modal-actions-row .left,
  .modal-actions-row .right {
    justify-self: stretch;
  }
  
  .modal-actions-row .btn {
    width: 100%;
  }
  
  /* Wizard */
  .wizard {
    margin: 12px 0 100px;
  }
}

/* Small Mobile (< 480px) */
@media (max-width: 480px) {
  .hero-left h1 {
    font-size: 24px;
  }
  
  .stepper {
    font-size: 11px;
    gap: 4px;
  }
  
  .step span {
    width: 22px;
    height: 22px;
    font-size: 11px;
  }
  
  .step {
    gap: 4px;
  }
  
  .sticky-inner {
    padding: 8px 10px;
  }
  
  .btn {
    padding: 8px 10px;
    font-size: 12px;
  }
}

/* Tablet (769px - 1024px) */
@media (min-width: 769px) and (max-width: 1024px) {
  .container {
    max-width: 900px;
    padding: 20px 16px;
  }
  
  .hero-inner {
    grid-template-columns: 1.5fr 1fr;
    gap: 16px;
  }
  
  .hero-left h1 {
    font-size: 32px;
  }
  
  .svc-grid {
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  }
  
  .tile-grid.lg {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  
  .modal-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
