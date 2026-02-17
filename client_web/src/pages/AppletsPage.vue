<template>
  <div>
    <AppHeader />
    <main id="main-content" class="container" role="main">
      <div class="hero">
        <button 
          class="btn primary" 
          @click="$router.push('/create')"
          aria-label="Créer une nouvelle AREA"
        >
          + Créer une AREA
        </button>
      </div>

      <div class="toolbar">
        <div class="search-wrap">
          <SearchBar placeholder="Rechercher des applets" v-model="searchQuery" />
        </div>
      </div>

      <SectionCard>
        <template #actions>
          <label for="status-filter" class="sr-only">Filtrer par statut</label>
          <select 
            id="status-filter"
            v-model="statusFilter" 
            class="chip-select input"
            aria-label="Filtrer les applets par statut"
          >
            <option value="all">Tous</option>
            <option value="active">Actifs</option>
            <option value="inactive">Inactifs</option>
            <option value="favorite">Favoris</option>
          </select>
        </template>
        <div v-if="loading" class="loading" role="status" aria-live="polite">Chargement des applets...</div>
        <div v-else-if="error" class="error" role="alert" aria-live="assertive">{{ error }}</div>
        <template v-else>
          <div v-if="filteredAreas.length === 0">
            <EmptyState>
              <template #title>Aucune applet</template>
              <template #subtitle>Créez votre première AREA pour démarrer.</template>
              <template #actions>
                <button class="btn primary" @click="$router.push('/create')">Créer une AREA</button>
              </template>
            </EmptyState>
          </div>
          <div 
            v-else 
            class="applets-grid"
            role="list"
            aria-label="Liste des applets"
          >
            <AppletCard
              v-for="area in filteredAreas"
              :key="area.id"
              :area="area"
              @trigger="handleTrigger"
              @toggle="handleToggle"
              @edit="goEdit"
              @favorite="toggleFavorite"
              @view-params="openParams(area)"
              @delete="deleteArea(area)"
            />
          </div>
        </template>
      </SectionCard>

      <Modal v-if="showParams" @close="closeParamsModal">
        <template #title>
          <div class="mh-left">
            <div class="mh-title">
              <h3>Paramètres de l'AREA</h3>
              <p v-if="currentArea">{{ currentArea.name }}</p>
            </div>
          </div>
        </template>
        <div class="params-view">
          <div class="mode-bar">
            <label><input type="checkbox" v-model="editParams" /> Modifier</label>
          </div>

          <h4>Action</h4>
          <template v-if="editParams">
            <textarea class="code-block editor" v-model="actionParamsText" rows="10"></textarea>
          </template>
          <template v-else>
            <pre class="code-block">{{ formattedActionParams }}</pre>
          </template>

          <h4>Réaction</h4>
          <template v-if="editParams">
            <textarea class="code-block editor" v-model="reactionParamsText" rows="10"></textarea>
          </template>
          <template v-else>
            <pre class="code-block">{{ formattedReactionParams }}</pre>
          </template>

          <div class="actions">
            <button class="btn" @click="resetParamsEditors" :disabled="!editParams || savingParams">Réinitialiser</button>
            <button class="btn primary" @click="saveParams" :disabled="!editParams || savingParams">
              {{ savingParams ? 'Enregistrement...' : 'Enregistrer' }}
            </button>
          </div>
          <p v-if="paramsError" class="error">{{ paramsError }}</p>
          <p v-if="paramsSaved" class="success">Paramètres enregistrés ✔</p>
        </div>
      </Modal>

      <ConfirmDialog
        v-model="showDeleteConfirm"
        type="danger"
        title="Supprimer cette AREA ?"
        :message="deleteMessage"
        confirm-text="Supprimer"
        cancel-text="Annuler"
        @confirm="confirmDelete"
        @cancel="cancelDelete"
      />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeader from '../components/layout/AppHeader.vue'
import AppletCard from '../components/ui/AppletCard.vue'
import SearchBar from '../components/ui/SearchBar.vue'
import SectionCard from '../components/ui/SectionCard.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import Modal from '../components/ui/Modal.vue'
import ConfirmDialog from '../components/ui/ConfirmDialog.vue'
import { apiService, type Area } from '../services/api'
import { useAuth } from '../composables/useAuth'
import toast from '../services/toast'
import { announce } from '../utils/a11y'

const route = useRoute()
const router = useRouter()
const { loadUserProfile } = useAuth()

