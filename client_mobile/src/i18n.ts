export type Localized = { display_name?: string; description?: string }

// Libellés d'actions (optionnel). Laisser vide si non nécessaire.
const actionLocales: Record<string, Localized> = {
  // Reddit
  'New Post in Subreddit': { display_name: 'Nouveau post dans un subreddit', description: "Déclenche lorsqu’un nouveau post est créé dans un subreddit" },
  'New Comment': { display_name: 'Nouveau commentaire', description: 'Déclenche lorsqu’un nouveau commentaire est publié' },
  'Upvotes Threshold Reached': { display_name: "Seuil d’upvotes atteint", description: "Déclenche lorsqu’un de vos posts atteint un nombre d’upvotes défini" },
  'New Private Message': { display_name: 'Nouveau message privé', description: 'Déclenche lorsque vous recevez un nouveau message privé' },
  // Todoist
  'Task Created': { display_name: 'Tâche créée', description: 'Déclenche lorsqu’une nouvelle tâche est créée' },
  'Task Due Soon': { display_name: 'Tâche bientôt échue', description: 'Déclenche lorsqu’une tâche arrive à échéance (< 24h)' },
  'Task Overdue': { display_name: 'Tâche en retard', description: 'Déclenche lorsqu’une tâche est en retard' },
  'Project Created': { display_name: 'Projet créé', description: 'Déclenche lorsqu’un nouveau projet est créé' },
  // Dribbble
  'New Shot Published': { display_name: 'Nouveau shot publié', description: 'Déclenche lorsqu’un nouveau shot est publié' },
  'Shot Reaches Likes Threshold': { display_name: 'Seuil de likes atteint', description: 'Un shot atteint un seuil de likes défini' },
  'Shot Reaches Views Threshold': { display_name: 'Seuil de vues atteint', description: 'Un shot atteint un seuil de vues défini' },
  'New Follower Detected': { display_name: 'Nouveau follower détecté', description: 'Déclenche lorsque vous gagnez un nouvel abonné' },
  'Follower Count Threshold': { display_name: 'Seuil de followers atteint', description: 'Le nombre d’abonnés atteint un seuil défini' },
  // Outlook (actions)
  'Email from User': { display_name: "E-mail d’un utilisateur", description: "Déclenche lors de la réception d’un e-mail d’un expéditeur spécifique" },
  'Email with Subject': { display_name: "E-mail avec sujet", description: "Déclenche lorsque le sujet d’un e-mail contient des mots" },
  'Email with Attachment': { display_name: "E-mail avec pièce jointe", description: "Déclenche lors de la réception d’un e-mail avec pièce jointe" },
  'New Contact Added': { display_name: 'Nouveau contact ajouté', description: 'Déclenche lorsqu’un nouveau contact est ajouté dans Outlook' },
  // Twitch
  'New Follower': { display_name: 'Nouvel abonné', description: 'Déclenché lorsque vous obtenez un nouvel abonné' },
  'Stream Goes Online': { display_name: 'Stream en ligne', description: 'Déclenché lorsque votre stream passe en ligne' },
  'Stream Goes Offline': { display_name: 'Stream hors ligne', description: 'Déclenché lorsque votre stream passe hors ligne' },
  // Trello
  'Card created on board': { display_name: 'Carte créée sur un tableau', description: 'Déclenche lorsqu’une nouvelle carte est créée sur un tableau' },
  // Spotify
  'Track Started': { display_name: 'Titre démarré', description: 'Déclenche lorsqu’un nouveau titre commence' },
  'Playback Paused': { display_name: 'Lecture mise en pause', description: 'Déclenche lorsque la lecture est mise en pause' },
  'Playlist Updated': { display_name: 'Playlist mise à jour', description: 'Déclenche lorsqu’une playlist est mise à jour' },
  'Track Liked': { display_name: 'Titre ajouté à la bibliothèque', description: 'Déclenche lorsqu’un titre est enregistré dans votre bibliothèque' },
  // Notion
  'Page Updated': { display_name: 'Page mise à jour', description: 'Déclenche lorsqu’une page est modifiée' },
  // GitLab
  'Issue assigned to me': { display_name: "Issue qui m’est attribuée", description: "Déclenche lorsqu’une nouvelle issue vous est attribuée" },
  // Dropbox
  'New File Uploaded': { display_name: 'Nouveau fichier téléversé', description: 'Déclenche lorsqu’un nouveau fichier est téléversé dans un dossier' },
  // Google Calendar
  'New Event': { display_name: 'Nouvel événement', description: 'Déclenche lorsqu’un nouvel événement est créé' },
  'Event Reminder': { display_name: 'Rappel d’événement', description: 'Déclenche peu avant le début d’un événement' },
  // Google Drive
  'New File': { display_name: 'Nouveau fichier', description: 'Déclenche lorsqu’un nouveau fichier est ajouté à Google Drive' },
  'File Shared': { display_name: 'Fichier partagé', description: 'Déclenche lorsqu’un fichier est partagé' },
  'File Modified': { display_name: 'Fichier modifié', description: 'Déclenche lorsqu’un fichier est modifié' },
  'File Deleted': { display_name: 'Fichier supprimé', description: 'Déclenche lorsqu’un fichier est supprimé' },
  // Google Sheets
  'Cell Change': { display_name: 'Cellule modifiée', description: 'Déclenche lorsqu’une cellule change de valeur' },
  'New Row': { display_name: 'Nouvelle ligne', description: 'Déclenche lorsqu’une nouvelle ligne est ajoutée' },
  'Row Deleted': { display_name: 'Ligne supprimée', description: 'Déclenche lorsqu’une ligne est supprimée' },
  'Sheet Created': { display_name: 'Feuille créée', description: 'Déclenche lorsqu’une nouvelle feuille est créée' },
  
  'Document Change': { display_name: 'Document modifié', description: 'Déclenche lorsqu’un document est modifié' },
  // Google Tasks
  'Task Completed': { display_name: 'Tâche terminée', description: 'Déclenche lorsqu’une tâche est marquée comme terminée' },
  // Weather
  'Temperature Threshold': { display_name: 'Seuil de température', description: 'Déclenche lorsque la température dépasse un seuil' },
  'Humidity Threshold': { display_name: 'Seuil d’humidité', description: 'Déclenche lorsque l’humidité dépasse un seuil' },
  // Gmail
  'New Gmail Message': { display_name: 'Nouveau message Gmail', description: 'Déclenche lorsqu’un nouveau message est reçu' },
  // Timer
  'Daily Trigger': { display_name: 'Déclencheur quotidien', description: 'Se déclenche chaque jour à une heure définie' },
  'Weekly Trigger': { display_name: 'Déclencheur hebdomadaire', description: 'Se déclenche chaque semaine un jour défini' },
  'Monthly Trigger': { display_name: 'Déclencheur mensuel', description: 'Se déclenche chaque mois à une date définie' },
  // GitHub
  'New Issue': { display_name: 'Nouvelle issue', description: 'Déclenche lorsqu’une nouvelle issue est créée' },
  'New Pull Request': { display_name: 'Nouvelle pull request', description: 'Déclenche lorsqu’une pull request est ouverte' },
  'New Star': { display_name: 'Nouvelle étoile', description: 'Déclenche lorsqu’un dépôt reçoit une étoile' },
  'New Commit': { display_name: 'Nouveau commit', description: 'Déclenche lorsqu’un commit est poussé' },
  // Discord
  'New Message in Channel': { display_name: 'Nouveau message dans un salon', description: 'Déclenche lorsqu’un nouveau message est publié dans un salon' },
  'Bot Mentioned': { display_name: 'Bot mentionné', description: 'Déclenche lorsqu’on mentionne le bot dans un salon' },
  'Joined New Server': { display_name: 'Nouveau serveur rejoint', description: 'Déclenche lorsque vous rejoignez un nouveau serveur' },
}

