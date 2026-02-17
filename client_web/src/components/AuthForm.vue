<template>
  <div class="auth">
    <div class="bg-circle" aria-hidden="true" />

    <div class="card" role="region" aria-labelledby="auth-title">
      <h1 id="auth-title" class="title">AREA</h1>
      <p class="subtitle">Action – Réaction</p>

      <div v-if="error" class="error-message">
        {{ error }}
      </div>

      <div class="tabs" role="tablist" aria-label="Choisir un mode">
        <button class="tab" :class="{ active: mode==='login' }" role="tab" :aria-selected="mode==='login'" @click="mode='login'">Connexion</button>
        <button class="tab" :class="{ active: mode==='register' }" role="tab" :aria-selected="mode==='register'" @click="mode='register'">Inscription</button>
      </div>

      <div class="oauth">
        <button class="btn oauth google" type="button" @click="handleGoogleAuth" :disabled="loading">
          <span class="icon" aria-hidden="true">
            <svg width="18" height="18" viewBox="0 0 48 48" xmlns="http://www.w3.org/2000/svg">
              <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.9-6.9C35.9 1.9 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.19l8.97 6.96C13.6 14.6 18.35 9.5 24 9.5z"/>
              <path fill="#4285F4" d="M46.5 24c0-1.64-.15-3.2-.44-4.7H24v9.04h12.7c-.55 2.96-2.2 5.48-4.7 7.18l7.2 5.6C43.95 37.06 46.5 31 46.5 24z"/>
              <path fill="#FBBC05" d="M11.53 20.15l-8.97-6.96C.9 15.44 0 19.61 0 24c0 4.33.88 8.45 2.48 12.18l9.05-7.02A13.9 13.9 0 0 1 10 24c0-1.34.24-2.62.68-3.85z"/>
              <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.9-5.79l-7.2-5.6c-2 1.35-4.56 2.14-8.7 2.14-5.66 0-10.42-3.8-12.1-8.95l-9.05 7.02C6.74 44.3 14.62 48 24 48z"/>
            </svg>
          </span>
          Continuer avec Google
        </button>
        <button class="btn oauth github" type="button" @click="handleGitHubAuth" :disabled="loading">
          <span class="icon" aria-hidden="true">
            <svg width="18" height="18" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg" fill="currentColor">
              <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
            </svg>
          </span>
          Continuer avec GitHub
        </button>
      </div>

      <div class="divider" role="separator"><span>ou</span></div>

      <form class="form" @submit.prevent="handleSubmit">
        <template v-if="mode==='register'">
          <label class="field">
            <span>Nom d'utilisateur</span>
            <input 
              type="text" 
              placeholder="Votre nom d'utilisateur" 
              autocomplete="username"
              v-model="form.username"
              required
            />
          </label>
          <label class="field">
            <span>Prénom</span>
            <input 
              type="text" 
              placeholder="Votre prénom" 
              autocomplete="given-name"
              v-model="form.firstName"
            />
          </label>
          <label class="field">
            <span>Nom</span>
            <input 
              type="text" 
              placeholder="Votre nom" 
              autocomplete="family-name"
              v-model="form.lastName"
            />
          </label>
        </template>

        <label class="field">
          <span>Email</span>
          <input 
            type="email" 
            autocomplete="email" 
            v-model="form.email"
            required
          />
        </label>

        <label class="field">
          <span>Mot de passe</span>
          <input 
            type="password" 
            autocomplete="current-password" 
            v-model="form.password"
            required
          />
        </label>

        <template v-if="mode==='register'">
          <label class="field">
            <span>Confirmer le mot de passe</span>
            <input 
              type="password" 
              autocomplete="new-password" 
              v-model="form.confirmPassword"
              required
            />
          </label>
        </template>

        <button class="btn primary" type="submit" :disabled="loading">
          {{ loading ? 'Chargement...' : (mode==='login' ? 'Se connecter' : 'Créer le compte') }}
        </button>
      </form>
    </div>
  </div>
  <p class="note">En continuant, vous acceptez nos CGU.</p>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import toast from '../services/toast'
import { useAuth } from '../composables/useAuth'

const { login, register, googleAuth, githubAuth, loading, error } = useAuth()

const mode = ref<'login' | 'register'>('login')

const form = reactive({
  email: '',
  username: '',
  password: '',
  confirmPassword: '',
  firstName: '',
  lastName: ''
})

const handleSubmit = async () => {
  if (mode.value === 'login') {
    await login(form.email, form.password)
  } else {
    if (form.password !== form.confirmPassword) {
      toast.warning('Les mots de passe ne correspondent pas')
      return
    }
    await register({
      email: form.email,
      username: form.username,
      password: form.password,
      first_name: form.firstName,
      last_name: form.lastName
    })
  }
}

