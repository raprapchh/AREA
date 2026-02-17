<template>
  <div>
    <AppHeader />
    <main id="main-content" class="container" role="main">
      <h1 class="title">Modifier l'AREA</h1>
      <p class="description">Ajustez le nom, la description et les paramètres.</p>

      <section v-if="loading" class="loading" role="status">Chargement…</section>
      <section v-else-if="error" class="error" role="alert">{{ error }}</section>
      <section v-else class="content">
        <div class="card elev-card">
          <h3>Détails</h3>
          <div class="grid-2">
            <div class="field">
              <label for="area-name">Nom *</label>
              <input id="area-name" v-model="name" type="text" class="input" placeholder="Nom de l'AREA" />
            </div>
            <div class="field">
              <label for="area-active">Statut</label>
              <div class="switcher">
                <button class="btn" @click="isActive = !isActive">{{ isActive ? 'Désactiver' : 'Activer' }}</button>
                <span class="badge" :class="isActive ? 'ok' : 'ko'">{{ isActive ? 'Actif' : 'Inactif' }}</span>
              </div>
            </div>
          </div>
          <div class="field">
            <label for="area-desc">Description</label>
            <textarea id="area-desc" v-model="description" class="textarea" rows="3" placeholder="Description (optionnel)"></textarea>
          </div>
        </div>

        <div class="card elev-card">
          <ParamGrid title="Paramètres de l'Action" :params="actionParams" :model="actionValues" :show-errors="showActionErrors" />
        </div>
        <div class="card elev-card">
          <ParamGrid title="Paramètres de la Réaction" :params="reactionParams" :model="reactionValues" :show-errors="showReactionErrors" />
        </div>

        <div class="actions">
          <button class="btn" @click="goBack">Annuler</button>
          <button class="btn primary" @click="save" :disabled="saving">{{ saving ? 'Enregistrement…' : 'Enregistrer' }}</button>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeader from '../components/layout/AppHeader.vue'
import ParamGrid from '../components/ui/ParamGrid.vue'
import { apiService, type Area } from '@/services/api'
import toast from '@/services/toast'

type Param = {
  name: string
  type: 'string' | 'number' | 'textarea' | 'select' | 'datetime' | 'text'
  description: string
  example?: string | number
  min?: number
  max?: number
  required?: boolean
  options?: Array<{ label: string; value: string | number }>
}

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const saving = ref(false)
const error = ref<string | null>(null)

const area = ref<Area | null>(null)
const name = ref('')
const description = ref('')
const isActive = ref(true)

const actionParams = ref<Param[]>([])
const reactionParams = ref<Param[]>([])
const actionValues = ref<Record<string, any>>({})
const reactionValues = ref<Record<string, any>>({})
const showActionErrors = ref(false)
const showReactionErrors = ref(false)

function localizeParams(params: Param[]): Param[] {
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
  const ph: Record<string, string> = {
    'Leave empty for all projects': 'Laisser vide pour tous les projets',
    'Task name': 'Nom de la tâche',
    'Task description': 'Description de la tâche',
    'Project ID (optional)': 'ID du projet (optionnel)',
    'Project name': 'Nom du projet',
    'Color code': 'Code couleur',
    'Task ID': 'ID de la tâche',
    'Enter the message to send in chat': 'Saisissez le message à envoyer dans le chat',
    'Enter the new stream title': 'Saisissez le nouveau titre du stream',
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
  return (params || []).map(p => {
    const np: any = { ...p }
    if (map[np.description]) np.description = map[np.description]
    if (typeof np.placeholder === 'string' && ph[np.placeholder]) np.placeholder = ph[np.placeholder]
    if (typeof np.example === 'string' && ph[np.example]) np.example = ph[np.example]
    if (Array.isArray(np.options)) np.options = np.options.map((o: any) => ({ ...o, label: map[o.label] || o.label }))
    return np
  })
}

function isFilled(v: any) { return v !== null && v !== undefined && (typeof v !== 'string' || v.trim().length > 0) }

function validateRequired(params: Param[], values: Record<string, any>): boolean {
  const missing: string[] = []
  for (const p of params) if (p.required && !isFilled(values[p.name])) missing.push(p.description || p.name)
  if (missing.length) { toast.error(`Champs requis manquants: ${missing.join(', ')}`); return false }
  return true
}

async function load() {
  loading.value = true
  error.value = null
  try {
    const id = String(route.params.id || '')
    const a = await apiService.getArea(id)
    area.value = a
    name.value = a.name || ''
    description.value = a.description || ''
    isActive.value = !!a.is_active
    const [actDef, reactDef, stored] = await Promise.all([
      apiService.getActionParams(a.action_id),
      apiService.getReactionParams(a.reaction_id),
      apiService.getAreaParams(a.id),
    ])
    actionParams.value = localizeParams(actDef.parameters as Param[])
    reactionParams.value = localizeParams(reactDef.parameters as Param[])
    actionValues.value = stored.action_params || {}
    reactionValues.value = stored.reaction_params || {}
  } catch (e: any) {
    error.value = e?.message || 'Erreur lors du chargement de l\'AREA'
  } finally { loading.value = false }
}

async function save() {
  if (!area.value) return
  showActionErrors.value = true
  showReactionErrors.value = true
  if (!name.value.trim()) { toast.error('Le nom est requis'); return }
  if (!validateRequired(actionParams.value, actionValues.value)) return
  if (!validateRequired(reactionParams.value, reactionValues.value)) return
  try {
    saving.value = true
    await apiService.updateArea(area.value.id, { name: name.value.trim(), description: description.value || '', is_active: isActive.value })
    await apiService.updateAreaParams(area.value.id, { action_params: actionValues.value, reaction_params: reactionValues.value })
    toast.success('AREA mise à jour')
    router.push('/applets')
  } catch (e: any) {
    toast.error(e?.message || 'Erreur lors de l\'enregistrement')
  } finally { saving.value = false }
}

function goBack() { router.back() }

onMounted(load)
</script>

<style scoped>
.title { font-size: 32px; font-weight: 900; color: var(--text); margin: 6px 0 8px; text-align: center; }
.description { color: var(--text-muted); text-align: center; margin: 0 0 18px; }
.content { display: grid; gap: 14px; }
.card { padding: 16px; border-radius: 14px; border: 1px solid var(--border); background: var(--bg-elev); }
.grid-2 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.field label { display: block; font-weight: 700; color: var(--text); margin-bottom: 6px; }
.input { width: 100%; height: 42px; padding: 0 12px; border: 1px solid var(--border); border-radius: 10px; background: var(--bg); color: var(--text); }
.textarea { width: 100%; min-height: 90px; padding: 10px 12px; border: 1px solid var(--border); border-radius: 10px; background: var(--bg); color: var(--text); }
.switcher { display: flex; align-items: center; gap: 10px; }
.badge { display: inline-flex; align-items: center; padding: 4px 10px; border-radius: 999px; font-weight: 800; font-size: 12px; border: 1px solid var(--border); background: var(--muted-2); color: var(--text-muted); }
.badge.ok { background: var(--success-bg); border-color: var(--success-border); color: var(--success-text); }
.badge.ko { background: var(--danger-bg); border-color: var(--danger-border); color: var(--danger-text); }
.actions { display: flex; justify-content: end; gap: 8px; }
.loading, .error { text-align: center; padding: 40px; color: var(--text-muted); }

@media (max-width: 768px) {
  .grid-2 { grid-template-columns: 1fr; }
}
</style>