const serviceLocales: Record<string, Localized> = {
  weather: { display_name: 'Météo', description: 'Obtenir les informations météorologiques' },
  timer: { display_name: 'Minuteur', description: 'Déclencher des actions à intervalles' },
  outlook: { display_name: 'Outlook', description: 'Messagerie et calendrier Microsoft Outlook' },
  discord: { display_name: 'Discord', description: 'Envoyer et recevoir des messages automatiquement' },
  github: { display_name: 'GitHub', description: 'Gérer vos dépôts et issues automatiquement' },
  spotify: { display_name: 'Spotify', description: 'Contrôler la musique et gérer vos playlists' },
  gmail: { display_name: 'Gmail', description: 'Envoyer et recevoir des emails automatiquement' },
  dropbox: { display_name: 'Dropbox', description: 'Service de stockage de fichiers Dropbox' },
  dribbble: { display_name: 'Dribbble', description: 'Plateforme de portfolio design et communauté Dribbble' },
  trello: { display_name: 'Trello', description: 'Connecter vos tableaux, listes et cartes' },
  gitlab: { display_name: 'GitLab', description: 'Dépôts GitLab, issues et merge requests' },
  linkedin: { display_name: 'LinkedIn', description: 'Partager et gérer vos publications professionnelles' },
  twitch: { display_name: 'Twitch', description: 'Automatisez vos streams et interactions Twitch' },
  reddit: { display_name: 'Reddit', description: 'Plateforme sociale Reddit et communautés' },
  notion: { display_name: 'Notion', description: 'Notion espace de travail et bases de données' },
  todoist: { display_name: 'Todoist', description: 'Gestionnaire de tâches et productivité' },
  google_calendar: { display_name: 'Google Calendar', description: 'Calendrier Google' },
  google_drive: { display_name: 'Google Drive', description: 'Stockage de fichiers Google Drive' },
  google_sheets: { display_name: 'Google Sheets', description: 'Feuilles de calcul Google' },
  google_tasks: { display_name: 'Google Tasks', description: 'Tâches Google' },
  x: { display_name: 'X (Twitter)', description: 'Intéragir avec vos tweets et mentions' },
  // Trello
  'Card created on board': { display_name: 'Carte créée sur un tableau', description: 'Déclenche lorsqu’une nouvelle carte est créée sur un tableau' },
  // Twitch
  'New Follower': { display_name: 'Nouvel abonné', description: 'Déclenché lorsque vous obtenez un nouvel abonné' },
  'Stream Goes Online': { display_name: 'Stream en ligne', description: 'Déclenché lorsque votre stream passe en ligne' },
  'Stream Goes Offline': { display_name: 'Stream hors ligne', description: 'Déclenché lorsque votre stream passe hors ligne' },
  // GitLab
  'Issue assigned to me': { display_name: "Issue qui m’est attribuée", description: "Déclenche lorsqu’une nouvelle issue vous est attribuée" },
  'Email from User': { display_name: "E-mail d'un utilisateur", description: 'Réception d’un message d’un utilisateur spécifique' },
  'Email with Subject': { display_name: 'E-mail avec sujet', description: 'Réception d’un e-mail dont le titre contient des mots' },
  'Email with Attachment': { display_name: 'E-mail avec pièce jointe', description: 'Réception d’un e-mail avec pièce jointe' },
  'New Gmail Message': { display_name: 'Nouveau message Gmail', description: 'Un nouveau message est reçu dans Gmail' },
  'New Message in Channel': { display_name: 'Nouveau message dans un canal', description: 'Déclenché lorsqu’un nouveau message est posté (bot requis)' },
  'Bot Mentioned': { display_name: 'Bot mentionné', description: 'Déclenché lorsque le bot est mentionné (bot requis)' },
  'Joined New Server': { display_name: 'Nouveau serveur rejoint', description: 'Déclenché quand vous rejoignez un nouveau serveur' },
  // Notion
  'Page Updated': { display_name: 'Page modifiée', description: "Déclenchement lorsqu'une page est modifiée" },
  // LinkedIn
  // Google Calendar
  'New Event': { display_name: 'Nouvel événement', description: 'Un nouvel événement est créé dans le calendrier' },
  'Event Reminder': { display_name: "Rappel d'événement", description: "Un événement commence bientôt (dans 1 heure)" },
  // Google Drive / Dropbox (actions)
  'New File': { display_name: 'Nouveau fichier', description: 'Un nouveau fichier est détecté' },
  'File Shared': { display_name: 'Fichier partagé', description: 'Un fichier a été partagé avec des utilisateurs' },
  'File Modified': { display_name: 'Fichier modifié', description: 'Un fichier a été modifié' },
  'File Deleted': { display_name: 'Fichier supprimé', description: 'Un fichier a été supprimé' },
  // Google Sheets (actions)
  'Cell Change': { display_name: 'Cellule modifiée', description: 'La valeur d’une cellule a changé' },
  'New Row': { display_name: 'Nouvelle ligne', description: 'Une nouvelle ligne est ajoutée au tableau' },
  'Row Deleted': { display_name: 'Ligne supprimée', description: 'Une ligne a été supprimée du tableau' },
  'Sheet Created': { display_name: 'Feuille créée', description: 'Une nouvelle feuille a été créée' },
  
  'Document Change': { display_name: 'Document modifié', description: 'Un document a été modifié' },
  // GitHub (actions)
  'New Issue': { display_name: 'Nouvelle issue', description: 'Une nouvelle issue est créée sur un dépôt' },
  'New Pull Request': { display_name: 'Nouvelle pull request', description: 'Une nouvelle pull request est ouverte sur un dépôt' },
  'New Star': { display_name: 'Nouvelle étoile', description: 'Le dépôt reçoit une nouvelle étoile' },
  'New Commit': { display_name: 'Nouveau commit', description: 'Un nouveau commit est poussé sur une branche' },
  // Dropbox (actions)
  'New File Uploaded': { display_name: 'Nouveau fichier téléversé', description: 'Déclenché lorsqu’un fichier est téléversé dans un dossier' },
  // Google Tasks (actions)
  'Task Created': { display_name: 'Tâche créée', description: 'Une nouvelle tâche est créée' },
  'Task Completed': { display_name: 'Tâche terminée', description: 'Une tâche est marquée comme terminée' },
  'Task Due Soon': { display_name: 'Tâche à échéance proche', description: 'Une tâche arrive à échéance dans 24h' },
  // Weather (actions)
  'Temperature Threshold': { display_name: 'Seuil de température', description: 'Déclenché quand la température dépasse un seuil' },
  'Weather Condition': { display_name: 'Condition météo', description: 'Déclenché par une condition météo (pluie, neige, etc.)' },
  'Humidity Threshold': { display_name: "Seuil d'humidité", description: "Déclenché quand l'humidité dépasse un seuil" },
  // Spotify (actions)
  'Track Started': { display_name: "Lecture d'un morceau", description: 'Un nouveau morceau démarre' },
  'Playback Paused': { display_name: 'Lecture en pause', description: 'La lecture est mise en pause' },
  'Playlist Updated': { display_name: 'Playlist mise à jour', description: 'Une playlist a été modifiée' },
  'Track Liked': { display_name: 'Morceau ajouté à la bibliothèque', description: 'Un morceau est enregistré dans Votre bibliothèque' },
  // Timer (actions)
  'Daily Trigger': { display_name: 'Déclencheur quotidien', description: 'Tous les jours à une heure précise' },
  'Weekly Trigger': { display_name: 'Déclencheur hebdomadaire', description: 'Chaque semaine un jour précis' },
  'Monthly Trigger': { display_name: 'Déclencheur mensuel', description: 'Chaque mois à une date précise' },
  // X (Twitter)
  'New Mention': { display_name: 'Nouvelle mention', description: 'Déclenche lorsque votre compte est mentionné' },
  // Variante parfois renvoyée avec une casse différente
  'New mention': { display_name: 'Nouvelle mention', description: 'Déclenche lorsque votre compte est mentionné' },
  // Notion
  'New Page in Database': { display_name: 'New Page in Database', description: 'Triggers when a new page is created in a database' },
}

