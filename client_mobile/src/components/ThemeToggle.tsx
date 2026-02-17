import React, { useMemo } from 'react'
import { TouchableOpacity, View, StyleSheet, AccessibilityInfo } from 'react-native'
import { Ionicons } from '@expo/vector-icons'
import { useTheme } from '../contexts/ThemeContext'

const ThemeToggle: React.FC = () => {
  const { theme, toggle } = useTheme()

  const a11yLabel = useMemo(
    () => (theme === 'light' ? 'Activer le mode sombre' : 'Activer le mode clair'),
    [theme]
  )

  const handlePress = () => {
    toggle()
    AccessibilityInfo.announceForAccessibility?.(
      theme === 'light' ? 'Mode sombre activé' : 'Mode clair activé'
    )
  }

  return (
    <TouchableOpacity
      accessibilityRole="button"
      accessibilityLabel={a11yLabel}
      onPress={handlePress}
      activeOpacity={0.8}
      style={styles.button}
    >
      <View style={styles.iconWrap}>
        {theme === 'light' ? (
          <Ionicons name="sunny" size={18} color="#4c96e8" />
        ) : (
          <Ionicons name="moon" size={18} color="#e5edf8" />
        )}
      </View>
    </TouchableOpacity>
  )
}

const styles = StyleSheet.create({
  button: {
    paddingVertical: 8,
    paddingHorizontal: 10,
    borderRadius: 10,
    backgroundColor: 'rgba(255,255,255,0.85)',
    borderWidth: 1,
    borderColor: '#e5e7eb',
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 8 },
    shadowOpacity: 0.1,
    shadowRadius: 16,
  },
  iconWrap: {
    alignItems: 'center',
    justifyContent: 'center',
  },
})

export default ThemeToggle

