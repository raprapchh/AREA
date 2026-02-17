<template>
	<div class="auth-page">
		<div class="top-controls">
			<ThemeToggle />
		</div>
		<AuthForm />
	</div>
</template>

<script setup lang="ts">
import AuthForm from '../components/AuthForm.vue'
import ThemeToggle from '../components/ui/ThemeToggle.vue'
import { useRouter, useRoute } from 'vue-router'
import { onMounted } from 'vue'
import { apiService } from '../services/api'

const router = useRouter()
const route = useRoute()

const goDashboard = () => router.push('/applets')

onMounted(() => {
  const status = route.query.status as string
  const token = route.query.token as string
  
  if (status === 'success' && token) {
    apiService.setToken(token)
    router.push('/applets')
  } else if (status === 'error') {
    const message = route.query.message as string
    console.error('OAuth error:', message)
  }
})
</script>

<style scoped>
.auth-page { position: relative; }
.top-controls { position: fixed; top: 16px; right: 16px; display: flex; align-items: center; gap: 8px; z-index: 1001; }
.close {
	display: inline-flex; align-items: center; justify-content: center;
	width: 36px; height: 36px; border-radius: 10px;
	border: 1px solid var(--border);
	background: color-mix(in srgb, var(--bg-elev) 85%, transparent);
	color: var(--primary);
	box-shadow: var(--shadow);
	backdrop-filter: blur(8px);
	-webkit-backdrop-filter: blur(8px);
	cursor: pointer;
}
.close:hover { filter: brightness(1.03); }
</style>