const reactionLocales: Record<string, Localized> = {
  // Trello
  'Create card': { display_name: 'Créer une carte', description: 'Créer une carte Trello sur un tableau' },
  'Add comment to card': { display_name: 'Ajouter un commentaire à une carte', description: 'Ajouter un commentaire à une carte Trello existante' },
  // Twitch
  'Send Chat Message': { display_name: 'Envoyer un message dans le chat', description: 'Envoyer un message dans le chat Twitch' },
  'Update Stream Title': { display_name: 'Mettre à jour le titre du stream', description: 'Mettre à jour le titre de votre stream' },
  'Create Clip': { display_name: 'Créer un clip', description: 'Créer un clip à partir de votre stream en cours' },
  // GitLab
  'Create issue': { display_name: 'Créer une issue', description: 'Créer une nouvelle issue dans un projet' },
  'Comment on issue': { display_name: 'Commenter une issue', description: 'Ajouter un commentaire sur une issue existante' },
  // Reddit
  'Submit Post': { display_name: 'Publier un post', description: 'Créer un nouveau post dans un subreddit' },
  'Submit Comment': { display_name: 'Commenter un post', description: 'Ajouter un commentaire sur un post spécifique' },
  'Upvote Post': { display_name: 'Upvoter un post', description: 'Upvoter un post spécifique' },
  'Send Private Message': { display_name: 'Envoyer un message privé', description: 'Envoyer un message privé à un utilisateur Reddit' },
  // Minuteur (Timer)
  'Send Notification': { display_name: 'Envoyer une notification', description: "Envoyer une notification à l'utilisateur" },
  'Log Event': { display_name: 'Enregistrer un événement', description: "Enregistrer un événement dans le système" },
  'Send Outlook Email': { display_name: 'Envoyer un e-mail Outlook', description: 'Envoyer un e-mail via Outlook' },
  'Create Calendar Event': { display_name: 'Créer un événement de calendrier', description: 'Créer un événement dans le calendrier Outlook' },
  'Send Gmail': { display_name: 'Envoyer un e-mail Gmail', description: 'Envoyer un e-mail via Gmail' },
  'Send Message to Channel': { display_name: 'Envoyer un message dans un canal', description: 'Envoyer un message via le bot Discord (bot requis)' },
  // GitHub (reactions)
  'Create Issue': { display_name: 'Créer une issue', description: 'Créer une issue sur un dépôt' },
  'Comment on Issue': { display_name: 'Commenter une issue', description: 'Ajouter un commentaire à une issue' },
  'Create Pull Request': { display_name: 'Créer une pull request', description: 'Créer une pull request sur un dépôt' },
  'Add Label to Issue': { display_name: 'Ajouter une étiquette à une issue', description: 'Ajouter une étiquette à une issue existante' },
  // Dropbox (reactions)
  'Create Folder': { display_name: 'Créer un dossier', description: 'Créer un nouveau dossier' },
  // Todoist
  'Create Project': { display_name: 'Créer un projet', description: 'Créer un nouveau projet' },
  'Add Comment': { display_name: 'Ajouter un commentaire', description: 'Ajouter un commentaire à une tâche' },
  // Google Calendar
  'Create Event': { display_name: 'Créer un événement', description: 'Créer un nouvel événement de calendrier' },
  // Google Drive / Dropbox
  'Upload File': { display_name: 'Téléverser un fichier', description: 'Téléverser un fichier' },
  'Share File': { display_name: 'Partager un fichier', description: 'Partager un fichier' },
  'Delete File': { display_name: 'Supprimer un fichier', description: 'Supprimer un fichier' },
  'Move File': { display_name: 'Déplacer un fichier', description: 'Déplacer un fichier' },
  'Rename File': { display_name: 'Renommer un fichier', description: 'Renommer un fichier' },
  // Google Sheets
  'Update Cell': { display_name: 'Mettre à jour une cellule', description: 'Mettre à jour la valeur d’une cellule' },
  'Append Row': { display_name: 'Ajouter une ligne', description: 'Ajouter une ligne au tableau' },
  'Create Sheet': { display_name: 'Créer une feuille', description: 'Créer une nouvelle feuille' },
  'Delete Row': { display_name: 'Supprimer une ligne', description: 'Supprimer une ligne' },
  'Clear Range': { display_name: 'Effacer une plage', description: 'Effacer une plage de cellules' },
// 
  'Create Document': { display_name: 'Créer un document', description: 'Créer un Google Doc' },
  'Insert Text': { display_name: 'Insérer du texte', description: 'Insérer du texte dans un document' },
  'Update Title': { display_name: 'Mettre à jour le titre', description: 'Changer le titre du document' },
  // Google Tasks
  'Create Task': { display_name: 'Créer une tâche', description: 'Créer une tâche dans Google Tasks' },
  'Complete Task': { display_name: 'Terminer une tâche', description: 'Marquer une tâche comme terminée' },
  'Update Task': { display_name: 'Mettre à jour une tâche', description: 'Mettre à jour une tâche existante' },
  'Delete Task': { display_name: 'Supprimer une tâche', description: 'Supprimer une tâche' },
  // Weather
  'Send Weather Alert': { display_name: 'Envoyer une alerte météo', description: 'Envoyer une alerte météo avec les conditions actuelles' },
  'Get Weather Info': { display_name: 'Obtenir les infos météo', description: 'Récupérer la météo actuelle pour une ville' },
  // Spotify
  'Play Track': { display_name: 'Lire un morceau', description: 'Lire un morceau spécifique' },
  'Add to Playlist': { display_name: 'Ajouter à une playlist', description: 'Ajouter un morceau à une playlist' },
  'Skip Track': { display_name: 'Passer au morceau suivant', description: 'Passer au morceau suivant' },
  'Set Volume': { display_name: 'Régler le volume', description: 'Régler le volume de lecture' },
  'Play Playlist': { display_name: 'Lire une playlist', description: 'Lire une playlist' },
  'Follow Artist': { display_name: 'Suivre un artiste', description: 'Suivre un artiste' },
  // X (Twitter)
  'Post Tweet': { display_name: 'Publier un tweet', description: 'Publier un nouveau tweet' },
  // LinkedIn reactions
  'Share a Post': { display_name: 'Partager un post', description: 'Partager un post sur votre profil LinkedIn' },
  // Notion
  'Append Paragraph': { display_name: 'Ajouter un paragraphe', description: 'Ajouter un bloc paragraphe à une page' },
  'Append Heading': { display_name: 'Ajouter un en‑tête', description: 'Ajouter un bloc titre (niveau 2) à une page' },
  'Set Page Title': { display_name: 'Renommer la page', description: "Mettre à jour le titre d'une page" },
  'Create Page': { display_name: 'Créer une page', description: 'Créer une nouvelle page dans une base de données' },
}

