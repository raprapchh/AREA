import React, { useMemo, useState } from "react";
import { View, Text, StyleSheet, Image, ImageSourcePropType } from "react-native";
import { type Service, getAssetsBaseUrl } from "../../services/api";
import OutlineButton from './OutlineButton'
import PrimaryButton from './PrimaryButton'


type Props = {
  service: Service;
  onSubscribe: (service: Service) => void;
  onUnsubscribe?: (service: Service) => void;
  isConnected?: boolean;
  canDisconnect?: boolean;
  hideCtas?: boolean;
};

const serviceLogos: Record<string, string> = {
  github: "https://cdn-icons-png.flaticon.com/512/25/25231.png",
  discord: "https://cdn-icons-png.flaticon.com/512/2111/2111370.png",
  google: "https://cdn-icons-png.flaticon.com/512/281/281764.png",
  gmail: "https://cdn-icons-png.flaticon.com/512/281/281769.png",
  timer: "https://cdn-icons-png.flaticon.com/512/2088/2088617.png",
  google_calendar: "https://cdn-icons-png.flaticon.com/512/2875/2875404.png",
  google_drive: "https://cdn-icons-png.flaticon.com/512/2991/2991148.png",
  google_sheets: "https://cdn-icons-png.flaticon.com/512/2991/2991143.png",
  
  google_tasks: "https://cdn-icons-png.flaticon.com/512/3179/3179068.png",
  weather: "https://cdn-icons-png.flaticon.com/512/1163/1163661.png",
  outlook: "https://cdn-icons-png.flaticon.com/512/732/732223.png",
  x: "https://cdn-icons-png.flaticon.com/512/5969/5969020.png",
};

export default function ServiceCard({ service, onSubscribe, onUnsubscribe, isConnected, canDisconnect, hideCtas }: Props) {
  const mapIconName = (name: string): string => {
    const lower = (name || '').toLowerCase()
    if (lower === 'microsoft' || lower === 'office' || lower === 'ms_outlook') return 'outlook'
    const normalized = lower.replace(/[\s-]+/g, '_')
    if (normalized === 'google_task') return 'google_tasks'
    return normalized
  }

  const localIconMap: Record<string, ImageSourcePropType> = {
    discord: require('../../../assets/images/discord.png'),
    github: require('../../../assets/images/github.png'),
    google: require('../../../assets/images/google.png'),
    gmail: require('../../../assets/images/gmail.png'),
    spotify: require('../../../assets/images/spotify.png'),
    google_calendar: require('../../../assets/images/google_calendar.png'),
    
    google_drive: require('../../../assets/images/google_drive.png'),
    google_sheets: require('../../../assets/images/google_sheets.png'),
    google_tasks: require('../../../assets/images/google_task.png'),
    outlook: require('../../../assets/images/outlook.png'),
    timer: require('../../../assets/images/timer.png'),
    weather: require('../../../assets/images/weather.png'),
    dropbox: require('../../../assets/images/dropbox.png'),
    todoist: require('../../../assets/images/todoist.png'),
  }

  const resolveIcon = (): string | undefined => {
    const base = getAssetsBaseUrl()
    const url = (service as any).icon_url as string | undefined
    if (url && /^https?:\/\//i.test(url)) return url
    if (url) return `${base}${url.startsWith("/") ? "" : "/"}${url}`
    return `${base}/icons/${service.name}.png`
  }

  const [iconUri, setIconUri] = useState<string | undefined>(resolveIcon())
  const localFallback = useMemo(() => `${getAssetsBaseUrl()}/icons/${service.name}.png`, [service.name])
  const cdnFallback = useMemo(() => serviceLogos[service.name], [service.name])
  const localSrc = useMemo(() => localIconMap[mapIconName(service.name)], [service.name])
  return (
    <View style={styles.card}>
      {localSrc ? (
        <Image source={localSrc} style={styles.logo} resizeMode="contain" />
      ) : iconUri ? (
        <Image
          source={{ uri: iconUri }}
          style={styles.logo}
          resizeMode="contain"
          onError={() => {
            if (iconUri !== localFallback) { setIconUri(localFallback); return }
            if (iconUri !== cdnFallback) { setIconUri(cdnFallback); return }
            setIconUri(undefined)
          }}
        />
      ) : null}

      <Text style={styles.cardTitle} numberOfLines={1}>{service.display_name}</Text>
      <Text style={styles.cardDescription}>{service.description}</Text>

      {!hideCtas && (
        isConnected ? (
          <OutlineButton
            title="Déconnecter"
            onPress={() => onUnsubscribe && onUnsubscribe(service)}
            danger
            block
          />
        ) : (
          <PrimaryButton title="Connecter" onPress={() => onSubscribe(service)} block />
        )
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    flex: 0,
    width: '48%',
    backgroundColor: "#fff",
    borderRadius: 10,
    padding: 8,
    marginBottom: 8,
    marginHorizontal: 0,
    alignItems: "center",
    justifyContent: 'flex-start',
    shadowColor: "#000",
    shadowOpacity: 0.05,
    shadowRadius: 5,
    elevation: 2,
    minHeight: 150,
  },
  logo: {
    width: 40,
    height: 40,
    marginBottom: 6,
  },
  cardTitle: {
    fontSize: 14,
    fontWeight: "bold",
    marginBottom: 6,
    textAlign: "center",
  },
  cardDescription: {
    color: "#6b7280",
    marginBottom: 6,
    textAlign: "center",
    fontSize: 12,
  },
  
});
