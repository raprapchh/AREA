import React, { useEffect, useMemo, useState } from 'react'
import { View, Text, StyleSheet, TextInput, ScrollView, TouchableOpacity, KeyboardAvoidingView, Platform, Modal } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { useNavigation, useRoute } from '@react-navigation/native'
import { apiService, type Area, type Action, type Reaction } from '../services/api'
import PrimaryButton from '../components/ui/PrimaryButton'
import OutlineButton from '../components/ui/OutlineButton'
import { useToast } from '../toast/ToastContext'

type Param = {
  name: string
  type: 'string' | 'number' | 'textarea' | 'select' | 'datetime'
  description: string
  example?: string | number
  min?: number
  max?: number
  required?: boolean
  options?: Array<{ label: string; value: string | number }>
}

const EditAreaScreen: React.FC = () => {
  const navigation = useNavigation<any>()
  const route = useRoute<any>()
  const toast = useToast()
  const areaParam: Area | undefined = route.params?.area
  const areaIdParam: string | undefined = route.params?.areaId

  const [loading, setLoading] = useState(true)
  const [area, setArea] = useState<Area | null>(areaParam || null)
  const [name, setName] = useState(areaParam?.name || '')
  const [description, setDescription] = useState(areaParam?.description || '')
  const [isActive, setIsActive] = useState<boolean>(!!areaParam?.is_active)

  const [actionParams, setActionParams] = useState<Param[]>([])
  const [reactionParams, setReactionParams] = useState<Param[]>([])
  const [actionValues, setActionValues] = useState<Record<string, any>>({})
  const [reactionValues, setReactionValues] = useState<Record<string, any>>({})
  const [dtPicker, setDtPicker] = useState<{ open: boolean; field?: string; y: number; m: number; d: number; hh: number; mm: number; apply?: (iso: string) => void } | null>(null)

  useEffect(() => {
    const load = async () => {
      setLoading(true)
      try {
        let a: Area = areaParam as Area
        if (!a && areaIdParam) {
          a = await apiService.getArea(areaIdParam)
        }
        setArea(a)
        setName(a.name || '')
        setDescription(a.description || '')
        setIsActive(!!a.is_active)

        // Load param definitions
        const [act, react] = await Promise.all([
          apiService.getActionParams(a.action_id),
          apiService.getReactionParams(a.reaction_id),
        ])
        setActionParams(localizeParamLabels(act.parameters as Param[]))
        setReactionParams(localizeParamLabels(react.parameters as Param[]))

        // Load stored values
        const stored = await apiService.getAreaParams(a.id)
        setActionValues(stored.action_params || {})
        setReactionValues(stored.reaction_params || {})
      } catch (e) {
        toast.error("Impossible de charger l'AREA à modifier")
        navigation.goBack()
      } finally {
        setLoading(false)
      }
    }
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const localizeParamLabels = (params: Param[]): Param[] => {
    const map: Record<string, string> = {
      'Folder path': 'Chemin du dossier',
      'Path': 'Chemin',
      'File name': 'Nom du fichier',
      'File ID': 'ID du fichier',
      'Content': 'Contenu',
      'Post Text': 'Texte du post',
      'Tweet Text': 'Texte du tweet',
      'Page ID': 'ID de page',
      'Title': 'Titre',
      'New Title': 'Nouveau titre',
      'Owner': 'Propriétaire',
      'Repository': 'Dépôt',
      'Issue Number': "Numéro d'issue",
      'Label': 'Étiquette',
      'Body': 'Contenu',
      'Branch': 'Branche',
      'Head Branch': 'Branche source',
      'Base Branch': 'Branche de base',
      'Channel ID': 'ID du salon',
      'Message': 'Message',
      'Board ID': 'ID du tableau',
      'List name (optional)': 'Nom de la liste (optionnel)',
      'Card title': 'Titre de la carte',
      'Card ID': 'ID de la carte',
      'Comment': 'Commentaire',
      'Ignore cards with name starting (optional)': 'Ignorer les cartes commençant par (optionnel)',
      'Project ID or path': 'ID ou chemin du projet',
      'Issue ID': "IID de l'issue",
      'Note': 'Note',
      'Task Content': 'Contenu de la tâche',
      'Task ID': 'ID de la tâche',
      'Project ID': 'ID du projet',
      'Project ID (optional)': 'ID du projet (optionnel)',
      'Due Date': 'Date d’échéance',
      'Priority (1-4)': 'Priorité (1-4)',
      'Labels': 'Étiquettes',
      'Project Name': 'Nom du projet',
      'Color': 'Couleur',
      'Range': 'Plage',
      'Value': 'Valeur',
      'Event Title': "Titre de l’événement",
      'Start Date': 'Date de début',
      'End Date': 'Date de fin',
      'Start Time': 'Heure de début',
      'End Time': 'Heure de fin',
    }
    const placeholderMap: Record<string, string> = {
      'Leave empty for all projects': 'Laisser vide pour tous les projets',
      'Task name': 'Nom de la tâche',
      'Task description': 'Description de la tâche',
      'Project ID (optional)': 'ID du projet (optionnel)',
      'Project name': 'Nom du projet',
      'Color code': 'Code couleur',
      'Task ID': 'ID de la tâche',
      'Enter the message to send in chat': 'Saisissez le message à envoyer dans le chat',
      'Enter the new stream title': 'Saisissez le nouveau titre du stream',
      'username': "Nom d’utilisateur",
      'repository-name': 'Nom du dépôt',
      'Issue title': "Titre de l’issue",
      'Issue description': "Description de l’issue",
      'PR title': 'Titre de la PR',
      'PR description': 'Description de la PR',
      'feature-branch': 'branche-fonctionnelle',
      '[AREA]': '[AREA]',
      '/new-folder': '/nouveau-dossier',
      '/path/file.txt': '/chemin/fichier.txt',
      'note.txt': 'note.txt',
      'Hello': 'Bonjour',
    }
    return (params || []).map((p) => {
      const desc = (p?.description || '') as string
      const repl = map[desc]
      const np: Param = { ...p }
      if (repl) np.description = repl
      const curPh = (np as any).placeholder
      if (typeof curPh === 'string' && placeholderMap[curPh]) {
        ;(np as any).placeholder = placeholderMap[curPh]
      }
      const curEx = (np as any).example
      if (typeof curEx === 'string' && placeholderMap[curEx]) {
        ;(np as any).example = placeholderMap[curEx]
      }
      if ((np as any).options && Array.isArray((np as any).options)) {
        ;(np as any).options = (np as any).options.map((opt: any) => ({
          ...opt,
          label: map[String(opt?.label)] || opt?.label,
        }))
      }
      return np
    })
  }

  const isFilled = (v: any) => {
    if (v === null || v === undefined) return false
    if (typeof v === 'string') return v.trim().length > 0
    return true
  }

  const validateRequiredParams = (params: Param[], values: Record<string, any>, kind: 'Action' | 'Réaction'): boolean => {
    const missing: string[] = []
    for (const p of params) {
      if (p.required && !isFilled(values[p.name])) missing.push(p.description || p.name)
    }
    if (missing.length) {
      toast.error(`Champs requis (${kind}) manquants: ${missing.join(', ')}`)
      return false
    }
    return true
  }

  const renderParamField = (param: Param, values: Record<string, any>, setValues: (v: Record<string, any>) => void) => {
    const value = values[param.name]
    const pad = (n: number) => String(n).padStart(2, '0')
    const normalizeDateTimeInput = (txt: string): string => {
      const s = (txt || '').trim()
      if (!s) return ''
      if (/^\d{4}-\d{2}-\d{2}(?:[ T]\d{2}:\d{2}(?::\d{2})?)?$/.test(s)) {
        return s.replace(' ', 'T')
      }
      let m = s.match(/^(\d{1,2})[\/-](\d{1,2})[\/-](\d{4})(?:[ T](\d{1,2}):(\d{1,2})(?::(\d{1,2}))?)?$/)
      if (m) {
        const d = Math.min(31, Math.max(1, parseInt(m[1], 10)))
        const mo = Math.min(12, Math.max(1, parseInt(m[2], 10)))
        const y = parseInt(m[3], 10)
        const hh = m[4] ? Math.min(23, Math.max(0, parseInt(m[4], 10))) : 0
        const mm = m[5] ? Math.min(59, Math.max(0, parseInt(m[5], 10))) : 0
        const ss = m[6] ? Math.min(59, Math.max(0, parseInt(m[6], 10))) : 0
        const base = `${y}-${pad(mo)}-${pad(d)}T${pad(hh)}:${pad(mm)}`
        return ss ? `${base}:${pad(ss)}` : base
      }
      // mm/dd/yyyy
      m = s.match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})(?:[ T](\d{1,2}):(\d{1,2})(?::(\d{1,2}))?)?$/)
      if (m) {
        const mo = Math.min(12, Math.max(1, parseInt(m[1], 10)))
        const d = Math.min(31, Math.max(1, parseInt(m[2], 10)))
        const y = parseInt(m[3], 10)
        const hh = m[4] ? Math.min(23, Math.max(0, parseInt(m[4], 10))) : 0
        const mm = m[5] ? Math.min(59, Math.max(0, parseInt(m[5], 10))) : 0
        const ss = m[6] ? Math.min(59, Math.max(0, parseInt(m[6], 10))) : 0
        const base = `${y}-${pad(mo)}-${pad(d)}T${pad(hh)}:${pad(mm)}`
        return ss ? `${base}:${pad(ss)}` : base
      }
      return s
    }
    const onChange = (text: string) => {
      let v: any = text
      if (param.type === 'number') {
        v = text.replace(/[^0-9]/g, '')
        if (v !== '') v = Number(v)
      } else if (param.type === 'datetime') {
        v = normalizeDateTimeInput(text)
      }
      const next = { ...values, [param.name]: v }
      setValues(next)
    }
    const isMultiline = param.type === 'textarea'
    return (
      <View key={param.name} style={styles.field}>
        <Text style={styles.label}>{param.description}{param.required ? ' *' : ''}</Text>
        {param.type === 'datetime' ? (
          <TouchableOpacity
            onPress={() => {
              const now = new Date()
              let y = now.getFullYear(), m = now.getMonth() + 1, d = now.getDate(), hh = now.getHours(), mmv = now.getMinutes()
              const cur = String(value || '')
              const m1 = cur.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})/)
              if (m1) { y = parseInt(m1[1],10); m = parseInt(m1[2],10); d = parseInt(m1[3],10); hh = parseInt(m1[4],10); mmv = parseInt(m1[5],10) }
              setDtPicker({
                open: true,
                field: param.name,
                y, m, d, hh, mm: mmv,
                apply: (iso: string) => setValues({ ...values, [param.name]: iso })
              })
            }}
            activeOpacity={0.8}
          >
            <View style={[styles.input, styles.inputSingle, { justifyContent: 'center' }]}>
              <Text style={{ color: value ? '#0f172a' : '#94a3b8' }}>
                {value ? String(value) : 'mm/dd/yyyy,  --:--  --'}
              </Text>
            </View>
          </TouchableOpacity>
        ) : (
          <TextInput
            style={[styles.input, isMultiline ? styles.inputMultiline : styles.inputSingle]}
            value={value === undefined || value === null ? '' : String(value)}
            onChangeText={onChange}
            placeholder={(param as any).placeholder || (param.example ? String(param.example) : '')}
            keyboardType={param.type === 'number' ? 'numeric' : 'default'}
            multiline={isMultiline}
            onEndEditing={(e) => {
              try {
                const svcName = (area as any)?.reaction?.service?.name
                if (String(svcName).toLowerCase() === 'trello' && param.name === 'card_id') {
                  let v = (e.nativeEvent.text || '').trim()
                  const low = v.toLowerCase()
                  if (low.includes('trello.com/')) {
                    const segs = v.replace(/^https?:\/\//i, '').split('/')
                    const idx = segs.findIndex(s => ['c','card','cards'].includes(s.toLowerCase()))
                    if (idx >= 0 && segs[idx+1]) v = segs[idx+1]
                    v = v.split('?')[0].split('#')[0]
                  }
                  setValues({ ...values, [param.name]: v })
                }
              } catch {}
            }}
          />
        )}
      </View>
    )
  }

  const handleSave = async () => {
    if (!area) return
    if (!name.trim()) { toast.error('Le nom est requis'); return }
    if (!validateRequiredParams(actionParams, actionValues, 'Action')) return
    if (!validateRequiredParams(reactionParams, reactionValues, 'Réaction')) return
    try {
      await apiService.updateArea(area.id, { name: name.trim(), description: description || '', is_active: isActive })
      await apiService.updateAreaParams(area.id, {
        action_params: Object.keys(actionValues).length ? actionValues : undefined,
        reaction_params: Object.keys(reactionValues).length ? reactionValues : undefined,
      })
      toast.success('AREA mise à jour')
      navigation.goBack()
    } catch (e) {
      toast.error("Erreur lors de l'enregistrement")
    }
  }

  if (loading) {
    return (
      <SafeAreaView style={styles.safe}>
        <View style={[styles.container, { justifyContent: 'center', alignItems: 'center' }]}>
          <Text style={{ color: '#64748b' }}>Chargement…</Text>
        </View>
      </SafeAreaView>
    )
  }

  return (
    <SafeAreaView style={styles.safe}>
      <KeyboardAvoidingView behavior={Platform.select({ ios: 'padding', android: undefined })} style={{ flex: 1 }}>
        <ScrollView style={styles.container} contentContainerStyle={{ padding: 16, paddingBottom: 40 }}>
          <Text style={styles.title}>Modifier l'AREA</Text>
          <Text style={styles.subtitle}>Ajustez le nom, la description et les paramètres.</Text>

          <View style={styles.card}>
            <Text style={styles.cardTitle}>Détails</Text>
            <View style={styles.field}>
              <Text style={styles.label}>Nom *</Text>
              <TextInput style={[styles.input, styles.inputSingle]} value={name} onChangeText={setName} placeholder="Nom de l'AREA" />
            </View>
            <View style={styles.field}>
              <Text style={styles.label}>Description</Text>
              <TextInput style={[styles.input, styles.inputMultiline]} value={description} onChangeText={setDescription} placeholder="Description (optionnel)" multiline />
            </View>
            <View style={{ flexDirection: 'row', gap: 8, marginTop: 8 }}>
              <OutlineButton title={isActive ? 'Désactiver' : 'Activer'} onPress={() => setIsActive(!isActive)} />
              {isActive ? <Text style={styles.badgeOk}>Actif</Text> : <Text style={styles.badgeKo}>Inactif</Text>}
            </View>
          </View>

          <View style={styles.card}>
            <Text style={styles.cardTitle}>Paramètres de l'Action</Text>
            {actionParams.map(p => renderParamField(p, actionValues, setActionValues))}
          </View>

          <View style={styles.card}>
            <Text style={styles.cardTitle}>Paramètres de la Réaction</Text>
            {reactionParams.map(p => renderParamField(p, reactionValues, setReactionValues))}
          </View>

          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'stretch', marginTop: 10 }}>
            <OutlineButton title="Annuler" onPress={() => navigation.goBack()} style={{ width: '48%' }} size="sm" block />
            <PrimaryButton title="Enregistrer" onPress={handleSave} style={{ width: '48%' }} size="sm" block />
          </View>
        </ScrollView>
        <Modal visible={!!dtPicker?.open} transparent animationType="fade" onRequestClose={() => setDtPicker(null)}>
          <View style={styles.modalBackdrop}>
            <View style={[styles.modalCard, { maxWidth: 360 }] }>
              <Text style={styles.modalTitle}>Sélectionner la date et l’heure</Text>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 8 }}>
                <View style={{ flex: 1, marginRight: 4 }}>
                  <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Jour</Text>
                  <View style={styles.stepRow}>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, d: Math.max(1, p.d - 1) })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                    <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.d ?? 1).padStart(2, '0')}</Text>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, d: Math.min(31, p.d + 1) })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                  </View>
                </View>
                <View style={{ flex: 1, marginHorizontal: 4 }}>
                  <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Mois</Text>
                  <View style={styles.stepRow}>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, m: Math.max(1, p.m - 1) })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                    <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.m ?? 1).padStart(2, '0')}</Text>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, m: Math.min(12, p.m + 1) })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                  </View>
                </View>
                <View style={{ flex: 1, marginLeft: 4 }}>
                  <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Année</Text>
                  <View style={[styles.stepRow, styles.stepRowTight]}>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, y: Math.max(1970, p.y - 1) })} style={[styles.stepBtn, styles.stepBtnSm]}><Text>-</Text></TouchableOpacity>
                    <Text style={[styles.stepVal, styles.stepValTight]} numberOfLines={1}>{dtPicker?.y ?? 2025}</Text>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, y: Math.min(2100, p.y + 1) })} style={[styles.stepBtn, styles.stepBtnSm]}><Text>+</Text></TouchableOpacity>
                  </View>
                </View>
              </View>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 12 }}>
                <View style={{ flex: 1, marginRight: 4 }}>
                  <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Heure</Text>
                  <View style={styles.stepRow}>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, hh: (p.hh + 23) % 24 })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                    <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.hh ?? 0).padStart(2, '0')}</Text>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, hh: (p.hh + 1) % 24 })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                  </View>
                </View>
                <View style={{ flex: 1, marginLeft: 4 }}>
                  <Text style={styles.smallLabel} numberOfLines={1} ellipsizeMode="clip">Minutes</Text>
                  <View style={styles.stepRow}>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, mm: (p.mm + 55) % 60 })} style={styles.stepBtn}><Text>-</Text></TouchableOpacity>
                    <Text style={styles.stepVal} numberOfLines={1}>{String(dtPicker?.mm ?? 0).padStart(2, '0')}</Text>
                    <TouchableOpacity onPress={() => setDtPicker(p => p && { ...p, mm: (p.mm + 5) % 60 })} style={styles.stepBtn}><Text>+</Text></TouchableOpacity>
                  </View>
                </View>
              </View>
              <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: 12 }}>
                <TouchableOpacity onPress={() => {
                  const t = new Date()
                  setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth() + 1, d: t.getDate(), hh: 9, mm: 0 })
                }} style={styles.chip}><Text style={styles.chipText}>Aujourd’hui 09:00</Text></TouchableOpacity>
                <TouchableOpacity onPress={() => {
                  const t = new Date(); t.setDate(t.getDate() + 1)
                  setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth() + 1, d: t.getDate(), hh: 9, mm: 0 })
                }} style={styles.chip}><Text style={styles.chipText}>Demain 09:00</Text></TouchableOpacity>
                <TouchableOpacity onPress={() => {
                  const t = new Date()
                  setDtPicker(p => p && { ...p, y: t.getFullYear(), m: t.getMonth() + 1, d: t.getDate(), hh: t.getHours(), mm: Math.floor(t.getMinutes()/5)*5 })
                }} style={styles.chip}><Text style={styles.chipText}>Maintenant</Text></TouchableOpacity>
              </View>
              <View style={{ flexDirection: 'row', justifyContent: 'flex-end', gap: 8, marginTop: 16 }}>
                <TouchableOpacity style={styles.btnGhost} onPress={() => setDtPicker(null)}><Text style={styles.btnGhostText}>Annuler</Text></TouchableOpacity>
                <TouchableOpacity style={styles.btnPrimary} onPress={() => {
                  if (!dtPicker) return
                  const pad = (n:number)=>String(n).padStart(2,'0')
                  const iso = `${dtPicker.y}-${pad(dtPicker.m)}-${pad(dtPicker.d)}T${pad(dtPicker.hh)}:${pad(dtPicker.mm)}`
                  dtPicker.apply && dtPicker.apply(iso)
                  setDtPicker(null)
                }}><Text style={styles.btnPrimaryText}>Valider</Text></TouchableOpacity>
              </View>
            </View>
          </View>
        </Modal>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: '#fff' },
  container: { flex: 1 },
  title: { fontSize: 28, fontWeight: '900', color: '#0f172a', textAlign: 'center' },
  subtitle: { color: '#64748b', marginTop: 4, marginBottom: 10, textAlign: 'center' },
  card: { backgroundColor: '#ffffff', borderRadius: 12, padding: 14, borderWidth: 1, borderColor: '#e5e7eb', marginTop: 12 },
  cardTitle: { fontWeight: '900', color: '#0f172a', marginBottom: 10, fontSize: 16 },
  field: { marginBottom: 12 },
  label: { fontWeight: '800', color: '#0f172a', marginBottom: 6 },
  input: { borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 10, paddingHorizontal: 12, paddingVertical: 10 },
  inputSingle: { height: 44 },
  inputMultiline: { minHeight: 96, textAlignVertical: 'top' as const },
  badgeOk: { alignSelf: 'center', backgroundColor: '#ecfdf5', color: '#166534', paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, fontWeight: '800' },
  badgeKo: { alignSelf: 'center', backgroundColor: '#fef2f2', color: '#991b1b', paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, fontWeight: '800' },
  modalBackdrop: { flex: 1, backgroundColor: 'rgba(0,0,0,0.35)', alignItems: 'center', justifyContent: 'center', padding: 16 },
  modalCard: { backgroundColor: '#fff', borderRadius: 12, padding: 14, borderWidth: 1, borderColor: '#e5e7eb', width: '100%' },
  modalTitle: { fontSize: 16, fontWeight: '900', color: '#0f172a' },
  smallLabel: { fontSize: 12, color: '#475569', marginBottom: 3, fontWeight: '700', flexShrink: 1 },
  stepRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', borderWidth: 1, borderColor: '#e5e7eb', borderRadius: 8, paddingHorizontal: 3, paddingVertical: 5, backgroundColor: '#fff', flexShrink: 1 },
  stepBtn: { width: 24, height: 24, borderRadius: 6, backgroundColor: '#f1f5f9', alignItems: 'center', justifyContent: 'center' },
  stepVal: { fontWeight: '800', color: '#0f172a', minWidth: 36, textAlign: 'center', flexShrink: 1 },
  stepBtnSm: { width: 20, height: 24 },
  stepValTight: { minWidth: 40, letterSpacing: 0 },
  stepRowTight: { paddingHorizontal: 2 },
  chip: { paddingVertical: 6, paddingHorizontal: 10, backgroundColor: '#eef2ff', borderRadius: 9999, marginRight: 6, marginTop: 6 },
  chipText: { color: '#1e3a8a', fontWeight: '700' },
  btnGhost: { paddingVertical: 10, paddingHorizontal: 14, borderRadius: 10, borderWidth: 1, borderColor: '#e5e7eb', backgroundColor: '#fff' },
  btnGhostText: { color: '#0f172a', fontWeight: '800' },
  btnPrimary: { paddingVertical: 10, paddingHorizontal: 14, borderRadius: 10, backgroundColor: '#3b82f6' },
  btnPrimaryText: { color: '#fff', fontWeight: '800' },
})

export default EditAreaScreen
