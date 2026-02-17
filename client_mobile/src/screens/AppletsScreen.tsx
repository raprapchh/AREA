import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  View,
  Text,
  StyleSheet,
  Dimensions,
  TextInput,
  TouchableOpacity,
  FlatList,
  RefreshControl,
  Alert,
} from "react-native";
import { Modal } from 'react-native'
import * as WebBrowser from 'expo-web-browser'
import { SafeAreaView } from "react-native-safe-area-context";
import { useNavigation, useRoute, useFocusEffect } from "@react-navigation/native";
import { apiService, type Area, type Hook, type Action, type Reaction } from "../services/api";
import { useToast } from "../toast/ToastContext";
import PrimaryButton from "../components/ui/PrimaryButton";

const { width } = Dimensions.get("window");

export default function AppletsScreen() {
  const navigation = useNavigation<any>();
  const route = useRoute<any>();
  const [areas, setAreas] = useState<Area[]>([]);
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<
    "all" | "active" | "inactive"
  >("all");
  const [showFavoritesOnly, setShowFavoritesOnly] = useState(false);
  const toast = useToast();
  const [nextRuns, setNextRuns] = useState<Record<string, string>>({})
  const nextRunsTimer = useRef<ReturnType<typeof setInterval> | null>(null)
  const [actionNames, setActionNames] = useState<Record<string, string>>({})
  const [reactionNames, setReactionNames] = useState<Record<string, string>>({})
  const [deleteConfirm, setDeleteConfirm] = useState<{ open: boolean; area?: Area } | null>(null)

  const filteredAreas = useMemo(() => {
    let list = areas;
    if (showFavoritesOnly) {
      list = list.filter((a) => a.is_favorite);
    }
    if (statusFilter !== "all") {
      const wantActive = statusFilter === "active";
      list = list.filter((a) => !!a.is_active === wantActive);
    }
    if (!searchQuery) return list;
    const q = searchQuery.toLowerCase();
    return list.filter(
      (a) =>
        a.name.toLowerCase().includes(q) ||
        a.description?.toLowerCase().includes(q)
    );
  }, [areas, searchQuery, statusFilter, showFavoritesOnly]);

  const loadAreas = async () => {
    setLoading(true);
    try {
      const data = await apiService.getAreas();
      setAreas(data);
      try {
        const list = await apiService.getHooks()
        const map: Record<string, string> = {}
        list.forEach((h: Hook) => {
          const id = (h as any).area?.id || h.area_id
          if (id && h.next_check) map[id] = h.next_check
        })
        setNextRuns(map)
      } catch {}
      try {
        const [acts, reacts] = await Promise.all([
          apiService.getActions(),
          apiService.getReactions(),
        ])
        const aMap: Record<string, string> = {}
        ;(acts as Action[]).forEach(a => { aMap[a.id] = a.display_name })
        const rMap: Record<string, string> = {}
        ;(reacts as Reaction[]).forEach(r => { rMap[r.id] = r.display_name })
        setActionNames(aMap); setReactionNames(rMap)
      } catch {}
    } catch (e) {
      toast.error("Impossible de charger les applets");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAreas();
    const refreshNextRuns = async () => {
      try {
        const list = await apiService.getHooks()
        const map: Record<string, string> = {}
        list.forEach((h: Hook) => {
          const id = (h as any).area?.id || h.area_id
          if (id && h.next_check) map[id] = h.next_check
        })
        setNextRuns(map)
      } catch {}
    }
    nextRunsTimer.current = setInterval(refreshNextRuns, 60_000)
    return () => { if (nextRunsTimer.current) clearInterval(nextRunsTimer.current) }
  }, []);

  useFocusEffect(
    React.useCallback(() => {
      loadAreas();
    }, [])
  )

  useEffect(() => {
    if (route?.params && (route.params as any).refresh) {
      loadAreas();
    }
  }, [route?.params])

  const onRefresh = async () => {
    setRefreshing(true);
    await loadAreas();
    setRefreshing(false);
  };

  const handleToggle = async (area: Area) => {
    try {
      const next = !area.is_active;
      await apiService.updateArea(area.id, { is_active: next });
      setAreas((prev) =>
        prev.map((a) =>
          a.id === area.id ? { ...a, is_active: next } : a
        )
      );
      toast.success(next ? 'Applet activé' : 'Applet désactivé');
    } catch (e) {
      toast.error("Impossible de modifier l'applet");
    }
  };

  const DISCORD_BOT_INVITE_URL = 'https://discord.com/oauth2/authorize?client_id=1427808038387187834&scope=bot&permissions=68608'
  const handleTrigger = async (area: Area) => {
    try {
      const rname = (area as any)?.reaction?.display_name?.toLowerCase?.() || ''
      const sname = (area as any)?.reaction?.service?.name?.toLowerCase?.() || ''
      if (sname === 'github' || /github/i.test((area as any)?.reaction?.service?.display_name || '')) {
        const params = await apiService.getAreaParams(area.id)
        const rp = params?.reaction_params || {}
        const rkey = ((area as any)?.reaction?.name || '').toLowerCase()
        const isCreatePR = rkey === 'create_pull_request' || /create\s*pull\s*request/i.test(rname)
        const isAddLabel = rkey === 'add_label_to_issue' || /add\s*label/i.test(rname)
        if (isCreatePR) {
          const ownerOk = typeof rp.owner === 'string' && rp.owner.trim().length > 0
          const repoOk = typeof rp.repo === 'string' && rp.repo.trim().length > 0
          const headOk = typeof rp.head === 'string' && rp.head.trim().length > 0 && rp.head !== 'feature-branch'
          if (!ownerOk || !repoOk || !headOk) {
            Alert.alert(
              'Paramètres GitHub incomplets',
              "Pour créer une Pull Request, renseignez 'owner', 'repo' et la branche 'head'.",
              [
                { text: 'Annuler', style: 'cancel' },
                { text: 'Éditer', onPress: () => navigation.navigate('EditArea', { area }) }
              ]
            )
            return
          }
        }
        if (isAddLabel) {
          const ownerOk = typeof rp.owner === 'string' && rp.owner.trim().length > 0
          const repoOk = typeof rp.repo === 'string' && rp.repo.trim().length > 0
          const issueOk = (typeof rp.issue_number === 'number' && rp.issue_number > 0) || (typeof rp.issue_number === 'string' && /^\d+$/.test(rp.issue_number))
          const labelOk = typeof rp.label === 'string' && rp.label.trim().length > 0
          if (!ownerOk || !repoOk || !issueOk || !labelOk) {
            Alert.alert(
              'Paramètres GitHub incomplets',
              "Pour ajouter un label, renseignez 'owner', 'repo', 'issue_number' et 'label'.",
              [
                { text: 'Annuler', style: 'cancel' },
                { text: 'Éditer', onPress: () => navigation.navigate('EditArea', { area }) }
              ]
            )
            return
          }
        }
      }
      if (sname === 'trello' || /trello/i.test((area as any)?.reaction?.service?.display_name || '')) {
        const rkey = ((area as any)?.reaction?.name || '').toLowerCase()
        const isAddComment = rkey === 'add_comment' || /add\s*comment/i.test(rname)
        if (isAddComment) {
          const params = await apiService.getAreaParams(area.id)
          const rp = params?.reaction_params || {}
          const card = (rp.card_id ?? '').toString().trim()
          const text = (rp.text ?? '').toString().trim()
          if (!card || !text) {
            Alert.alert(
              'Paramètres Trello incomplets',
              "Pour commenter une carte, renseignez 'card_id' (ID, shortLink ou URL de la carte) et 'text'.",
              [
                { text: 'Annuler', style: 'cancel' },
                { text: 'Éditer', onPress: () => navigation.navigate('EditArea', { area }) }
              ]
            )
            return
          }
        }
      }
    } catch {}
    try {
      await apiService.triggerArea(area.id)
      try {
        const execs = await apiService.getAreaExecutions(area.id)
        const last = Array.isArray(execs) && execs.length ? execs[0] : null
        const status = (last as any)?.status || ''
        const err = (last as any)?.error || ''
        const msg = last?.message || ''
        if (status && String(status).toLowerCase() === 'failed') {
          if (/discord/i.test(err) && /(bot token|permission|requires a Bot token|no Discord bot token)/i.test(err)) {
            Alert.alert(
              'Discord: action échouée',
              "Le bot Discord n'est pas invité ou le token n'est pas configuré. Invitez le bot sur votre serveur.",
              [
                { text: 'OK' },
                { text: 'Inviter le bot', onPress: async () => {
                    try { await WebBrowser.openBrowserAsync(DISCORD_BOT_INVITE_URL) } catch {}
                  }
                }
              ]
            )
          } else if (/github/i.test(err) && /(create pull request|create_pull_request|pull request|pulls)/i.test(err)) {
            Alert.alert(
              'GitHub: paramètres invalides',
              "Impossible de créer la Pull Request (404). Vérifiez 'owner', 'repo', 'head' (branche source) et 'base'.",
              [
                { text: 'Annuler', style: 'cancel' },
                { text: 'Éditer', onPress: () => navigation.navigate('EditArea', { area }) }
              ]
            )
          } else {
            toast.error(err || 'La réaction a échoué')
          }
          return
        }
        if (/^timer/i.test(msg)) {
          const cleaned = msg.replace(/^Timer\s+(?:notification|event):\s*/i, '') || msg
          toast.info(cleaned)
        } else if (/^Weather\s+(?:alert|info)/i.test(msg) || /Weather condition met/i.test(msg) || /Alerte météo/i.test(msg) || /Info(?:s)? météo/i.test(msg)) {
          toast.info(msg)
        } else {
          toast.success('Applet déclenché avec succès!')
        }
      } catch {
        toast.success('Applet déclenché avec succès!')
      }
      setAreas((prev) =>
        prev.map((a) =>
          a.id === area.id
            ? {
                ...a,
                trigger_count: a.trigger_count + 1,
                last_triggered: new Date().toISOString(),
              }
            : a
        )
      )
    } catch (e) {
      toast.error('Erreur lors du déclenchement')
    }
  };

  const handleDelete = async (area: Area) => {
    try {
      await apiService.deleteArea(area.id)
      setAreas(prev => prev.filter(a => a.id !== area.id))
      toast.success('AREA supprimée')
    } catch (e) {
      toast.error('Erreur lors de la suppression')
    }
  }

  

  const handleToggleFavorite = async (area: Area) => {
    try {
      const result = await apiService.toggleFavorite(area.id);
      setAreas((prev) =>
        prev.map((a) =>
          a.id === area.id ? { ...a, is_favorite: result.is_favorite } : a
        )
      );
    } catch (e) {
      toast.error("Impossible de modifier le favori");
    }
  };

  const renderItem = ({ item }: { item: Area }) => (
    <View style={styles.card}>
      <View style={styles.cardHeader}>
        <View style={styles.cardHeaderLeft}>
          <TouchableOpacity onPress={() => handleToggleFavorite(item)}>
            <Text style={styles.starIcon}>
              {item.is_favorite ? "★" : "☆"}
            </Text>
          </TouchableOpacity>
          <Text style={styles.cardTitle}>{item.name}</Text>
        </View>
        <View
          style={[
            styles.badge,
            item.is_active ? styles.badgeOk : styles.badgeKo,
          ]}
        >
          <Text
            style={item.is_active ? styles.badgeOkText : styles.badgeKoText}
          >
            {item.is_active ? "Actif" : "Inactif"}
          </Text>
        </View>
      </View>
      {item.description ? (
        <Text style={styles.cardDesc}>{item.description}</Text>
      ) : null}
      <Text style={styles.meta}><Text style={styles.metaLabel}>Action:</Text> {actionNames[item.action_id] || (item as any).action?.display_name || '—'}</Text>
      <Text style={styles.meta}><Text style={styles.metaLabel}>Réaction:</Text> {reactionNames[item.reaction_id] || (item as any).reaction?.display_name || '—'}</Text>
      <Text style={styles.meta}><Text style={styles.metaLabel}>Déclenchements:</Text> {item.trigger_count}</Text>
      <View style={styles.actionsRow}>
        <TouchableOpacity
          style={[styles.btn, styles.btnQuart, styles.btnPrimary]}
          onPress={() => navigation.navigate('EditArea', { area: item })}
          accessibilityLabel={`Modifier l'applet ${item.name}`}
          accessibilityHint="Ouvre l'écran d'édition de l'applet"
        >
          <Text style={styles.btnText} numberOfLines={1} ellipsizeMode="clip">Modifier</Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[
            styles.btn, styles.btnQuart,
            item.is_active ? styles.btnDanger : styles.btnSuccess,
          ]}
          onPress={() => handleToggle(item)}
        >
          <Text style={styles.btnText} numberOfLines={1} ellipsizeMode="clip">
            {item.is_active ? "Désactiver" : "Activer"}
          </Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[styles.btn, styles.btnQuart, styles.btnDanger]}
          onPress={() => setDeleteConfirm({ open: true, area: item })}
        >
          <Text style={styles.btnText} numberOfLines={1} ellipsizeMode="clip">Supprimer</Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[styles.btn, styles.btnQuart, styles.btnPrimary]}
          onPress={() => handleTrigger(item)}
        >
          <Text style={styles.btnText} numberOfLines={1} ellipsizeMode="clip">Tester</Text>
        </TouchableOpacity>
      </View>
    </View>
  );

  return (
    <SafeAreaView style={styles.safe} edges={["top", "left", "right"]}>
      <View style={styles.container}>
        <View style={styles.heroCol}>
          <Text style={styles.title}>Vos Applets</Text>
          <Text style={styles.subtitle}>Gérez et testez vos automatisations en un clin d’œil.</Text>
          <PrimaryButton title="+ Créer une AREA" onPress={() => navigation.navigate('Create')} style={{ marginTop: 12 }} block />
        </View>

        <View style={styles.toolbar}>
          <View style={styles.tabs}>
            <Text style={[styles.tab, styles.tabActive]}>Applets</Text>
            <TouchableOpacity onPress={() => navigation.navigate("Services")}>
              <Text style={styles.tab}>Services</Text>
            </TouchableOpacity>
          </View>
          <View style={styles.searchBlock}>
            <TextInput
              style={styles.search}
              placeholder="🔎 Rechercher des applets"
              value={searchQuery}
              onChangeText={setSearchQuery}
            />
            <View style={styles.filterRow}>
              <TouchableOpacity
                onPress={() => setShowFavoritesOnly(!showFavoritesOnly)}
                style={[
                  styles.filterChip,
                  showFavoritesOnly && styles.filterChipActive,
                ]}
              >
                <Text
                  style={[
                    styles.filterText,
                    showFavoritesOnly && styles.filterTextActive,
                  ]}
                >
                  {showFavoritesOnly ? "★" : "☆"} Favoris
                </Text>
              </TouchableOpacity>
              {(["all", "active", "inactive"] as const).map((s) => (
                <TouchableOpacity
                  key={s}
                  onPress={() => setStatusFilter(s)}
                  style={[
                    styles.filterChip,
                    statusFilter === s && styles.filterChipActive,
                  ]}
                >
                  <Text
                    style={[
                      styles.filterChipText,
                      statusFilter === s && styles.filterChipTextActive,
                    ]}
                  >
                    {s === "all"
                      ? "Tous"
                      : s === "active"
                        ? "Actifs"
                        : "Inactifs"}
                  </Text>
                </TouchableOpacity>
              ))}
            </View>
          </View>
        </View>

        <FlatList
          data={filteredAreas}
          keyExtractor={(item) => item.id}
          renderItem={renderItem}
          refreshControl={
            <RefreshControl refreshing={refreshing} onRefresh={onRefresh} />
          }
          contentContainerStyle={{ paddingBottom: 20 }}
          ListEmptyComponent={
            !loading ? (
              <View style={{ alignItems: "center", marginTop: 30 }}>
                <Text style={{ color: "#64748b", marginBottom: 8 }}>
                  Aucune applet
                </Text>
                <View style={{ alignItems: "center" }}>
                  <PrimaryButton
                    title="Créer une AREA"
                    onPress={() => navigation.navigate("Create")}
                    size="sm"
                    textStyle={{ fontSize: 16 }}
                  />
                </View>
              </View>
            ) : null
          }
        />
      </View>
      {/* Delete confirmation modal */}
      <Modal visible={!!deleteConfirm?.open} transparent animationType="fade" onRequestClose={() => setDeleteConfirm(null)}>
        <View style={styles.modalBackdrop}>
          <View style={styles.modalCard}>
            <Text style={styles.modalTitle}>Supprimer l’applet ?</Text>
            <Text style={styles.modalText}>
              Êtes-vous sûr de vouloir supprimer
              {deleteConfirm?.area ? ` « ${deleteConfirm.area.name} »` : ''} ?
              Cette action est irréversible.
            </Text>
            <View style={styles.modalActions}>
              <TouchableOpacity style={styles.btnGhost} onPress={() => setDeleteConfirm(null)}>
                <Text style={styles.btnGhostText}>Annuler</Text>
              </TouchableOpacity>
              <TouchableOpacity
                style={[styles.btnDangerFull]}
                onPress={async () => {
                  if (deleteConfirm?.area) {
                    const a = deleteConfirm.area
                    setDeleteConfirm(null)
                    await handleDelete(a)
                  } else {
                    setDeleteConfirm(null)
                  }
                }}
              >
                <Text style={styles.btnDangerText}>Supprimer</Text>
              </TouchableOpacity>
            </View>
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: "#fff" },
  container: { flex: 1, padding: 16 },
  heroCol: { marginBottom: 16 },
  title: { fontSize: width * 0.08, fontWeight: "900", color: "#0f172a" },
  subtitle: { fontSize: width * 0.04, color: "#64748b", marginTop: 4 },
  toolbar: { flexDirection: "column", gap: 10, marginBottom: 12 },
  tabs: { flexDirection: "row", gap: 16 },
  tab: {
    fontWeight: "800",
    color: "#415874",
    paddingBottom: 4,
    borderBottomWidth: 3,
    borderBottomColor: "transparent",
  },
  tabActive: { color: "#0f172a", borderBottomColor: "#3b82f6" },
  searchBlock: { gap: 8 },
  search: {
    borderWidth: 1,
    borderColor: "#e5e7eb",
    borderRadius: 12,
    paddingVertical: 10,
    paddingHorizontal: 12,
    width: "100%",
  },
  filterRow: { flexDirection: "row", flexWrap: "wrap", gap: 6 },
  filterChip: {
    paddingHorizontal: 10,
    paddingVertical: 6,
    borderRadius: 999,
    borderWidth: 1,
    borderColor: "#e5e7eb",
    backgroundColor: "#f1f5f9",
  },
  filterChipActive: { backgroundColor: "#dbeafe", borderColor: "#bfdbfe" },
  filterChipText: { color: "#334155", fontWeight: "700" },
  filterChipTextActive: { color: "#1d4ed8" },
  filterText: { color: "#334155", fontWeight: "700" },
  filterTextActive: { color: "#1d4ed8" },
  card: {
    backgroundColor: "#ffffff",
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
    borderWidth: 1,
    borderColor: "#e5e7eb",
  },
  cardHeader: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
  },
  cardHeaderLeft: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
  },
  starIcon: {
    fontSize: 24,
    color: "#fbbf24",
  },
  cardTitle: { fontSize: 16, fontWeight: "800", color: "#0f172a" },
  cardDesc: { color: "#64748b", marginTop: 6 },
  meta: { color: "#64748b", marginTop: 8, fontSize: 12 },
  metaLabel: { fontWeight: '800', color: '#0f172a' },
  badge: {
    paddingHorizontal: 10,
    paddingVertical: 6,
    borderRadius: 999,
    borderWidth: 1,
  },
  badgeOk: { backgroundColor: "#ecfdf5", borderColor: "#bbf7d0" },
  badgeKo: { backgroundColor: "#fef2f2", borderColor: "#fecaca" },
  badgeOkText: { color: "#166534", fontWeight: "800", fontSize: 12 },
  badgeKoText: { color: "#991b1b", fontWeight: "800", fontSize: 12 },
  actionsRow: { flexDirection: "row", justifyContent: 'space-between', gap: 4, marginTop: 12 },
  btn: { paddingVertical: 9, borderRadius: 8, alignItems: "center", minWidth: 0 },
  btnQuart: { width: '23.5%' },
  btnPrimary: { backgroundColor: "#3b82f6" },
  btnSuccess: { backgroundColor: "#10b981" },
  btnDanger: { backgroundColor: "#ef4444" },
  btnText: { color: "#ffffff", fontWeight: "800", fontSize: 11 },
  // Modal styles
  modalBackdrop: { flex: 1, backgroundColor: 'rgba(0,0,0,0.35)', alignItems: 'center', justifyContent: 'center', padding: 16 },
  modalCard: { backgroundColor: '#fff', borderRadius: 12, padding: 16, borderWidth: 1, borderColor: '#e5e7eb', width: '100%', maxWidth: 380 },
  modalTitle: { fontSize: 18, fontWeight: '900', color: '#0f172a' },
  modalText: { color: '#475569', marginTop: 8, lineHeight: 18, fontSize: 12 },
  modalActions: { flexDirection: 'row', justifyContent: 'flex-end', gap: 10, marginTop: 16 },
  btnGhost: { paddingVertical: 10, paddingHorizontal: 14, borderRadius: 10, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#fff' },
  btnGhostText: { color: '#0f172a', fontWeight: '800' },
  btnDangerFull: { paddingVertical: 10, paddingHorizontal: 14, borderRadius: 10, backgroundColor: '#ef4444' },
  btnDangerText: { color: '#fff', fontWeight: '800' },
});