const areas = ref<Area[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const searchQuery = ref('')
const statusFilter = ref<'all' | 'active' | 'inactive' | 'favorite'>('all')

const showParams = ref(false)
const editParams = ref(false)
const actionParams = ref<Record<string, any>>({})
const reactionParams = ref<Record<string, any>>({})
const currentArea = ref<Area | null>(null)
const formattedActionParams = computed(() => JSON.stringify(actionParams.value, null, 2))
const formattedReactionParams = computed(() => JSON.stringify(reactionParams.value, null, 2))
const actionParamsText = ref('')
const reactionParamsText = ref('')
const savingParams = ref(false)
const paramsError = ref<string | null>(null)
const paramsSaved = ref(false)

const filteredAreas = computed(() => {
  let list = areas.value
  if (statusFilter.value === 'favorite') {
    list = list.filter(a => !!a.is_favorite)
  } else if (statusFilter.value !== 'all') {
    const wantActive = statusFilter.value === 'active'
    list = list.filter(a => !!a.is_active === wantActive)
  }
  if (!searchQuery.value) return list
  return list.filter(area =>
    area.name.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
    area.description?.toLowerCase().includes(searchQuery.value.toLowerCase())
  )
})

const loadAreas = async () => {
  loading.value = true
  error.value = null
  try {
    areas.value = await apiService.getAreas()
    // Hooks/nextRun affichage retirés
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erreur lors du chargement des applets'
  } finally {
    loading.value = false
  }
}

const handleTrigger = async (area: Area) => {
  try {
    await apiService.triggerArea(area.id)
    const message = 'Action/Réaction exécutée avec succès'
    toast.success(message)
    announce(message)
    area.trigger_count++
    area.last_triggered = new Date().toISOString()
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Erreur lors du déclenchement'
    toast.error(message)
    announce(message, 'assertive')
  }
}

const handleToggle = async (area: Area) => {
  try {
    const next = !area.is_active
    await apiService.updateArea(area.id, { is_active: next })
    area.is_active = next
    const message = next ? 'Applet activé' : 'Applet désactivé'
    toast.success(message)
    announce(message)
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Erreur lors de la mise à jour'
    toast.error(message)
    announce(message, 'assertive')
  }
}

// Delete confirmation
const showDeleteConfirm = ref(false)
const areaToDelete = ref<Area | null>(null)

const deleteMessage = computed(() => {
  if (!areaToDelete.value) return ''
  return `Êtes-vous sûr de vouloir supprimer l'AREA "${areaToDelete.value.name}" ? Cette action est irréversible.`
})

const deleteArea = (area: Area) => {
  areaToDelete.value = area
  showDeleteConfirm.value = true
}

const confirmDelete = async () => {
  if (!areaToDelete.value) return
  
  try {
    await apiService.deleteArea(areaToDelete.value.id)
    areas.value = areas.value.filter(a => a.id !== areaToDelete.value!.id)
    toast.success('AREA supprimée avec succès')
    showDeleteConfirm.value = false
    areaToDelete.value = null
  } catch (err) {
    toast.error(err instanceof Error ? err.message : 'Erreur lors de la suppression')
    showDeleteConfirm.value = false
  }
}

const cancelDelete = () => {
  areaToDelete.value = null
  showDeleteConfirm.value = false
}

const openParams = async (area: Area) => {
  try {
    const res = await apiService.getAreaParams(area.id)
    actionParams.value = res.action_params || {}
    reactionParams.value = res.reaction_params || {}
    currentArea.value = area
    // init editors
    actionParamsText.value = JSON.stringify(actionParams.value, null, 2)
    reactionParamsText.value = JSON.stringify(reactionParams.value, null, 2)
    editParams.value = false
    paramsError.value = null
    paramsSaved.value = false
    showParams.value = true
  } catch (err) {
    toast.error(err instanceof Error ? err.message : 'Erreur lors du chargement des paramètres')
  }
}

const goEdit = (area: Area) => {
  router.push({ name: 'edit-area', params: { id: area.id } })
}

const resetParamsEditors = () => {
  actionParamsText.value = JSON.stringify(actionParams.value, null, 2)
  reactionParamsText.value = JSON.stringify(reactionParams.value, null, 2)
  paramsError.value = null
  paramsSaved.value = false
}

const closeParamsModal = () => {
  showParams.value = false
  editParams.value = false
  paramsError.value = null
  paramsSaved.value = false
}

const saveParams = async () => {
  if (!currentArea.value) return
  paramsError.value = null
  paramsSaved.value = false
  let actionObj: Record<string, any> | undefined
  let reactionObj: Record<string, any> | undefined
  try {
    actionObj = actionParamsText.value.trim() ? JSON.parse(actionParamsText.value) : {}
  } catch (e) {
    paramsError.value = 'JSON invalide pour les paramètres d\'action'
    return
  }
  try {
    reactionObj = reactionParamsText.value.trim() ? JSON.parse(reactionParamsText.value) : {}
  } catch (e) {
    paramsError.value = 'JSON invalide pour les paramètres de réaction'
    return
  }

  // Validate with server definitions when possible
  try {
    if (currentArea.value.action_id && actionObj) {
      await apiService.validateActionParams(currentArea.value.action_id, actionObj)
    }
    if (currentArea.value.reaction_id && reactionObj) {
      await apiService.validateReactionParams(currentArea.value.reaction_id, reactionObj)
    }
  } catch (e: any) {
    paramsError.value = e?.message || 'Validation des paramètres échouée'
    return
  }

  savingParams.value = true
  try {
    const payload: { action_params?: Record<string, any>; reaction_params?: Record<string, any> } = {}
    if (actionObj) payload.action_params = actionObj
    if (reactionObj) payload.reaction_params = reactionObj
    const res = await apiService.updateAreaParams(currentArea.value.id, payload)
    actionParams.value = res.action_params || {}
    reactionParams.value = res.reaction_params || {}
    paramsSaved.value = true
    editParams.value = false
  } catch (e: any) {
    paramsError.value = e?.message || 'Erreur lors de l\'enregistrement des paramètres'
  } finally {
    savingParams.value = false
  }
}

let nextRunsTimer: number | undefined

onMounted(async () => {
  const status = route.query.status as string
  const service = (route.query.service as string) || ''
  const message = route.query.message as string | undefined
  const token = route.query.token as string
  const created = route.query.created as string

  try {
    const ret = localStorage.getItem('oauthReturn') || ''
    if (status && service && (ret === '/services' || ret === '/connections')) {
      localStorage.removeItem('oauthReturn')
      router.replace({ path: ret, query: { status, service, ...(message ? { message } : {}) } })
      return
    }
  } catch {}

  if (status === 'success' && token) {
    apiService.setToken(token)
    router.replace({ path: '/applets', query: {} })
    await loadUserProfile()
  } else if (status === 'error') {
    const message = route.query.message as string
    console.error('OAuth error:', message)
    error.value = `Erreur d'authentification: ${message}`
  }

  // Afficher le toast de succès si une AREA vient d'être créée
  if (created === 'true') {
    toast.success('AREA créé avec succès!')
    router.replace({ path: '/applets', query: {} })
  }

  await loadAreas()
})

const toggleFavorite = async (area: Area) => {
  try {
    const res = await apiService.toggleFavorite(area.id)
    const updated = res.is_favorite
    const idx = areas.value.findIndex(a => a.id === area.id)
    if (idx !== -1) areas.value[idx].is_favorite = updated
  } catch (e: any) {
    toast.error(e?.message || 'Erreur lors du changement de favori')
  }
}

onUnmounted(() => {})
</script>

<style scoped>
.hero { display: flex; align-items: center; justify-content: flex-end; gap: 12px; margin-bottom: 12px; }
.toolbar { display: flex; justify-content: flex-end; align-items: center; gap: 12px; margin: 12px 0 16px; }
.search-wrap { min-width: 260px; }
.chip-select { border-radius: 999px; font-weight: 600; }

.loading, .error {
  text-align: center;
  padding: 40px;
  color: var(--text-muted);
}

.error {
  color: var(--danger-text);
}

.applets-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}

