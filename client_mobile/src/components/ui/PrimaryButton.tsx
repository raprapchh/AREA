import React from 'react'
import { TouchableOpacity, Text, StyleSheet, ViewStyle, TextStyle } from 'react-native'
import { LinearGradient } from 'expo-linear-gradient'

type Props = {
  title: string
  onPress: () => void
  disabled?: boolean
  style?: ViewStyle
  textStyle?: TextStyle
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

const PrimaryButton: React.FC<Props> = ({ title, onPress, disabled, style, textStyle, size = 'md', block, accessibilityLabel, accessibilityHint }) => {
  return (
    <TouchableOpacity
      onPress={onPress}
      disabled={disabled}
      activeOpacity={0.9}
      style={[styles.container, block && styles.block, style, disabled && { opacity: 0.6 }]}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel || title}
      accessibilityHint={accessibilityHint}
      hitSlop={{ top: 10, bottom: 10, left: 10, right: 10 }}
    > 
      <LinearGradient colors={["#3b82f6", "#1d4ed8"]} start={{ x: 0, y: 0 }} end={{ x: 1, y: 1 }} style={[styles.gradient, paddings[size], block && styles.gradientBlock]}>
        <Text style={[styles.text, textStyle]} numberOfLines={1}>{title}</Text>
      </LinearGradient>
    </TouchableOpacity>
  )
}

const styles = StyleSheet.create({
  container: { borderRadius: 12, overflow: 'hidden', alignSelf: 'flex-start' },
  block: { alignSelf: 'stretch', width: '100%' },
  gradient: { alignItems: 'center', justifyContent: 'center', borderRadius: 12, minHeight: 44 },
  gradientBlock: { alignSelf: 'stretch' },
  text: { color: '#ffffff', fontWeight: '800' },
})

export default PrimaryButton
