<template>
  <div class="profile-page">
    <AppHeader>
      <template #title>
        <h1>Mon Profil</h1>
      </template>
    </AppHeader>

    <main id="main-content" class="container" role="main">
      <div class="profile-card">
        <div class="profile-header">
          <div class="avatar-large">
            <span>{{ userInitials }}</span>
          </div>
          <div class="header-info">
            <h2>{{ user?.username }}</h2>
            <p class="email">{{ user?.email }}</p>
            <span v-if="user?.is_admin" class="admin-badge">Administrateur</span>
          </div>
        </div>

        <section class="profile-section" aria-labelledby="personal-info-heading">
          <h3 id="personal-info-heading">Informations personnelles</h3>
          <div class="info-grid">
            <div class="info-item">
              <label>Nom d'utilisateur</label>
              <div class="value">{{ user?.username || 'Non renseigné' }}</div>
            </div>
            <div class="info-item">
              <label>Email</label>
              <div class="value">{{ user?.email }}</div>
            </div>
            <div class="info-item">
              <label>Prénom</label>
              <div class="value">{{ user?.first_name || 'Non renseigné' }}</div>
            </div>
            <div class="info-item">
              <label>Nom</label>
              <div class="value">{{ user?.last_name || 'Non renseigné' }}</div>
            </div>
          </div>
        </section>

        <section class="profile-section" aria-labelledby="account-info-heading">
          <h3 id="account-info-heading">Compte</h3>
          <div class="info-grid">
            <div class="info-item">
              <label>Membre depuis</label>
              <div class="value">{{ formatDate(user?.created_at) }}</div>
            </div>
            <div class="info-item">
              <label>Dernière mise à jour</label>
              <div class="value">{{ formatDate(user?.updated_at) }}</div>
            </div>
          </div>
        </section>

        <section class="profile-section" aria-labelledby="edit-profile-heading">
          <h3 id="edit-profile-heading">Modifier le profil</h3>
          <form @submit.prevent="handleUpdateProfile" class="edit-form">
            <div class="form-row">
              <div class="form-group">
                <label for="username">Nom d'utilisateur</label>
                <input
                  id="username"
                  v-model="editForm.username"
                  type="text"
                  placeholder="Votre nom d'utilisateur"
                  required
                />
              </div>
              <div class="form-group">
                <label for="email">Email</label>
                <input
                  id="email"
                  v-model="editForm.email"
                  type="email"
                  placeholder="votre@email.com"
                  required
                />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label for="first_name">Prénom</label>
                <input
                  id="first_name"
                  v-model="editForm.first_name"
                  type="text"
                  placeholder="Votre prénom"
                />
              </div>
              <div class="form-group">
                <label for="last_name">Nom</label>
                <input
                  id="last_name"
                  v-model="editForm.last_name"
                  type="text"
                  placeholder="Votre nom"
                />
              </div>
            </div>
            <div class="form-actions">
              <button type="button" class="btn secondary" @click="resetForm">Annuler</button>
              <button type="submit" class="btn primary" :disabled="loading">
                {{ loading ? 'Enregistrement...' : 'Enregistrer les modifications' }}
              </button>
            </div>
            <div v-if="updateError" class="error-message">{{ updateError }}</div>
            <div v-if="updateSuccess" class="success-message">Profil mis à jour avec succès !</div>
          </form>
        </section>

        <section class="profile-section danger-zone" aria-labelledby="danger-zone-heading">
          <h3 id="danger-zone-heading">Zone de danger</h3>
          <p class="danger-description">
            Actions irréversibles concernant votre compte
          </p>
          <button class="btn danger" @click="handleDeleteAccount">
            Supprimer mon compte
          </button>
        </section>

        <ConfirmDialog
          v-model="showDeleteConfirm"
          type="danger"
          title="Supprimer votre compte ?"
          message="Cette action est irréversible. Confirmez la suppression de votre compte."
          confirm-text="Supprimer"
          cancel-text="Annuler"
          @confirm="confirmDeleteAccount"
          @cancel="cancelDeleteAccount"
        />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import toast from '../services/toast'
import { ref, computed, onMounted } from 'vue'
import { useAuth } from '../composables/useAuth'
import { apiService } from '../services/api'
import AppHeader from '../components/layout/AppHeader.vue'
import ConfirmDialog from '../components/ui/ConfirmDialog.vue'

const { user, setUser } = useAuth()
const loading = ref(false)
const updateError = ref<string | null>(null)
const updateSuccess = ref(false)

const editForm = ref({
  username: '',
  email: '',
  first_name: '',
  last_name: ''
})

