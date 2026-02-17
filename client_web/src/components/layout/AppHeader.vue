<template>
  <header class="app-header" role="banner">
    <div class="left">
      <RouterLink to="/applets" class="brand" aria-label="AREA - Retour à l'accueil">AREA</RouterLink>
      <nav class="nav desktop-nav" role="navigation" aria-label="Navigation principale">
        <RouterLink to="/applets" class="link" active-class="active">Applets</RouterLink>
        <RouterLink to="/services" class="link" active-class="active">Services</RouterLink>
      </nav>
    </div>
    <div class="right">
      <button 
        class="btn ghost desktop-only" 
        type="button" 
        @click="handleCreate"
        aria-label="Créer une nouvelle AREA"
      >
        Créer
      </button>
      <ThemeToggle />
      <div class="user-menu desktop-only">
        <button 
          class="avatar" 
          type="button" 
          @click="toggleMenu"
          :aria-expanded="showMenu"
          aria-haspopup="true"
          :aria-label="`Menu utilisateur ${user?.username}`"
        >
          <span aria-hidden="true">{{ userInitials }}</span>
        </button>
        <div 
          v-if="showMenu" 
          class="dropdown fade-in"
          role="menu"
          aria-label="Menu utilisateur"
        >
          <div class="user-info" role="presentation">
            <div class="user-name">{{ user?.username }}</div>
            <div class="user-email">{{ user?.email }}</div>
          </div>
          <button class="dropdown-item" @click="handleProfile" role="menuitem">Mon profil</button>
          <button class="dropdown-item" @click="handleConnections" role="menuitem">Connexions OAuth</button>
          <button class="dropdown-item" @click="handleLogout" role="menuitem">Déconnexion</button>
        </div>
      </div>
      <!-- Burger Menu Button -->
      <button 
        class="burger-btn mobile-only"
        type="button"
        @click="toggleMobileMenu"
        :aria-expanded="showMobileMenu"
        aria-label="Menu de navigation"
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <line v-if="!showMobileMenu" x1="3" y1="6" x2="21" y2="6"></line>
          <line v-if="!showMobileMenu" x1="3" y1="12" x2="21" y2="12"></line>
          <line v-if="!showMobileMenu" x1="3" y1="18" x2="21" y2="18"></line>
          <line v-if="showMobileMenu" x1="18" y1="6" x2="6" y2="18"></line>
          <line v-if="showMobileMenu" x1="6" y1="6" x2="18" y2="18"></line>
        </svg>
      </button>
    </div>
  </header>
  
  <!-- Mobile Menu Overlay -->
  <Transition name="fade">
    <div v-if="showMobileMenu" class="mobile-overlay" @click="closeMobileMenu"></div>
  </Transition>
  
  <!-- Mobile Menu Panel -->
  <Transition name="slide">
    <div v-if="showMobileMenu" class="mobile-menu" role="dialog" aria-label="Menu de navigation mobile">
      <div class="mobile-menu-header">
        <div class="mobile-user-info">
          <div class="mobile-avatar">
            <span>{{ userInitials }}</span>
          </div>
          <div>
            <div class="mobile-user-name">{{ user?.username }}</div>
            <div class="mobile-user-email">{{ user?.email }}</div>
          </div>
        </div>
        <button 
          class="close-menu-btn"
          type="button"
          @click="closeMobileMenu"
          aria-label="Fermer le menu"
        >
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>
      
      <nav class="mobile-nav" role="navigation">
        <RouterLink to="/applets" class="mobile-link" active-class="active" @click="closeMobileMenu">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <rect x="3" y="3" width="7" height="7"></rect>
            <rect x="14" y="3" width="7" height="7"></rect>
            <rect x="14" y="14" width="7" height="7"></rect>
            <rect x="3" y="14" width="7" height="7"></rect>
          </svg>
          Applets
        </RouterLink>
        <RouterLink to="/services" class="mobile-link" active-class="active" @click="closeMobileMenu">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="3"></circle>
            <path d="M12 1v6m0 6v6m10-9h-6m-6 0H1"></path>
          </svg>
          Services
        </RouterLink>
        <button class="mobile-link" @click="handleCreateMobile">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="12" y1="5" x2="12" y2="19"></line>
            <line x1="5" y1="12" x2="19" y2="12"></line>
          </svg>
          Créer une AREA
        </button>
      </nav>
      
      <div class="mobile-menu-footer">
        <button class="mobile-link" @click="handleProfileMobile">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
            <circle cx="12" cy="7" r="4"></circle>
          </svg>
          Mon profil
        </button>
        <button class="mobile-link" @click="handleConnectionsMobile">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
            <circle cx="8.5" cy="7" r="4"></circle>
            <polyline points="17 11 19 13 23 9"></polyline>
          </svg>
          Connexions OAuth
        </button>
        <button class="mobile-link danger" @click="handleLogoutMobile">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
            <polyline points="16 17 21 12 16 7"></polyline>
            <line x1="21" y1="12" x2="9" y2="12"></line>
          </svg>
          Déconnexion
        </button>
      </div>
    </div>
  </Transition>
  
  <div class="separator" />
  <div class="subheader">
    <slot name="title" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useAuth } from '../../composables/useAuth'