export function localizeActions<T extends { display_name: string; description: string }>(list: T[]): T[] {
  return list.map((a) => {
    const raw = a.display_name || ''
    const keyTrim = raw.trim()
    const keyLower = raw.toLowerCase()
    const keyLowerTrim = keyLower.trim()
    const loc = actionLocales[raw] || actionLocales[keyTrim] || actionLocales[keyLower] || actionLocales[keyLowerTrim]
    if (!loc) return a
    return { ...a, display_name: loc.display_name ?? a.display_name, description: loc.description ?? a.description }
  })
}

export function localizeReactions<T extends { display_name: string; description: string }>(list: T[]): T[] {
  return list.map((r) => {
    const raw = r.display_name || ''
    const keyTrim = raw.trim()
    const keyLower = raw.toLowerCase()
    const keyLowerTrim = keyLower.trim()
    const loc = reactionLocales[raw] || reactionLocales[keyTrim] || reactionLocales[keyLower] || reactionLocales[keyLowerTrim]
    if (!loc) return r
    return { ...r, display_name: loc.display_name ?? r.display_name, description: loc.description ?? r.description }
  })
}

export function localizeServices<T extends { name: string; display_name: string; description: string }>(list: T[]): T[] {
  return list.map((s) => {
    const loc = serviceLocales[s.name]
    if (!loc) return s
    return { ...s, display_name: loc.display_name ?? s.display_name, description: loc.description ?? s.description }
  })
}