const handleGoogleAuth = async () => {
  await googleAuth()
}

const handleGitHubAuth = async () => {
  await githubAuth()
}
</script>

<style scoped>
.auth {
  position: relative;
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background: var(--bg);
  overflow: hidden;
  font-family: system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif;
}

.bg-circle {
  position: absolute;
  width: min(90vmin, 820px);
  height: min(90vmin, 820px);
  border-radius: 50%;
  background:
    radial-gradient(60% 60% at 50% 40%, rgba(255,255,255,.2), rgba(255,255,255,0) 70%),
    radial-gradient(100% 100% at 50% 50%, var(--primary-2), var(--primary));
  opacity: 0.9;
  filter: blur(0.5px) saturate(1.05);
  right: max(8vw, -40px);
  top: 8vh;
  box-shadow: inset 0 -40px 120px rgba(0,0,0,.06);
}

.card {
  position: relative;
  width: min(440px, 100%);
  background: color-mix(in srgb, var(--bg-elev) 85%, transparent);
  border: 1px solid var(--border);
  box-shadow: var(--shadow);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  border-radius: 18px;
  padding: 20px;
}

.title {
  margin: 2px 0 0;
  font-weight: 800;
  letter-spacing: 1px;
  color: var(--primary);
  text-align: center;
}
.subtitle { text-align: center; margin: 4px 0 14px; color: var(--text-muted); }

.tabs { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; background: var(--muted); border-radius: 10px; padding: 4px; margin-bottom: 14px; }
.tab { border: 0; background: transparent; padding: 10px 12px; border-radius: 8px; font-weight: 700; color: var(--text-muted); cursor: pointer; }
.tab.active { background: var(--bg-elev); color: var(--primary-2); box-shadow: 0 0 0 1px var(--border) inset; }

.oauth { display: grid; gap: 10px; margin: 8px 0 10px; }
.btn { display: inline-flex; align-items: center; justify-content: center; gap: 10px; width: 100%; padding: 12px 14px; border-radius: 12px; font-weight: 700; cursor: pointer; transition: transform .06s ease, box-shadow .2s ease; }
.btn:active { transform: translateY(1px); }
.oauth.google { background: var(--bg-elev); color: var(--text); border: 1px solid var(--border); box-shadow: var(--shadow); }
.oauth.google:hover { box-shadow: 0 10px 24px rgba(0,0,0,.08); }
.oauth.github { background: #111827; color: #f9fafb; border: 2px solid #0b1220; box-shadow: 0 6px 18px rgba(17,24,39,.3); }
.oauth.github:hover { filter: brightness(1.05); }
.oauth .icon { display: inline-flex; }

.divider { display: grid; grid-template-columns: 1fr auto 1fr; gap: 10px; align-items: center; color: var(--text-muted); margin: 6px 0 8px; }
.divider::before, .divider::after { content: ''; height: 1px; background: var(--border); }

.form { display: grid; gap: 10px; }
.field { display: grid; gap: 6px; }
.field span { font-weight: 700; color: var(--text); }
.field input { padding: 12px 14px; border-radius: 12px; border: 1px solid var(--border); background: var(--bg-elev); color: var(--text); outline: none; transition: border-color .15s ease, box-shadow .15s ease, background .2s ease, color .2s ease; }
.field input::placeholder { color: var(--text-muted); }
.field input:focus { border-color: var(--primary-2); box-shadow: 0 0 0 4px color-mix(in srgb, var(--primary-2) 25%, transparent); }
.field input:-webkit-autofill,
.field input:-webkit-autofill:hover,
.field input:-webkit-autofill:focus {
  -webkit-text-fill-color: var(--text);
  transition: background-color 5000s ease-in-out 0s;
  box-shadow: 0 0 0 40px var(--bg-elev) inset;
  caret-color: var(--text);
}

.primary { background: linear-gradient(145deg, var(--primary-2), var(--primary)); color: #fff; border: none; box-shadow: 0 10px 22px rgba(76,150,232,.35); }
.primary:hover { filter: brightness(1.02); }
:global([data-theme="dark"]) .primary {
  box-shadow: 0 10px 22px rgba(76,150,232,.25);
}

.note { margin-top: 10px; text-align: center; color: var(--text-muted); font-size: 12px; }

.error-message {
  background: var(--danger-bg);
  border: 1px solid var(--danger-border);
  color: var(--danger-text);
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 16px;
  font-size: 14px;
  text-align: center;
}
</style>