import ThemeToggle from '../ui/ThemeToggle.vue'

const router = useRouter()
const { user, logout } = useAuth()

const showMenu = ref(false)
const showMobileMenu = ref(false)

const userInitials = computed(() => {
  if (!user.value) return 'U'
  return user.value.username
    .split(' ')
    .map(word => word.charAt(0))
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

const toggleMenu = () => {
  showMenu.value = !showMenu.value
}

const toggleMobileMenu = () => {
  showMobileMenu.value = !showMobileMenu.value
  // Prevent body scroll when menu is open
  if (showMobileMenu.value) {
    document.body.style.overflow = 'hidden'
  } else {
    document.body.style.overflow = ''
  }
}

const closeMobileMenu = () => {
  showMobileMenu.value = false
  document.body.style.overflow = ''
}

const handleCreate = () => {
  router.push('/create')
}

const handleCreateMobile = () => {
  router.push('/create')
  closeMobileMenu()
}

const handleProfile = () => {
  router.push('/profile')
  showMenu.value = false
}

const handleProfileMobile = () => {
  router.push('/profile')
  closeMobileMenu()
}

const handleConnections = () => {
  router.push('/connections')
  showMenu.value = false
}

const handleConnectionsMobile = () => {
  router.push('/connections')
  closeMobileMenu()
}

const handleLogout = () => {
  logout()
  showMenu.value = false
}

const handleLogoutMobile = () => {
  logout()
  closeMobileMenu()
}

const handleClickOutside = (event: Event) => {
  const target = event.target as HTMLElement
  if (!target.closest('.user-menu')) {
    showMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.body.style.overflow = ''
})
</script>

<style scoped>
.app-header {
  position: sticky; top: 0; z-index: 100;
  display: flex; align-items: center; justify-content: space-between;
  gap: 12px; padding: 10px 16px; background: color-mix(in srgb, var(--bg-elev) 86%, transparent);
  backdrop-filter: blur(8px); -webkit-backdrop-filter: blur(8px);
  border-bottom: 1px solid color-mix(in srgb, var(--border) 80%, transparent);
}
.left { display: flex; align-items: center; gap: 16px; }
.brand { font-weight: 900; color: var(--primary); text-decoration: none; font-size: 18px; letter-spacing: .5px; }
.nav { display: flex; gap: 10px; }
.link { color: var(--text-muted); text-decoration: none; font-weight: 700; padding: 8px 10px; border-radius: 8px; transition: color .15s ease, background .15s ease; }
.link.active, .link:hover { color: var(--primary); background: color-mix(in srgb, var(--primary-2) 12%, transparent); }
.right { display: flex; gap: 8px; align-items: center; }
.btn.ghost { background: var(--bg-elev); border: 1px solid var(--border); padding: 8px 10px; border-radius: 10px; font-weight: 700; color: var(--text); cursor: pointer; }
.btn.ghost:hover { background: color-mix(in srgb, var(--bg-elev) 80%, transparent); }
.user-menu {
  position: relative;
}

.avatar { width: 36px; height: 36px; border-radius: 999px; border: 2px solid var(--border); background: var(--bg-elev); color: var(--text); font-weight: 800; display: inline-flex; align-items: center; justify-content: center; cursor: pointer; }

.dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: var(--shadow);
  min-width: 200px;
  z-index: 1000;
  margin-top: 8px;
}

.user-info {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}

.user-name {
  font-weight: 600;
  color: var(--text);
  margin-bottom: 4px;
}

.user-email {
  font-size: 12px;
  color: var(--text-muted);
}

.dropdown-item {
  width: 100%;
  padding: 12px 16px;
  border: none;
  background: none;
  text-align: left;
  cursor: pointer;
  color: var(--text);
  font-weight: 500;
  border-bottom: 1px solid var(--border);
}

.dropdown-item:last-child {
  color: var(--danger-text);
  border-bottom: none;
}

.dropdown-item:hover {
  background: var(--muted);
}

.dropdown-item:last-child:hover {
  background: var(--danger-bg);
}
.separator { height: 1px; background: var(--border); }
.subheader { padding: 12px 16px; color: var(--text-muted); font-weight: 700; }

/* Burger Menu Button */
.burger-btn {
  display: none;
  width: 40px;
  height: 40px;
  padding: 8px;
  background: none;
  border: none;
  color: var(--text);
  cursor: pointer;
  border-radius: 8px;
  transition: background 0.2s ease;
}

.burger-btn:hover {
  background: var(--muted);
}

.burger-btn svg {
  width: 100%;
  height: 100%;
}

/* Mobile Overlay */
.mobile-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 99;
  backdrop-filter: blur(2px);
}

