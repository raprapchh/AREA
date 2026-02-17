import React, { useState, useEffect } from 'react'
import {
  View,
  Text,
  StyleSheet,
  FlatList,
  TouchableOpacity,
  Alert,
  RefreshControl,
} from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { StatusBar } from 'expo-status-bar'
import { useAuth } from '../contexts/AuthContext'
import { apiService, type Area, type Service } from '../services/api'

const DashboardScreen: React.FC = () => {
  const { user, logout } = useAuth()
  const [areas, setAreas] = useState<Area[]>([])
  const [services, setServices] = useState<Service[]>([])
  const [loading, setLoading] = useState(false)
  const [refreshing, setRefreshing] = useState(false)
  const [activeTab, setActiveTab] = useState<'areas' | 'services'>('areas')

  const loadAreas = async () => {
    try {
      const data = await apiService.getAreas()
      setAreas(data)
    } catch (error) {
      Alert.alert('Erreur', 'Impossible de charger les applets')
    }
  }

  const loadServices = async () => {
    try {
      const data = await apiService.getServices()
      setServices(data)
    } catch (error) {
      Alert.alert('Erreur', 'Impossible de charger les services')
    }
  }

  const handleRefresh = async () => {
    setRefreshing(true)
    if (activeTab === 'areas') {
      await loadAreas()
    } else {
      await loadServices()
    }
    setRefreshing(false)
  }

  const handleTriggerArea = async (area: Area) => {
    try {
      await apiService.triggerArea(area.id)
      Alert.alert('Succès', 'Applet déclenché avec succès!')
      setAreas(prev =>
        prev.map(a =>
          a.id === area.id
            ? {
                ...a,
                trigger_count: a.trigger_count + 1,
                last_triggered: new Date().toISOString(),
              }
            : a
        )
      )
    } catch (error) {
      Alert.alert('Erreur', 'Impossible de déclencher l\'applet')
    }
  }

  const handleToggleArea = async (area: Area) => {
    try {
      await apiService.updateArea(area.id, { is_active: !area.is_active })
      setAreas(prev =>
        prev.map(a =>
          a.id === area.id ? { ...a, is_active: !a.is_active } : a
        )
      )
    } catch (error) {
      Alert.alert('Erreur', 'Impossible de modifier l\'applet')
    }
  }

  const handleSubscribeToService = async (service: Service) => {
    try {
      await apiService.subscribeToService(service.id)
      Alert.alert('Succès', `Abonnement au service ${service.display_name} réussi!`)
    } catch (error) {
      Alert.alert('Erreur', 'Impossible de s\'abonner au service')
    }
  }

  useEffect(() => {
    if (activeTab === 'areas') {
      loadAreas()
    } else {
      loadServices()
    }
  }, [activeTab])

  const renderAreaItem = ({ item }: { item: Area }) => (
    <View style={styles.card}>
      <View style={styles.cardHeader}>
        <Text style={styles.cardTitle}>{item.name}</Text>
        <View
          style={[
            styles.statusBadge,
            item.is_active ? styles.statusActive : styles.statusInactive,
          ]}
        >
          <Text style={item.is_active ? styles.statusTextActive : styles.statusTextInactive}>
            {item.is_active ? 'Actif' : 'Inactif'}
          </Text>
        </View>
      </View>

      {item.description && (
        <Text style={styles.cardDescription}>{item.description}</Text>
      )}

      <View style={styles.cardMeta}>
        <Text style={styles.metaText}>
          Action: {item.action?.display_name || 'N/A'}
        </Text>
        <Text style={styles.metaText}>
          Réaction: {item.reaction?.display_name || 'N/A'}
        </Text>
        <Text style={styles.metaText}>
          Déclenchements: {item.trigger_count}
        </Text>
      </View>

      <View style={styles.cardActions}>
        <TouchableOpacity
          style={[
            styles.actionButton,
            item.is_active ? styles.actionButtonDanger : styles.actionButtonSuccess,
          ]}
          onPress={() => handleToggleArea(item)}
        >
          <Text style={styles.actionButtonText}>
            {item.is_active ? 'Désactiver' : 'Activer'}
          </Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[styles.actionButton, styles.actionButtonPrimary]}
          onPress={() => handleTriggerArea(item)}
        >
          <Text style={styles.actionButtonText}>Tester</Text>
        </TouchableOpacity>
      </View>
    </View>
  )

  const renderServiceItem = ({ item }: { item: Service }) => (
    <View style={styles.card}>
      <View style={styles.cardHeader}>
        <Text style={styles.cardTitle}>{item.display_name}</Text>
        <Text style={styles.serviceName}>{item.name}</Text>
      </View>

      <Text style={styles.cardDescription}>{item.description}</Text>

      <TouchableOpacity
        style={[styles.actionButton, styles.actionButtonPrimary]}
        onPress={() => handleSubscribeToService(item)}
      >
        <Text style={styles.actionButtonText}>Connecter</Text>
      </TouchableOpacity>
    </View>
  )

  return (
    <SafeAreaView style={styles.container} edges={['top', 'left', 'right']}> 
      <StatusBar style="dark" />
      <View style={styles.header}>
        <Text style={styles.headerTitle}>AREA</Text>
        <TouchableOpacity onPress={logout} style={styles.logoutButton}>
          <Text style={styles.logoutText}>Déconnexion</Text>
        </TouchableOpacity>
      </View>

      <View style={styles.userInfo}>
        <Text style={styles.welcomeText}>
          Bonjour, {user?.username || user?.email}!
        </Text>
      </View>

      <View style={styles.tabs}>
        <TouchableOpacity
          style={[styles.tab, activeTab === 'areas' && styles.activeTab]}
          onPress={() => setActiveTab('areas')}
        >
          <Text
            style={[
              styles.tabText,
              activeTab === 'areas' && styles.activeTabText,
            ]}
          >
            Applets
          </Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[styles.tab, activeTab === 'services' && styles.activeTab]}
          onPress={() => setActiveTab('services')}
        >
          <Text
            style={[
              styles.tabText,
              activeTab === 'services' && styles.activeTabText,
            ]}
          >
            Services
          </Text>
        </TouchableOpacity>
      </View>

      <FlatList
        data={(activeTab === 'areas' ? areas : services) as (Area | Service)[]}
        renderItem={((info: { item: Area | Service }) =>
          activeTab === 'areas'
            ? renderAreaItem({ item: info.item as Area })
            : renderServiceItem({ item: info.item as Service })) as any}
        keyExtractor={(item: Area | Service) => item.id}
        style={styles.list}
        contentContainerStyle={styles.listContent}
        refreshControl={
          <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
        }
        ListEmptyComponent={
          <View style={styles.emptyContainer}>
            <Text style={styles.emptyText}>
              {activeTab === 'areas'
                ? 'Aucune applet trouvée'
                : 'Aucun service trouvé'}
            </Text>
          </View>
        }
      />
    </SafeAreaView>
  )
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f8fafc',
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingHorizontal: 16,
    paddingVertical: 12,
    backgroundColor: '#ffffff',
    borderBottomWidth: 1,
    borderBottomColor: '#e2e8f0',
  },
  headerTitle: {
    fontSize: 24,
    fontWeight: '900',
    color: '#2f74d0',
  },
  logoutButton: {
    paddingHorizontal: 12,
    paddingVertical: 6,
    backgroundColor: '#ef4444',
    borderRadius: 6,
  },
  logoutText: {
    color: '#ffffff',
    fontWeight: '600',
    fontSize: 14,
  },
  userInfo: {
    paddingHorizontal: 16,
    paddingVertical: 8,
    backgroundColor: '#ffffff',
  },
  welcomeText: {
    fontSize: 16,
    color: '#64748b',
  },
  tabs: {
    flexDirection: 'row',
    backgroundColor: '#ffffff',
    paddingHorizontal: 16,
    paddingVertical: 8,
  },
  tab: {
    flex: 1,
    paddingVertical: 8,
    paddingHorizontal: 16,
    borderRadius: 8,
    alignItems: 'center',
  },
  activeTab: {
    backgroundColor: '#dbeafe',
  },
  tabText: {
    fontSize: 16,
    fontWeight: '600',
    color: '#64748b',
  },
  activeTabText: {
    color: '#2563eb',
  },
  list: {
    flex: 1,
  },
  listContent: {
    padding: 16,
  },
  card: {
    backgroundColor: '#ffffff',
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 2 },
    shadowOpacity: 0.1,
    shadowRadius: 4,
    elevation: 3,
  },
  cardHeader: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
    marginBottom: 8,
  },
  cardTitle: {
    fontSize: 18,
    fontWeight: '700',
    color: '#1e293b',
    flex: 1,
  },
  serviceName: {
    fontSize: 12,
    color: '#64748b',
    fontStyle: 'italic',
  },
  statusBadge: {
    paddingHorizontal: 8,
    paddingVertical: 4,
    borderRadius: 12,
  },
  statusActive: {
    backgroundColor: '#dcfce7',
  },
  statusInactive: {
    backgroundColor: '#fef2f2',
  },
  statusTextActive: {
    fontSize: 12,
    fontWeight: '700',
    color: '#166534',
  },
  statusTextInactive: {
    fontSize: 12,
    fontWeight: '700',
    color: '#991b1b',
  },
  cardDescription: {
    fontSize: 14,
    color: '#64748b',
    marginBottom: 12,
    lineHeight: 20,
  },
  cardMeta: {
    marginBottom: 12,
  },
  metaText: {
    fontSize: 12,
    color: '#64748b',
    marginBottom: 4,
  },
  cardActions: {
    flexDirection: 'row',
    gap: 8,
  },
  actionButton: {
    flex: 1,
    paddingVertical: 8,
    paddingHorizontal: 12,
    borderRadius: 8,
    alignItems: 'center',
  },
  actionButtonPrimary: {
    backgroundColor: '#3b82f6',
  },
  actionButtonSuccess: {
    backgroundColor: '#10b981',
  },
  actionButtonDanger: {
    backgroundColor: '#ef4444',
  },
  actionButtonText: {
    color: '#ffffff',
    fontSize: 14,
    fontWeight: '600',
  },
  emptyContainer: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    paddingVertical: 40,
  },
  emptyText: {
    fontSize: 16,
    color: '#64748b',
    textAlign: 'center',
  },
})

export default DashboardScreen
