import React, { useMemo, useState } from 'react'
import {
  View,
  Text,
  TextInput,
  TouchableOpacity,
  StyleSheet,
  Alert,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  Image,
  Dimensions,
} from 'react-native'
import { useAuth } from '../contexts/AuthContext'
import { LinearGradient } from 'expo-linear-gradient'
import ThemeToggle from '../components/ThemeToggle'
import { useTheme } from '../contexts/ThemeContext'
import { StatusBar } from 'expo-status-bar'
import { useToast } from '../toast/ToastContext'
import { FontAwesome } from '@expo/vector-icons'

const AuthScreen: React.FC = () => {
  const { login, register, googleAuth, githubAuth, loading, error, clearError } = useAuth()
  const { theme } = useTheme()
  const toast = useToast()
  const [isLogin, setIsLogin] = useState(true)
  const [formData, setFormData] = useState({
    email: '',
    username: '',
    password: '',
    confirmPassword: '',
    firstName: '',
    lastName: '',
  })
  const handleInputChange = (field: string, value: string) => {
    setFormData(prev => ({ ...prev, [field]: value }))
    if (error) clearError()
  }

  const validateForm = () => {
    if (!formData.email || !formData.password) {
      Alert.alert('Erreur', 'Veuillez remplir tous les champs obligatoires')
      return false
    }

    if (!isLogin) {
      if (!formData.username) {
        Alert.alert('Erreur', 'Le nom d\'utilisateur est requis')
        return false
      }
      if (formData.password !== formData.confirmPassword) {
        Alert.alert('Erreur', 'Les mots de passe ne correspondent pas')
        return false
      }
    }

    return true
  }

  const handleSubmit = async () => {
    if (!validateForm()) return
    if (isLogin) {
      await login(formData.email, formData.password)
      toast.success('Connexion réussie')
    } else {
      await register({
        email: formData.email,
        username: formData.username,
        password: formData.password,
        first_name: formData.firstName || undefined,
        last_name: formData.lastName || undefined,
      })
      toast.success('Compte créé et connecté')
    }
  }

  const handleGoogleAuth = async () => {
    await googleAuth()
  }

  const handleGitHubAuth = async () => {
    await githubAuth()
  }

  const { width, height } = Dimensions.get('window')
  const circleSize = Math.min(Math.min(width, height) * 0.9, 820)

  const colors = useMemo(() => {
    if (theme === 'dark') {
      return {
        background: '#0b1220',
        cardBg: 'rgba(15,23,42,0.92)',
        border: '#1f2a3d',
        title: '#7bbcf5',
        subtitle: '#b6c2d1',
        text: '#e5edf8',
        tabsBg: '#0e1b2d',
        tabText: '#b6c2d1',
        activeTabText: '#7bbcf5',
        activeTabBg: '#0f172a',
        googleButtonBg: '#0f172a',
        googleButtonText: '#e5edf8',
        githubButtonBg: '#111827',
        githubButtonText: '#f9fafb',
        dividerLine: '#1f2a3d',
        dividerText: '#b6c2d1',
        inputBg: '#0f172a',
        inputBorder: '#1f2a3d',
        submitButtonBg: '#4c96e8',
        submitButtonDisabled: '#374151',
        submitButtonText: '#ffffff',
        note: '#b6c2d1',
        errorBg: '#3a0c0c',
        errorBorder: '#5c1515',
        errorText: '#fda4a4',
      }
    }
    return {
      background: '#f6f8fc',
      cardBg: 'rgba(255,255,255,0.85)',
      border: '#e5e7eb',
      title: '#2f74d0',
      subtitle: '#5b6b7d',
      text: '#0f172a',
      tabsBg: '#edf3fb',
      tabText: '#6883a8',
      activeTabText: '#4c96e8',
      activeTabBg: '#ffffff',
      googleButtonBg: '#ffffff',
      googleButtonText: '#1f2937',
      githubButtonBg: '#24292e',
      githubButtonText: '#ffffff',
      dividerLine: '#dde6f5',
      dividerText: '#7a8aa0',
      inputBg: '#ffffff',
      inputBorder: '#d1d5db',
      submitButtonBg: '#4c96e8',
      submitButtonDisabled: '#9ca3af',
      submitButtonText: '#ffffff',
      note: '#6b7280',
      errorBg: '#fee2e2',
      errorBorder: '#fecaca',
      errorText: '#dc2626',
    }
  }, [theme])

  return (
    <KeyboardAvoidingView
      style={[styles.container, { backgroundColor: colors.background }]}
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
    >
      <StatusBar style={theme === 'dark' ? 'light' : 'dark'} />
      <View style={styles.topControls} pointerEvents="box-none">
        <ThemeToggle />
      </View>
      <LinearGradient
        pointerEvents="none"
        colors={["#4c96e8", "#2f74d0"]}
        start={{ x: 0.2, y: 0.1 }}
        end={{ x: 1, y: 1 }}
        style={[
          styles.bgCircle,
          {
            width: circleSize,
            height: circleSize,
            borderRadius: circleSize / 2,
            right: Math.max(width * 0.08, -40),
            top: height * 0.08,
          },
        ]}
      />
      <ScrollView contentContainerStyle={styles.scrollContainer}>
        <View style={[styles.card, { backgroundColor: colors.cardBg, borderColor: colors.border }] }>
          <View style={styles.header}>
            <Text style={[styles.title, { color: colors.title }]}>AREA</Text>
            <Text style={[styles.subtitle, { color: colors.subtitle }]}>Action – Réaction</Text>
          </View>

          {error && (
            <View style={[styles.errorContainer, { backgroundColor: colors.errorBg, borderColor: colors.errorBorder }] }>
              <Text style={[styles.errorText, { color: colors.errorText }]}>{error}</Text>
            </View>
          )}

          <View style={[styles.tabs, { backgroundColor: colors.tabsBg }]}>
            <TouchableOpacity
              style={[styles.tab, isLogin && [styles.activeTab, { backgroundColor: colors.activeTabBg }]]}
              onPress={() => setIsLogin(true)}
            >
              <Text style={[styles.tabText, { color: colors.tabText }, isLogin && { color: colors.activeTabText } ]}>
                Connexion
              </Text>
            </TouchableOpacity>
            <TouchableOpacity
              style={[styles.tab, !isLogin && [styles.activeTab, { backgroundColor: colors.activeTabBg }]]}
              onPress={() => setIsLogin(false)}
            >
              <Text style={[styles.tabText, { color: colors.tabText }, !isLogin && { color: colors.activeTabText } ]}>
                Inscription
              </Text>
            </TouchableOpacity>
          </View>

          <TouchableOpacity style={[styles.googleButton, { backgroundColor: colors.googleButtonBg, borderColor: colors.border }]} onPress={handleGoogleAuth}>
            <Image
              source={require('../../assets/images/google.png')}
              style={styles.googleIcon}
              resizeMode="contain"
            />
            <Text style={[styles.googleButtonText, { color: colors.googleButtonText }]}>Continuer avec Google</Text>
          </TouchableOpacity>

          <TouchableOpacity style={[styles.githubButton, { backgroundColor: colors.githubButtonBg, borderColor: colors.border }]} onPress={handleGitHubAuth}>
            <FontAwesome name="github" size={20} color={colors.githubButtonText} style={{ marginRight: 8 }} />
            <Text style={[styles.githubButtonText, { color: colors.githubButtonText }]}>Continuer avec GitHub</Text>
          </TouchableOpacity>

          <View style={styles.divider}>
            <View style={[styles.dividerLine, { backgroundColor: colors.dividerLine }]} />
            <Text style={[styles.dividerText, { color: colors.dividerText }]}>ou</Text>
            <View style={[styles.dividerLine, { backgroundColor: colors.dividerLine }]} />
          </View>

          <View style={styles.form}>
            {!isLogin && (
              <>
                <TextInput
                  style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
                  placeholder="Nom d'utilisateur"
                  placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
                  value={formData.username}
                  onChangeText={(value) => handleInputChange('username', value)}
                  autoCapitalize="none"
                />
                <TextInput
                  style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
                  placeholder="Prénom"
                  placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
                  value={formData.firstName}
                  onChangeText={(value) => handleInputChange('firstName', value)}
                />
                <TextInput
                  style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
                  placeholder="Nom"
                  placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
                  value={formData.lastName}
                  onChangeText={(value) => handleInputChange('lastName', value)}
                />
              </>
            )}

            <TextInput
              style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
              placeholder="Email"
              placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
              value={formData.email}
              onChangeText={(value) => handleInputChange('email', value)}
              keyboardType="email-address"
              autoCapitalize="none"
            />

            <TextInput
              style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
              placeholder="Mot de passe"
              placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
              value={formData.password}
              onChangeText={(value) => handleInputChange('password', value)}
              secureTextEntry
            />

            {!isLogin && (
              <TextInput
                style={[styles.input, { backgroundColor: colors.inputBg, borderColor: colors.inputBorder, color: colors.text }]}
                placeholder="Confirmer le mot de passe"
                placeholderTextColor={theme === 'dark' ? '#b6c2d1' : '#7a8aa0'}
                value={formData.confirmPassword}
                onChangeText={(value) => handleInputChange('confirmPassword', value)}
                secureTextEntry
              />
            )}

            <TouchableOpacity
              style={[
                styles.submitButton,
                { backgroundColor: colors.submitButtonBg },
                loading && { backgroundColor: colors.submitButtonDisabled },
              ]}
              onPress={handleSubmit}
              disabled={loading}
            >
              <Text style={[styles.submitButtonText, { color: colors.submitButtonText }]}>
                {loading
                  ? 'Chargement...'
                  : isLogin
                  ? 'Se connecter'
                  : 'Créer le compte'}
              </Text>
            </TouchableOpacity>
          </View>
        </View>

        <Text style={[styles.note, { color: colors.note }]}>
          En continuant, vous acceptez nos CGU.
        </Text>
      </ScrollView>
    </KeyboardAvoidingView>
  )
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    overflow: 'visible',
  },
  topControls: {
    position: 'absolute',
    top: 56,
    right: 16,
    zIndex: 1001,
  },
  bgCircle: {
    position: 'absolute',
    zIndex: 0,
    opacity: 0.9,
  },
  scrollContainer: {
    flexGrow: 1,
    justifyContent: 'center',
    alignItems: 'center',
    padding: 24,
  },
  card: {
    position: 'relative',
    width: '100%',
    maxWidth: 440,
    borderWidth: 1,
    borderRadius: 18,
    padding: 20,
    zIndex: 1,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 10 },
    shadowOpacity: 0.08,
    shadowRadius: 22,
  },
  header: {
    alignItems: 'center',
    marginBottom: 32,
  },
  title: {
    fontSize: 36,
    fontWeight: '800',
    letterSpacing: 1,
  },
  subtitle: {
    fontSize: 16,
    marginTop: 4,
  },
  errorContainer: {
    borderWidth: 1,
    borderRadius: 8,
    padding: 12,
    marginBottom: 16,
  },
  errorText: { textAlign: 'center', fontSize: 14 },
  tabs: {
    flexDirection: 'row',
    borderRadius: 10,
    padding: 4,
    marginBottom: 16,
  },
  tab: {
    flex: 1,
    paddingVertical: 10,
    paddingHorizontal: 12,
    borderRadius: 8,
    alignItems: 'center',
  },
  activeTab: {
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 1 },
    shadowOpacity: 0.1,
    shadowRadius: 2,
    elevation: 2,
  },
  tabText: {
    fontWeight: '700',
  },
  googleButton: {
    borderWidth: 2,
    borderRadius: 12,
    paddingVertical: 12,
    paddingHorizontal: 14,
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'center',
    marginBottom: 16,
  },
  googleIcon: {
    width: 20,
    height: 20,
    marginRight: 8,
  },
  googleButtonText: {
    fontWeight: '700',
    fontSize: 16,
  },
  githubButton: {
    borderWidth: 2,
    borderRadius: 12,
    paddingVertical: 12,
    paddingHorizontal: 14,
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'center',
    marginBottom: 16,
  },
  githubIcon: {
    width: 20,
    height: 20,
    marginRight: 8,
  },
  githubButtonText: {
    fontWeight: '700',
    fontSize: 16,
  },
  divider: {
    flexDirection: 'row',
    alignItems: 'center',
    marginVertical: 16,
  },
  dividerLine: {
    flex: 1,
    height: 1,
  },
  dividerText: {
    marginHorizontal: 10,
    fontSize: 14,
  },
  form: {
    gap: 12,
  },
  input: {
    borderWidth: 2,
    borderRadius: 12,
    paddingVertical: 12,
    paddingHorizontal: 14,
    fontSize: 16,
  },
  submitButton: {
    borderRadius: 12,
    paddingVertical: 12,
    paddingHorizontal: 14,
    alignItems: 'center',
    marginTop: 8,
  },
  submitButtonText: {
    fontWeight: '700',
    fontSize: 16,
  },
  note: {
    textAlign: 'center',
    fontSize: 12,
    marginTop: 16,
  },
})

export default AuthScreen