/* Mobile Menu Panel */
.mobile-menu {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: 85%;
  max-width: 320px;
  background: var(--bg);
  z-index: 101;
  display: flex;
  flex-direction: column;
  box-shadow: -4px 0 20px rgba(0, 0, 0, 0.2);
  overflow-y: auto;
}

.mobile-menu-header {
  padding: 24px 20px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elev);
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.mobile-user-info {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
}

.close-menu-btn {
  width: 40px;
  height: 40px;
  padding: 8px;
  background: none;
  border: none;
  color: var(--text);
  cursor: pointer;
  border-radius: 8px;
  transition: background 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.close-menu-btn:hover {
  background: var(--muted);
}

.close-menu-btn svg {
  width: 100%;
  height: 100%;
}

.mobile-avatar {
  width: 48px;
  height: 48px;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--primary), var(--primary-2));
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  font-size: 18px;
  flex-shrink: 0;
}

.mobile-user-name {
  font-weight: 700;
  color: var(--text);
  font-size: 16px;
  margin-bottom: 4px;
}

.mobile-user-email {
  font-size: 13px;
  color: var(--text-muted);
}

.mobile-nav {
  flex: 1;
  padding: 16px 0;
}

.mobile-link {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 14px 20px;
  border: none;
  background: none;
  text-align: left;
  text-decoration: none;
  color: var(--text);
  font-weight: 600;
  font-size: 15px;
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.mobile-link:hover {
  background: var(--muted);
}

.mobile-link.active {
  background: color-mix(in srgb, var(--primary-2) 15%, transparent);
  color: var(--primary);
}

.mobile-link svg {
  flex-shrink: 0;
}

.mobile-menu-footer {
  padding: 16px 0;
  border-top: 1px solid var(--border);
}

.mobile-link.danger {
  color: var(--danger-text);
}

.mobile-link.danger:hover {
  background: var(--danger-bg);
}

/* Transitions */
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.slide-enter-active, .slide-leave-active {
  transition: transform 0.3s ease;
}

.slide-enter-from, .slide-leave-to {
  transform: translateX(100%);
}

/* Responsive Breakpoints */
.mobile-only {
  display: none;
}

.desktop-only {
  display: flex;
}

@media (max-width: 768px) {
  .mobile-only {
    display: flex;
  }
  
  .desktop-only {
    display: none !important;
  }
  
  .desktop-nav {
    display: none !important;
  }
  
  .burger-btn {
    display: flex;
  }
  
  .app-header {
    padding: 10px 12px;
  }
  
  .brand {
    font-size: 16px;
  }
  
  .subheader {
    padding: 10px 12px;
    font-size: 14px;
  }
}

@media (max-width: 480px) {
  .mobile-menu {
    width: 100%;
    max-width: 100%;
  }
}
</style>
