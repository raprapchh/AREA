<template>
  <RouterView v-slot="{ Component }">
    <transition name="page" mode="out-in">
      <component :is="Component" />
    </transition>
  </RouterView>
  <ToastContainer />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterView } from 'vue-router'
import { useTheme } from './composables/useTheme'
import { useAuth } from './composables/useAuth'
import ToastContainer from './components/ui/ToastContainer.vue'
import { useExecutionToasts } from './composables/useExecutionToasts'

useTheme()

const { loadUserProfile } = useAuth()
useExecutionToasts(60000)

// Charger le profil utilisateur au démarrage si un token existe
onMounted(async () => {
  const token = localStorage.getItem('token')
  if (token) {
    try {
      await loadUserProfile()
    } catch (err) {
      console.error('Failed to load user profile:', err)
    }
  }
})
</script>