.params-view { display: flex; flex-direction: column; gap: 10px; }
.params-view h4 { margin: 8px 0 0; }
.code-block { background: var(--bg-elev); border: 1px solid var(--border); border-radius: 8px; padding: 12px; overflow: auto; }
.code-block.editor { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace; white-space: pre; }
.mode-bar { display: flex; justify-content: flex-end; }
.actions { display: flex; gap: 8px; justify-content: flex-end; position: sticky; bottom: 0; background: var(--bg-elev); padding-top: 8px; padding-bottom: 8px; border-top: 1px solid var(--border); }
.editor { min-height: 120px; }
.success { color: var(--success-text); }

/* Responsive Design */
@media (max-width: 768px) {
  /* Hero Section */
  .hero {
    justify-content: stretch;
    margin-bottom: 16px;
  }
  
  .hero .btn {
    width: 100%;
    justify-content: center;
  }
  
  /* Toolbar */
  .toolbar {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
    margin: 16px 0;
  }
  
  .search-wrap {
    min-width: unset;
    width: 100%;
  }
  
  .chip-select {
    width: 100%;
    padding: 10px 14px;
  }
  
  /* Applets Grid */
  .applets-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  /* Loading & Error */
  .loading, .error {
    padding: 30px 20px;
    font-size: 14px;
  }
  
  /* Params View (Modal Content) */
  .params-view {
    gap: 12px;
  }
  
  .params-view h4 {
    font-size: 14px;
    margin: 10px 0 0;
  }
  
  .code-block {
    padding: 10px;
    font-size: 12px;
    max-height: 200px;
  }
  
  .code-block.editor {
    font-size: 12px;
  }
  
  .editor {
    min-height: 100px;
  }
  
  .mode-bar {
    font-size: 14px;
  }
  
  .mode-bar label {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  
  /* Actions Buttons */
  .actions {
    flex-direction: column-reverse;
    gap: 10px;
    padding: 10px 0;
  }
  
  .actions .btn {
    width: 100%;
  }
  
  /* Success/Error Messages */
  .success,
  .params-view .error {
    font-size: 13px;
    padding: 8px;
    border-radius: 6px;
    text-align: center;
  }
}

/* Small Mobile (< 480px) */
@media (max-width: 480px) {
  .hero {
    margin-bottom: 12px;
  }
  
  .hero .btn {
    font-size: 14px;
    padding: 10px 16px;
  }
  
  .toolbar {
    margin: 12px 0;
  }
  
  .code-block {
    max-height: 150px;
    font-size: 11px;
  }
  
  .params-view h4 {
    font-size: 13px;
  }
}

/* Tablet (769px - 1024px) */
@media (min-width: 769px) and (max-width: 1024px) {
  .applets-grid {
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 14px;
  }
  
  .search-wrap {
    min-width: 220px;
  }
}
</style>
