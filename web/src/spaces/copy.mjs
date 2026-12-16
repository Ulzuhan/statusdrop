const words = `
newSpace|Crear espacio|Create workspace|Créer un espace|Bereich erstellen
spaceName|Nombre del espacio|Workspace name|Nom de l’espace|Name des Bereichs
rename|Renombrar espacio|Rename workspace|Renommer l’espace|Bereich umbenennen
join|Aceptar invitación|Accept invitation|Accepter l’invitation|Einladung annehmen
invites|Invitaciones|Invitations|Invitations|Einladungen
inviteHint|La invitación aparecerá en el panel de esa cuenta durante 7 días. Usa su correo verificado. Puedes compartir el enlace privado.|Invitations appear in the account dashboard for 7 days. Use its verified email. You can share the private link.|L’invitation apparaîtra dans le tableau de bord pendant 7 jours. Utilisez l’adresse vérifiée du compte. Vous pouvez partager le lien privé.|Die Einladung erscheint 7 Tage im Dashboard. Verwende die bestätigte Adresse des Kontos. Du kannst den privaten Link teilen.
unavailable|Página no disponible|Page unavailable|Page indisponible|Seite nicht verfügbar
loginPanel|Abrir mi panel|Open my dashboard|Ouvrir mon tableau|Mein Dashboard öffnen
denied|Tu cuenta no tiene acceso. Comprueba las invitaciones de tu panel o entra con otra cuenta.|You do not have access. Check the invitations on your dashboard or switch accounts.|Accès refusé. Vérifiez vos invitations dans le tableau de bord ou changez de compte.|Kein Zugriff. Prüfe die Einladungen in deinem Dashboard oder wechsle das Konto.
loginExpired|Vuelve a iniciar sesión para continuar.|Sign in again to continue.|Reconnectez-vous pour continuer.|Bitte melde dich erneut an.
failure|No se pudo completar la operación.|Could not complete this action.|Impossible de terminer cette action.|Die Aktion ist fehlgeschlagen.
conflict|Hubo otro cambio. Actualiza la página antes de guardar.|Another change was made. Reload the page before saving.|Une modification a eu lieu. Rechargez la page avant d’enregistrer.|Es gab Änderungen. Lade die Seite vor dem Speichern neu.
limit|Has alcanzado el límite de este espacio.|Workspace limit reached.|Limite de cet espace atteinte.|Das Limit für diesen Bereich wurde erreicht.
invalidData|Revisa los datos y evita duplicados.|Check for invalid or duplicate values.|Vérifiez les données et les doublons.|Prüfe die Angaben auf Fehler und Duplikate.
retry|Reintentar|Retry|Réessayer|Erneut versuchen
loading|Cargando…|Loading…|Chargement…|Wird geladen…
newIssue|Abrir incidencia|Open incident|Ouvrir un incident|Vorfall melden
note|Añadir actualización|Add update|Ajouter une mise à jour|Aktualisierung hinzufügen
message|Mensaje|Message|Message|Mitteilung
visibleNote|Las incidencias y sus actualizaciones se muestran en las páginas que incluyan este servicio.|Incidents and updates are visible on pages that include this service.|Les incidents et mises à jour sont affichés sur les pages de ce service.|Vorfälle und Updates sind auf den Seiten dieses Dienstes sichtbar.
noChecks|Esperando la primera comprobación|Waiting for the first check|En attente du premier contrôle|Warte auf erste Prüfung
feed|Suscripción RSS|RSS subscription|Abonnement RSS|RSS-Abo
feedCopy|Copia este enlace en tu lector RSS para recibir las incidencias públicas y sus actualizaciones.|Add this link to your RSS reader for public incidents and updates.|Ajoutez ce lien à votre lecteur RSS pour suivre les incidents publics et leurs mises à jour.|Füge den Link deinem RSS-Reader hinzu, um öffentliche Vorfälle und Updates zu erhalten.
accessGone|Retirar acceso|Remove access|Retirer l’accès|Zugriff entziehen
admin|Administración|Administration|Administration|Verwaltung
domainHint|Solo HTTPS en dominios públicos, sin parámetros ni credenciales.|HTTPS on public domains only, without query strings or credentials.|HTTPS sur domaines publics uniquement, sans paramètres ni identifiants.|Nur HTTPS auf öffentlichen Domains ohne Parameter oder Zugangsdaten.
autoIssue|El servicio no responde|Service unavailable|Service indisponible|Dienst nicht erreichbar

unit|d|d|j|T
panel|Panel|Dashboard|Tableau de bord|Dashboard
overview|Resumen|Overview|Vue d’ensemble|Übersicht
monitors|Monitores|Monitors|Moniteurs|Monitore
issues|Incidencias|Incidents|Incidents|Vorfälle
pages|Páginas de estado|Status pages|Pages de statut|Statusseiten
team|Equipo|Team|Équipe|Team
space|Espacio de trabajo|Workspace|Espace de travail|Arbeitsbereich
personal|Mi espacio|My workspace|Mon espace|Mein Bereich
preview|Vista previa|Preview|Aperçu|Vorschau
public|Pública|Public|Publique|Öffentlich
private|Privada|Private|Privée|Privat
publicPage|Página pública|Public page|Page publique|Öffentliche Seite
privatePage|Página privada|Private page|Page privée|Private Seite
owner|Titular|Owner|Propriétaire|Inhaber
member|Miembro|Member|Membre|Mitglied
invite|Invitar|Invite|Inviter|Einladen
pending|Pendiente|Pending|En attente|Ausstehend
back|Volver al panel|Back to dashboard|Retour au tableau|Zum Dashboard
menu|Abrir menú|Open menu|Ouvrir le menu|Menü öffnen
close|Cerrar|Close|Fermer|Schließen
language|Idioma|Language|Langue|Sprache
theme|Cambiar tema|Switch theme|Changer de thème|Design wechseln
user|Mi cuenta|My account|Mon compte|Mein Konto
add|Nuevo monitor|New monitor|Nouveau moniteur|Neuer Monitor
save|Guardar cambios|Save changes|Enregistrer|Speichern
cancel|Cancelar|Cancel|Annuler|Abbrechen
edit|Editar|Edit|Modifier|Bearbeiten
new|Crear monitor|Create monitor|Créer le moniteur|Monitor erstellen
editMon|Editar monitor|Edit monitor|Modifier le moniteur|Monitor bearbeiten
name|Nombre del servicio|Service name|Nom du service|Dienstname
interval|Frecuencia|Interval|Fréquence|Intervall
target|Dirección HTTPS|HTTPS address|Adresse HTTPS|HTTPS-Adresse
privateDefault|Solo tú verás este monitor hasta que lo añadas a una página.|Only you can see this monitor until you add it to a page.|Vous seul voyez ce moniteur avant son ajout à une page.|Nur du siehst den Monitor, bis du ihn einer Seite hinzufügst.
invalid|Comprueba el nombre y la dirección HTTPS. Usa un dominio sin credenciales, parámetros ni puertos alternativos.|Enter an HTTPS URL without credentials.|Saisissez une URL HTTPS sans identifiants.|HTTPS-Adresse ohne Zugangsdaten eingeben.
duplicate|Ya existe un monitor con este nombre.|This name is already in use.|Ce nom est déjà utilisé.|Dieser Name ist bereits vergeben.
newOK|Monitor creado en la demo|Monitor created in the demo|Moniteur créé dans la démo|Monitor in der Demo erstellt
saved|Cambios guardados|Changes saved|Modifications enregistrées|Änderungen gespeichert
pause|Pausar|Pause|Suspendre|Pausieren
resume|Reanudar|Resume|Reprendre|Fortsetzen
paused|En pausa|Paused|En pause|Pausiert
healthy|Operativo|Operational|Opérationnel|In Betrieb
degraded|Degradado|Degraded|Dégradé|Eingeschränkt
good|Operativos|Operational|Opérationnels|In Betrieb
degr|Degradados|Degraded|Dégradés|Eingeschränkt
down|Caídos|Down|En panne|Ausgefallen
current|Estado actual|Current status|État actuel|Aktueller Status
uptime|Disponibilidad|Uptime|Disponibilité|Verfügbarkeit
lat|Latencia p95|p95 latency|Latence p95|Latenz p95
response|Respuesta|Response|Réponse|Antwortzeit
period|Periodo|Period|Période|Zeitraum
days|días|days|jours|Tage
day|día|day|jour|Tag
now|Ahora|Now|Maintenant|Jetzt
today|Hoy|Today|Aujourd’hui|Heute
last|Última comprobación|Last check|Dernière vérification|Letzte Prüfung
status|Estado|Status|État|Status
monitor|Monitor|Monitor|Moniteur|Monitor
service|Servicio|Service|Service|Dienst
services|Servicios|Services|Services|Dienste
history|Historial|History|Historique|Verlauf
last24|Últimas 24 h|Last 24h|Dernières 24 h|Letzte 24 Std.
updated|Actualizado|Updated|Mis à jour|Aktualisiert
search|Buscar monitor|Search monitors|Rechercher|Monitor suchen
noResults|Sin coincidencias|No results|Aucun résultat|Keine Treffer
clear|Borrar búsqueda|Clear search|Effacer|Suche löschen
all|Todos|All|Tous|Alle
resolved|Resuelta|Resolved|Résolu|Behoben
investigating|Investigando|Investigating|Enquête en cours|In Untersuchung
incident|Incidencia|Incident|Incident|Vorfall
issueLink|Ver incidencia|View incident|Voir l’incident|Vorfall ansehen
noIssues|No hay incidencias activas|No active incidents|Aucun incident en cours|Keine aktiven Vorfälle
resolve|Resolver incidencia|Resolve incident|Résoudre l’incident|Vorfall beheben
reopen|Simular incidencia|Simulate incident|Simuler un incident|Vorfall simulieren
recent|Incidencias recientes|Recent incidents|Incidents récents|Letzte Vorfälle
checks|Comprobaciones recientes|Recent checks|Vérifications récentes|Letzte Prüfungen
shown|Visible en|Visible on|Visible sur|Sichtbar auf
onlyMe|Solo yo|Only me|Moi uniquement|Nur ich
editPage|Editar página|Edit page|Modifier la page|Seite bearbeiten
view|Ver página|View page|Voir la page|Seite ansehen
pageTitle|Título de la página|Page title|Titre de la page|Seitentitel
publicTitle|Estado de los servicios|Service status|État des services|Dienststatus
personalTitle|Mis servicios|My services|Mes services|Meine Dienste
privateTitle|Operaciones del estudio|Studio operations|Opérations du studio|Studiobetrieb
everyone|Cualquier persona con el enlace|Anyone with the link|Toute personne disposant du lien|Alle mit dem Link
restricted|Solo miembros del equipo|Team members only|Membres de l’équipe uniquement|Nur Teammitglieder
choose|Servicios visibles|Visible services|Services visibles|Sichtbare Dienste
hiddenUrls|Se comparten el estado, las métricas y las incidencias. Las direcciones quedan ocultas.|Status, metrics and incidents are shared. Addresses stay hidden.|Les états, les mesures et les incidents sont partagés. Les adresses restent privées.|Status, Messwerte und Vorfälle werden geteilt. Adressen bleiben verborgen.
publishAck|Quiero mostrar públicamente los servicios que he añadido y sus incidencias.|Publish the added services and their incidents.|Publier les services ajoutés et leurs incidents.|Hinzugefügte Dienste und Vorfälle öffentlich anzeigen.
copy|Copiar enlace|Copy link|Copier le lien|Link kopieren
copied|Enlace copiado|Link copied|Lien copié|Link kopiert
publicDesc|Comparte el estado con tus clientes.|Share status with customers.|Partagez l’état des services avec vos clients.|Informiere deine Kunden über den Status.
privateDesc|Comparte el estado interno con tu equipo.|Keep your team informed.|Informez votre équipe en privé.|Informiere dein Team intern.
empty|Añade tu primer monitor|Add your first monitor|Ajoutez votre premier moniteur|Ersten Monitor hinzufügen
emptyCopy|Empieza con una web o una API y decide después quién puede ver su estado.|Start with a site or API, then choose who can see its status.|Ajoutez un site ou une API, puis choisissez qui peut voir son état.|Starte mit einer Website oder API und wähle später, wer den Status sieht.
emptyPage|Sin servicios publicados|No services published|Aucun service publié|Keine Dienste veröffentlicht
ready|Todo funciona|All systems operational|Tout est opérationnel|Alle Systeme in Betrieb
partial|Servicio degradado|Degraded performance|Performances dégradées|Eingeschränkter Betrieb
partialPause|Cobertura parcial|Partial coverage|Couverture partielle|Teilweise Überwachung
alerts|Suscribirme|Subscribe|S’abonner|Abonnieren
email|Correo electrónico|Email address|Adresse e-mail|E-Mail-Adresse
locked|Acceso restringido|Access restricted|Accès restreint|Zugriff beschränkt
lockedText|Esta página es privada. Inicia sesión con una cuenta de KaiCorp que tenga acceso al equipo.|This page is private. Sign in with a KaiCorp account that belongs to the team.|Cette page est privée. Connectez-vous avec un compte KaiCorp membre de l’équipe.|Diese Seite ist privat. Melde dich mit einem KaiCorp-Konto des Teams an.
login|Entrar con KaiCorp Account|Sign in with KaiCorp Account|Entrer avec KaiCorp Account|Mit KaiCorp Account anmelden
logout|Salir|Sign out|Déconnexion|Abmelden
teamDesc|Los miembros pueden consultar la página privada. Solo el titular administra los monitores.|Members can read the private page. Only the owner manages monitors.|Les membres voient la page privée. Seule la propriétaire gère les moniteurs.|Mitglieder sehen die private Seite. Nur die Inhaberin verwaltet die Monitore.
inviteTitle|Invitar al equipo|Invite a member|Inviter un membre|Mitglied einladen
revoke|Retirar invitación|Revoke invitation|Annuler l’invitation|Einladung zurückziehen
access|Acceso|Access|Accès|Zugriff
systemStatus|Estado del sistema|System status|État du système|Systemstatus
powered|Con tecnología de|Powered by|Propulsé par|Bereitgestellt von
help|Detalle del servicio|Service details|Détail du service|Dienstdetails
noData|Sin datos|No data|Sans données|Keine Daten
`
export const languages = ['es', 'en', 'fr', 'de']
export const dict = Object.fromEntries(
  languages.map((k, i) => [
    k,
    Object.fromEntries(
      words
        .trim()
        .split('\n')
        .map((line) => [line.split('|')[0], line.split('|')[i + 1]]),
    ),
  ]),
)
