import React from 'react'
import { NavigationContainer } from '@react-navigation/native'
import { createNativeStackNavigator } from '@react-navigation/native-stack'
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs'
import { Ionicons } from '@expo/vector-icons'
import { AuthProvider, useAuth } from './src/contexts/AuthContext'
import { ThemeProvider } from './src/contexts/ThemeContext'
import { ToastProvider } from './src/toast/ToastContext'
import { useExecutionToasts } from './src/hooks/useExecutionToasts'
import AuthScreen from './src/screens/AuthScreen'
import AppletsScreen from './src/screens/AppletsScreen'
import ServicesScreen from './src/screens/ServicesScreen'
import CreateAreaScreen from './src/screens/CreateAreaScreen'
import EditAreaScreen from './src/screens/EditAreaScreen'
import ProfileScreen from './src/screens/ProfileScreen'

const Stack = createNativeStackNavigator()
const Tabs = createBottomTabNavigator()

const MainTabs: React.FC = () => {
  useExecutionToasts(60000)
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: '#2563eb',
        tabBarInactiveTintColor: '#64748b',
        tabBarStyle: { backgroundColor: '#ffffff' },
        tabBarIcon: ({ color, size }) => {
          const map: Record<string, any> = {
            Applets: 'apps-outline',
            Services: 'grid-outline',
            Create: 'add-circle-outline',
            Profil: 'person-circle-outline',
          }
          const name = map[route.name] || 'ellipse-outline'
          return <Ionicons name={name as any} size={size} color={color} />
        },
      })}
    >
      <Tabs.Screen name="Applets" component={AppletsScreen} />
      <Tabs.Screen name="Services" component={ServicesScreen} />
      <Tabs.Screen name="Create" component={CreateAreaScreen} options={{ title: 'Créer' }} />
      <Tabs.Screen name="Profil" component={ProfileScreen} />
    </Tabs.Navigator>
  )
}

const AppNavigator: React.FC = () => {
  const { isAuthenticated } = useAuth()

  return (
    <NavigationContainer>
      <Stack.Navigator screenOptions={{ headerShown: false }}>
        {isAuthenticated ? (
          <>
            <Stack.Screen name="Main" component={MainTabs} />
            <Stack.Screen name="EditArea" component={EditAreaScreen} />
          </>
        ) : (
          <Stack.Screen name="Auth" component={AuthScreen} />
        )}
      </Stack.Navigator>
    </NavigationContainer>
  )
}

const App: React.FC = () => {
  return (
    <ThemeProvider>
      <AuthProvider>
        <ToastProvider>
          <AppNavigator />
        </ToastProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
