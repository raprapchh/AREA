import { DarkTheme, DefaultTheme, ThemeProvider } from '@react-navigation/native';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useColorScheme } from '@/hooks/use-color-scheme';

export default function RootLayout() {
  const colorScheme = useColorScheme();

  return (
    <ThemeProvider value={colorScheme === 'dark' ? DarkTheme : DefaultTheme}>
        <Stack>
          <Stack.Screen name="index" options={{ headerShown: false }} />
          <Stack.Screen name="auth" options={{ title: 'Authentification', headerShown: false }} />
          <Stack.Screen name="applets" options={{ title: 'Applets' }} />
          <Stack.Screen name="services" options={{ title: 'Services' }} />
        </Stack>
      <StatusBar style="auto" />
    </ThemeProvider>
  );
}