const userInitials = computed(() => {
  if (!user.value) return 'U'
  return user.value.username
    .split(' ')
    .map(word => word.charAt(0))
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

const formatDate = (dateString?: string) => {
  if (!dateString) return 'Non disponible'
  const date = new Date(dateString)
  return date.toLocaleDateString('fr-FR', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const resetForm = () => {
  if (user.value) {
    editForm.value = {
      username: user.value.username,
      email: user.value.email,
      first_name: user.value.first_name || '',
      last_name: user.value.last_name || ''
    }
  }
  updateError.value = null
  updateSuccess.value = false
}

const handleUpdateProfile = async () => {
  loading.value = true
  updateError.value = null
  updateSuccess.value = false

  try {
    const updatedUser = await apiService.updateProfile(editForm.value)
    setUser(updatedUser)
    updateSuccess.value = true
    setTimeout(() => {
      updateSuccess.value = false
    }, 3000)
  } catch (err) {
    updateError.value = err instanceof Error ? err.message : 'Erreur lors de la mise à jour du profil'
  } finally {
    loading.value = false
  }
}

const showDeleteConfirm = ref(false)
const handleDeleteAccount = () => {
  showDeleteConfirm.value = true
}
const confirmDeleteAccount = async () => {
  showDeleteConfirm.value = false
  // TODO: Implémenter la suppression de compte côté API si nécessaire
  toast.error('Suppression de compte: fonctionnalité à implémenter')
}
const cancelDeleteAccount = () => {
  showDeleteConfirm.value = false
}

onMounted(() => {
  resetForm()
})
</script>

<style scoped>
.profile-page {
  min-height: 100vh;
  background: var(--bg);
}

.container {
  max-width: 900px;
  margin: 0 auto;
  padding: 32px 16px;
}

.profile-card {
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 16px;
  overflow: hidden;
}

.profile-header {
  display: flex;
  align-items: center;
  gap: 24px;
  padding: 32px;
  background: linear-gradient(135deg, var(--primary-2) 0%, var(--primary) 100%);
  border-bottom: 1px solid var(--border);
}

.avatar-large {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: var(--bg-elev);
  border: 3px solid rgba(255, 255, 255, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  font-weight: 800;
  color: var(--primary);
  flex-shrink: 0;
}

.header-info h2 {
  margin: 0 0 8px 0;
  font-size: 28px;
  color: white;
}

.header-info .email {
  margin: 0 0 8px 0;
  color: rgba(255, 255, 255, 0.9);
  font-size: 14px;
}

.admin-badge {
  display: inline-block;
  padding: 4px 12px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
  color: white;
}

.profile-section {
  padding: 32px;
  border-bottom: 1px solid var(--border);
}

.profile-section:last-child {
  border-bottom: none;
}

.profile-section h3 {
  margin: 0 0 20px 0;
  font-size: 18px;
  color: var(--text);
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.info-item label {
  display: block;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 8px;
}

.info-item .value {
  font-size: 15px;
  color: var(--text);
  font-weight: 500;
}

.info-item .value.code {
  font-family: 'Courier New', monospace;
  font-size: 13px;
  color: var(--text-muted);
  word-break: break-all;
}

.status-badge {
  display: inline-block;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
}

.status-badge.active {
  background: var(--success-bg);
  color: var(--success-text);
}

.status-badge.inactive {
  background: var(--danger-bg);
  color: var(--danger-text);
}

.edit-form {
  max-width: 600px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
}

.form-group label {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
  margin-bottom: 8px;
}

.form-group input {
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg);
  color: var(--text);
  font-size: 14px;
  transition: border-color 0.2s;
}

.form-group input:focus {
  outline: none;
  border-color: var(--primary);
}

.form-actions {
  display: flex;
  gap: 12px;
  margin-top: 24px;
}

.btn {
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-weight: 600;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn.primary {
  background: var(--primary);
  color: white;
}

.btn.primary:hover {
  background: var(--primary-2);
}

.btn.primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn.secondary {
  background: var(--bg);
  color: var(--text);
  border: 1px solid var(--border);
}

.btn.secondary:hover {
  background: var(--muted);
}

.btn.danger {
  background: var(--danger-bg);
  color: var(--danger-text);
  border: 1px solid var(--danger-text);
}

.btn.danger:hover {
  background: var(--danger-text);
  color: white;
}

.error-message {
  margin-top: 16px;
  padding: 12px;
  background: var(--danger-bg);
  color: var(--danger-text);
  border-radius: 8px;
  font-size: 14px;
}

.success-message {
  margin-top: 16px;
  padding: 12px;
  background: var(--success-bg);
  color: var(--success-text);
  border-radius: 8px;
  font-size: 14px;
}

.danger-zone {
  background: color-mix(in srgb, var(--danger-bg) 30%, transparent);
}

.danger-description {
  color: var(--text-muted);
  margin-bottom: 16px;
  font-size: 14px;
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    text-align: center;
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .info-grid {
    grid-template-columns: 1fr;
  }
}
</style>
