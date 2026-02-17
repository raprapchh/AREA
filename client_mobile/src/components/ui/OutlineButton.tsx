import React from 'react'
import { TouchableOpacity, Text, StyleSheet, ViewStyle, TextStyle } from 'react-native'

type Props = {
  title: string
  onPress: () => void
  disabled?: boolean
  style?: ViewStyle
  textStyle?: TextStyle
  danger?: boolean
  size?: 'sm' | 'md' | 'lg'
  block?: boolean
  accessibilityLabel?: string
  accessibilityHint?: string
}

const paddings = {
  sm: { paddingVertical: 10, paddingHorizontal: 14 },
  md: { paddingVertical: 12, paddingHorizontal: 16 },
  lg: { paddingVertical: 14, paddingHorizontal: 18 },
}

const OutlineButton: React.FC<Props> = ({ title, onPress, disabled, style, textStyle, danger, size = 'md', block, accessibilityLabel, accessibilityHint }) => {
  return (
    <TouchableOpacity
      onPress={onPress}
      disabled={disabled}
      activeOpacity={0.9}
      style={[styles.container, paddings[size], block && styles.block, danger ? styles.danger : styles.neutral, style, disabled && { opacity: 0.6 }]}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel || title}
      accessibilityHint={accessibilityHint}
      hitSlop={{ top: 10, bottom: 10, left: 10, right: 10 }}
    >
      <Text style={[styles.text, danger ? styles.textDanger : styles.textNeutral, textStyle]} numberOfLines={1}>{title}</Text>
    </TouchableOpacity>
  )
}

const styles = StyleSheet.create({
  container: { borderRadius: 12, alignItems: 'center', justifyContent: 'center', borderWidth: 1, alignSelf: 'flex-start', height: 44 },
  block: { alignSelf: 'stretch' },
  neutral: { backgroundColor: '#f1f5f9', borderColor: '#e2e8f0' },
  danger: { backgroundColor: '#fff5f5', borderColor: '#fecaca' },
  text: { fontWeight: '800' },
  textNeutral: { color: '#0f172a' },
  textDanger: { color: '#b91c1c' },
})

export default OutlineButton
