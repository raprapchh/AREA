import React from "react";
import { View, Text, StyleSheet, TouchableOpacity } from "react-native";
import { LinearGradient } from "expo-linear-gradient";

type Props = {
  title: string;
  description: string;
  onCreate: () => void;
};

export default function AppletCard({ title, description, onCreate }: Props) {
  return (
    <View style={styles.card}>
      <Text style={styles.title}>{title}</Text>
      <Text style={styles.description}>{description}</Text>
      <TouchableOpacity onPress={onCreate}>
        <LinearGradient
          colors={["#3b82f6", "#1d4ed8"]}
          style={styles.button}
        >
          <Text style={styles.buttonText}>+ Créer une AREA</Text>
        </LinearGradient>
      </TouchableOpacity>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: "#f9fafb",
    borderRadius: 12,
    padding: 16,
    marginVertical: 12,
    alignItems: "center",
    gap: 8,
  },
  title: { fontSize: 18, fontWeight: "bold", color: "#0f172a" },
  description: { fontSize: 14, color: "#64748b", textAlign: "center" },
  button: {
    marginTop: 12,
    paddingVertical: 10,
    paddingHorizontal: 16,
    borderRadius: 8,
    alignItems: "center",
  },
  buttonText: { color: "#fff", fontWeight: "700" },
});
