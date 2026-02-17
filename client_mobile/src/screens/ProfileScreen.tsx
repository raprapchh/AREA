import React, { useEffect, useMemo, useState } from "react";
import {
  View,
  Text,
  StyleSheet,
  TouchableOpacity,
  Alert,
  TextInput,
  ScrollView,
  Dimensions,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useAuth } from "../contexts/AuthContext";
import PrimaryButton from "../components/ui/PrimaryButton";
import OutlineButton from "../components/ui/OutlineButton";
import ConnectionsScreen from "./ConnectionsScreen";
import { apiService } from "../services/api";
import { useToast } from "../toast/ToastContext";
import { LinearGradient } from "expo-linear-gradient";

type Tab = "profile" | "connections";

const ProfileScreen: React.FC = () => {
  const { user, setUser, logout } = useAuth();
  const toast = useToast();
  const [activeTab, setActiveTab] = useState<Tab>("profile");
  const [form, setForm] = useState({
    username: "",
    email: "",
    first_name: "",
    last_name: "",
  });
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const screenWidth = Dimensions.get("window").width;
  const isSmall = screenWidth < 380;

  const confirmLogout = () => {
    Alert.alert("Déconnexion", "Voulez-vous vous déconnecter ?", [
      { text: "Annuler", style: "cancel" },
      { text: "Déconnexion", style: "destructive", onPress: () => { logout(); toast.info("Déconnecté"); } },
    ]);
  };

  const initials = useMemo(() => {
    if (!user?.username) return "U";
    return user.username.substring(0, 2).toUpperCase();
  }, [user?.username]);

  const formatDate = (date?: string) => {
    if (!date) return "Non disponible";
    const d = new Date(date);
    return d.toLocaleDateString("fr-FR", {
      year: "numeric",
      month: "long",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  const resetForm = () => {
    setForm({
      username: user?.username || "",
      email: user?.email || "",
      first_name: user?.first_name || "",
      last_name: user?.last_name || "",
    });
    setMessage(null);
    setError(null);
  };

  useEffect(() => {
    resetForm();
  }, [user?.id]);

  const handleSave = async () => {
    setSaving(true);
    setMessage(null);
    setError(null);
    try {
      const updated = await apiService.updateProfile({
        username: form.username,
        email: form.email,
        first_name: form.first_name,
        last_name: form.last_name,
      });
      setUser(updated);
      setMessage("Profil mis à jour avec succès !");
      setTimeout(() => setMessage(null), 2500);
      toast.success('Profil mis à jour')
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : "Erreur lors de la mise à jour du profil"
      );
      toast.error('Erreur lors de la mise à jour du profil')
    } finally {
      setSaving(false);
    }
  };

  return (
    <SafeAreaView style={styles.safe} edges={["top", "left", "right"]}>
      <View style={styles.container}>
        <Text style={styles.title}>Profil</Text>

        <View style={styles.tabs}>
          <TouchableOpacity onPress={() => setActiveTab("profile")}>
            <Text
              style={[styles.tab, activeTab === "profile" && styles.tabActive]}
            >
              Mon profil
            </Text>
          </TouchableOpacity>
          <TouchableOpacity onPress={() => setActiveTab("connections")}>
            <Text
              style={[
                styles.tab,
                activeTab === "connections" && styles.tabActive,
              ]}
            >
              Connexions
            </Text>
          </TouchableOpacity>
        </View>

        {activeTab === "profile" ? (
          <ScrollView
            style={{ flex: 1 }}
            contentContainerStyle={{ paddingBottom: 24 }}
          >
            <View style={styles.profileCard}>
              <LinearGradient
                colors={["#3b82f6", "#2563eb"]}
                start={{ x: 0, y: 0 }}
                end={{ x: 1, y: 1 }}
                style={styles.profileHeader}
              >
                <View style={styles.avatarLarge}>
                  <Text style={styles.avatarText}>{initials}</Text>
                </View>
                <View style={{ flex: 1 }}>
                  <Text
                    style={styles.headerName}
                    numberOfLines={1}
                    ellipsizeMode="tail"
                  >
                    {user?.username || "Utilisateur"}
                  </Text>
                  <Text
                    style={[styles.headerEmail, styles.singleLine]}
                    numberOfLines={1}
                    ellipsizeMode="middle"
                    adjustsFontSizeToFit
                    minimumFontScale={0.85}
                  >
                    {user?.email || ""}
                  </Text>
                </View>
              </LinearGradient>

              <View style={styles.section}>
                <Text style={styles.sectionTitle}>
                  Informations personnelles
                </Text>
                <View style={styles.infoGrid}>
                  <View
                    style={[
                      styles.infoItem,
                      { width: isSmall ? "100%" : "48%" },
                    ]}
                  >
                    <Text style={styles.label}>Nom d'utilisateur</Text>
                    <Text style={styles.value}>
                      {user?.username || "Non renseigné"}
                    </Text>
                  </View>
                  <View
                    style={[
                      styles.infoItem,
                      { width: isSmall ? "100%" : "48%" },
                    ]}
                  >
                    <Text style={styles.label}>Email</Text>
                    <Text
                      style={[styles.value, styles.singleLine]}
                      numberOfLines={1}
                      ellipsizeMode="middle"
                      adjustsFontSizeToFit
                      minimumFontScale={0.85}
                    >
                      {user?.email || "Non renseigné"}
                    </Text>
                  </View>
                  <View
                    style={[
                      styles.infoItem,
                      { width: isSmall ? "100%" : "48%" },
                    ]}
                  >
                    <Text style={styles.label}>Prénom</Text>
                    <Text style={styles.value}>
                      {user?.first_name || "Non renseigné"}
                    </Text>
                  </View>
                  <View
                    style={[
                      styles.infoItem,
                      { width: isSmall ? "100%" : "48%" },
                    ]}
                  >
                    <Text style={styles.label}>Nom</Text>
                    <Text style={styles.value}>
                      {user?.last_name || "Non renseigné"}
                    </Text>
                  </View>
                </View>
              </View>

              <View style={styles.section}>
                <Text style={styles.sectionTitle}>Compte</Text>
                <View style={styles.infoGrid}>
                  <View style={styles.infoItem}>
                    <Text style={styles.label}>Membre depuis</Text>
                    <Text style={styles.value}>
                      {formatDate(user?.created_at)}
                    </Text>
                  </View>
                  <View style={styles.infoItem}>
                    <Text style={styles.label}>Dernière mise à jour</Text>
                    <Text style={styles.value}>
                      {formatDate(user?.updated_at)}
                    </Text>
                  </View>
                </View>
              </View>

              <View style={styles.section}>
                <Text style={styles.sectionTitle}>Modifier le profil</Text>
                <View style={{ gap: 12 }}>
                  <View
                    style={[
                      styles.formRow,
                      isSmall && { flexDirection: "column" },
                    ]}
                  >
                    <View style={styles.formGroup}>
                      <Text style={styles.inputLabel}>Nom d'utilisateur</Text>
                      <TextInput
                        style={styles.input}
                        value={form.username}
                        onChangeText={(t) =>
                          setForm((s) => ({ ...s, username: t }))
                        }
                        autoCapitalize="none"
                      />
                    </View>
                    <View style={styles.formGroup}>
                      <Text style={styles.inputLabel}>Email</Text>
                      <TextInput
                        style={styles.input}
                        value={form.email}
                        onChangeText={(t) =>
                          setForm((s) => ({ ...s, email: t }))
                        }
                        keyboardType="email-address"
                        autoCapitalize="none"
                      />
                    </View>
                  </View>
                  <View
                    style={[
                      styles.formRow,
                      isSmall && { flexDirection: "column" },
                    ]}
                  >
                    <View style={styles.formGroup}>
                      <Text style={styles.inputLabel}>Prénom</Text>
                      <TextInput
                        style={styles.input}
                        value={form.first_name}
                        onChangeText={(t) =>
                          setForm((s) => ({ ...s, first_name: t }))
                        }
                      />
                    </View>
                    <View style={styles.formGroup}>
                      <Text style={styles.inputLabel}>Nom</Text>
                      <TextInput
                        style={styles.input}
                        value={form.last_name}
                        onChangeText={(t) =>
                          setForm((s) => ({ ...s, last_name: t }))
                        }
                      />
                    </View>
                  </View>
                  <View
                    style={[
                      styles.buttonsRow,
                      { flexDirection: "column-reverse" },
                    ]}
                  >
                    <OutlineButton
                      title="Annuler"
                      onPress={resetForm}
                      block
                    />
                    <PrimaryButton
                      title={
                        saving
                          ? "Enregistrement..."
                          : "Enregistrer les modifications"
                      }
                      onPress={handleSave}
                      disabled={saving}
                      block
                    />
                  </View>
                  {error ? <Text style={styles.errorMsg}>{error}</Text> : null}
                  {message ? (
                    <Text style={styles.successMsg}>{message}</Text>
                  ) : null}
                </View>
              </View>

              <View style={[styles.section]}>
                <Text style={styles.sectionTitle}>Actions rapides</Text>
                <PrimaryButton
                  title="Gérer mes connexions OAuth"
                  onPress={() => setActiveTab("connections")}
                  block
                />
                <View style={{ height: 8 }} />
                <OutlineButton
                  title="Déconnexion"
                  onPress={confirmLogout}
                  danger
                  block
                />
              </View>
            </View>
          </ScrollView>
        ) : (
          <View style={{ flex: 1 }}>
            <ConnectionsScreen embedded />
          </View>
        )}
      </View>
    </SafeAreaView>
  );
};

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: "#ffffff" },
  container: { flex: 1, padding: 16 },
  title: {
    fontSize: 28,
    fontWeight: "900",
    color: "#0f172a",
    textAlign: "center",
    marginBottom: 12,
  },
  tabs: {
    flexDirection: "row",
    justifyContent: "center",
    gap: 20,
    marginBottom: 12,
  },
  tab: {
    fontWeight: "800",
    color: "#415874",
    paddingBottom: 6,
    borderBottomWidth: 3,
    borderBottomColor: "transparent",
  },
  tabActive: { color: "#0f172a", borderBottomColor: "#3b82f6" },
  profileCard: {
    backgroundColor: "#fff",
    borderWidth: 1,
    borderColor: "#e5e7eb",
    borderRadius: 16,
    overflow: "hidden",
  },
  profileHeader: {
    flexDirection: "row",
    alignItems: "center",
    gap: 16,
    padding: 20,
    borderBottomWidth: 1,
    borderBottomColor: "#e5e7eb",
  },
  avatarLarge: {
    width: 72,
    height: 72,
    borderRadius: 999,
    backgroundColor: "rgba(255,255,255,0.9)",
    alignItems: "center",
    justifyContent: "center",
  },
  avatarText: { fontSize: 28, fontWeight: "900", color: "#2563eb" },
  headerName: { color: "#fff", fontWeight: "900", fontSize: 24 },
  headerEmail: { color: "rgba(255,255,255,0.95)", marginTop: 4 },
  singleLine: { flexShrink: 1 },
  section: { padding: 16, borderBottomWidth: 1, borderBottomColor: "#e5e7eb" },
  sectionTitle: { fontWeight: "800", color: "#0f172a", marginBottom: 12 },
  infoGrid: { flexDirection: "row", flexWrap: "wrap", gap: 12 },
  infoItem: { width: "48%" },
  label: {
    fontSize: 12,
    fontWeight: "800",
    color: "#64748b",
    textTransform: "uppercase",
  },
  value: { color: "#0f172a", marginTop: 4, fontWeight: "600" },
  formRow: { flexDirection: "row", gap: 12 },
  buttonsRow: { flexDirection: "row", gap: 12 },
  formGroup: { flex: 1 },
  inputLabel: {
    fontSize: 13,
    fontWeight: "700",
    color: "#0f172a",
    marginBottom: 6,
  },
  input: {
    borderWidth: 1,
    borderColor: "#e5e7eb",
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    backgroundColor: "#fff",
  },
  errorMsg: { color: "#dc2626", marginTop: 8 },
  successMsg: { color: "#16a34a", marginTop: 8 },
  dangerZone: { backgroundColor: "#fff5f5" },
  dangerDesc: { color: "#64748b", marginBottom: 8 },
});

export default ProfileScreen;
