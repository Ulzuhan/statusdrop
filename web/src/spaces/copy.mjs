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
domainHint|Usamos HTTPS. Puedes incluir una ruta, sin parámetros ni credenciales.|We use HTTPS. You can include a path, without query parameters or credentials.|Nous utilisons HTTPS. Vous pouvez ajouter un chemin sans paramètres ni identifiants.|Wir nutzen HTTPS. Ein Pfad ohne Parameter oder Zugangsdaten ist möglich.
badTarget|Introduce un dominio público o una URL HTTPS sin parámetros, credenciales ni puertos alternativos.|Enter a public domain or HTTPS URL without query parameters, credentials or custom ports.|Saisissez un domaine public ou une URL HTTPS sans paramètres, identifiants ni port personnalisé.|Gib eine öffentliche Domain oder HTTPS-Adresse ohne Parameter, Zugangsdaten oder abweichenden Port ein.
stale|Sin datos recientes|No recent data|Aucune donnée récente|Keine aktuellen Daten
staleHint|Han pasado al menos tres intervalos sin datos. Se conserva el historial de disponibilidad.|At least three check intervals have passed without data. Uptime history is preserved.|Aucune mesure depuis au moins trois intervalles. L’historique de disponibilité est conservé.|Seit mindestens drei Prüfintervallen fehlen Messwerte. Der Verfügbarkeitsverlauf bleibt erhalten.
duplicateMonitor|Ya hay un monitor con ese nombre en este espacio.|A monitor with this name already exists in this workspace.|Un moniteur porte déjà ce nom dans cet espace.|Es gibt bereits einen Monitor mit diesem Namen in diesem Arbeitsbereich.
alreadyInvited|Esta persona ya tiene acceso o una invitación pendiente.|This person already has access or a pending invitation.|Cette personne a déjà accès à cet espace ou a une invitation en attente.|Diese Person hat bereits Zugriff oder eine ausstehende Einladung.
teamSpaces|Espacios de equipo propios|Team workspaces you own|Vos espaces d’équipe|Eigene Teamarbeitsbereiche
readerSlots|Lectores e invitaciones pendientes|Readers and pending invitations|Lecteurs et invitations en attente|Leser und offene Einladungen
fullMonitors|Has alcanzado el límite de monitores de este espacio. Los monitores en pausa también cuentan.|This workspace has reached its monitor limit. Paused monitors also count.|La limite de moniteurs de cet espace est atteinte. Les moniteurs en pause comptent aussi.|Das Monitorlimit dieses Arbeitsbereichs ist erreicht. Pausierte Monitore zählen mit.
fullSpaces|Has alcanzado el límite de espacios de equipo. Puedes seguir usando tus espacios actuales.|You’ve reached your team workspace limit. You can still use your existing workspaces.|Vous avez atteint la limite d’espaces d’équipe. Vos espaces actuels restent disponibles.|Du hast das Limit für Teamarbeitsbereiche erreicht. Deine bestehenden Arbeitsbereiche bleiben verfügbar.
fullReaders|Revoca una invitación pendiente o retira un acceso antes de invitar a otra persona.|Revoke a pending invitation or remove a reader before inviting someone else.|Révoquez une invitation en attente ou retirez un accès avant d’inviter une autre personne.|Widerrufe eine offene Einladung oder entziehe einen Lesezugriff, bevor du eine weitere Person einlädst.
inviteLimit|Este espacio ya ha enviado {n} invitaciones en las últimas 24 horas. Inténtalo más tarde.|This workspace has sent {n} invitations in the past 24 hours. Try again later.|Cet espace a envoyé {n} invitations au cours des dernières 24 heures. Réessayez plus tard.|Dieser Arbeitsbereich hat in den letzten 24 Stunden {n} Einladungen verschickt. Versuche es später erneut.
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
notices|Alertas|Alerts|Alertes|Alarme
inbox|Correos|Emails|E-mails|E-Mails
subscriber|Suscripción|Subscription|Abonnement|Abonnement
subscriberView|Vista del suscriptor|Subscriber view|Vue abonné|Abonnentenansicht
rules|Reglas|Rules|Règles|Regeln
channels|Canales|Channels|Canaux|Kanäle
maintenance|Mantenimiento|Maintenance|Maintenance|Wartung
rulesTitle|Reglas de alerta|Alert rules|Règles d’alerte|Alarmregeln
makeRule|Nueva regla|New rule|Nouvelle règle|Neue Regel
editRule|Editar regla|Edit rule|Modifier la règle|Regel bearbeiten
ruleName|Nombre de la regla|Rule name|Nom de la règle|Regelname
rule1|Servicios críticos|Critical services|Services critiques|Kritische Dienste
mail|Correo|Email|E-mail|E-Mail
outage|Caída|Outage|Panne|Ausfall
slow|Latencia alta|High latency|Latence élevée|Hohe Latenz
restored|Recuperación|Recovery|Rétablissement|Wiederherstellung
checksMissed|Fallos seguidos|Consecutive failures|Échecs consécutifs|Fehler in Folge
checksBack|Aciertos para cerrar|Successes to resolve|Succès pour clôturer|Erfolge zum Beenden
repeatEvery|Repetir si continúa el fallo|Repeat during the outage|Rappeler si la panne persiste|Bei anhaltendem Ausfall wiederholen
onceOnly|Solo al inicio|Only at the start|Au début uniquement|Nur zu Beginn
limitMS|Umbral en ms|Threshold in ms|Seuil en ms|Grenzwert in ms
trigger|Condición|Condition|Condition|Bedingung
onRecovery|Avisar al recuperarse|Notify on recovery|Alerter au rétablissement|Bei Erholung benachrichtigen
checksSlow|Lecturas lentas seguidas|Consecutive slow checks|Relevés lents consécutifs|Langsame Messungen in Folge
receivers|Dónde avisar|Where to notify|Destinataires|Benachrichtigungsziele
noRoutes|Selecciona un canal activo y al menos un monitor.|Choose an active channel and at least one monitor.|Choisissez un canal actif et au moins un moniteur.|Wähle einen aktiven Kanal und mindestens einen Monitor.
offRule|Pausada|Paused|En pause|Pausiert
removeRule|Eliminar regla|Delete rule|Supprimer la règle|Regel löschen
removeSure|¿Eliminar esta regla?|Delete this rule?|Supprimer cette règle ?|Diese Regel löschen?
onOff|Activar o pausar|Enable or pause|Activer ou suspendre|Aktivieren oder pausieren
sim|Simulación|Simulation|Simulation|Simulation
signal|Secuencia de comprobaciones|Check sequence|Séquence de vérifications|Prüfverlauf
tryRule|Probar regla|Test rule|Tester la règle|Regel testen
showMails|Ver correos|View emails|Voir les e-mails|E-Mails ansehen
sendTest|Enviar prueba|Send test|Envoyer un test|Test senden
result|Resultado de la prueba|Test result|Résultat du test|Testergebnis
active|Reglas activas|Active rules|Règles actives|Aktive Regeln
testEvent|Prueba|Test|Test|Test
testMail|Correo de prueba|Test email|E-mail de test|Test-E-Mail
testNotice|La prueba utiliza los canales activos de esta regla. No afecta a la disponibilidad.|This test uses the rule’s active channels. It does not affect uptime.|Ce test utilise les canaux actifs de la règle et ne modifie pas la disponibilité.|Der Test nutzt die aktiven Kanäle der Regel und beeinflusst die Verfügbarkeit nicht.
sent|Enviado|Sent|Envoyé|Gesendet
channelOff|Desconectado|Disconnected|Déconnecté|Getrennt
noEnabled|Activa la regla y conecta un canal para probarla.|Enable the rule and connect a channel to test it.|Activez la règle et connectez un canal pour la tester.|Aktiviere die Regel und verbinde einen Kanal für den Test.
recentLog|Últimos avisos|Recent alerts|Alertes récentes|Letzte Meldungen
fullLog|Ver historial|View history|Voir l’historique|Verlauf anzeigen
emptyLog|Aquí aparecerán las alertas y pruebas del equipo.|Team alerts and tests will appear here.|Les alertes et les tests de l’équipe apparaîtront ici.|Hier erscheinen Alarme und Tests des Teams.
connect|Conectar|Connect|Connecter|Verbinden
connected|Conectado|Connected|Connecté|Verbunden
disconnect|Desconectar|Disconnect|Déconnecter|Trennen
destination|Destino|Destination|Destination|Ziel
channelHelp|Elige los destinos del equipo. Cada regla puede utilizar varios canales.|Choose team destinations. Each rule can use several channels.|Choisissez les destinations de l’équipe. Une règle peut utiliser plusieurs canaux.|Wähle die Ziele für dein Team. Jede Regel kann mehrere Kanäle verwenden.
schedule|Programar|Schedule|Planifier|Planen
newWindow|Programar mantenimiento|Schedule maintenance|Planifier une maintenance|Wartung planen
windowHelp|Durante estas ventanas se siguen haciendo comprobaciones y se silencian los avisos de los monitores seleccionados.|Checks continue during these windows. Alerts for selected monitors are muted.|Les vérifications continuent pendant ces périodes. Les alertes des moniteurs sélectionnés sont suspendues.|Die Prüfungen laufen weiter. Alarme der ausgewählten Monitore werden in diesen Zeitfenstern stummgeschaltet.
windowTitle|Actualización de la API|API upgrade|Mise à jour de l’API|API-Aktualisierung
startsAt|Inicio en UTC|Start in UTC|Début en UTC|Beginn in UTC
mins|Duración en minutos|Duration in minutes|Durée en minutes|Dauer in Minuten
announce|Anunciar a los suscriptores|Notify subscribers|Prévenir les abonnés|Abonnenten informieren
stopWindow|Cancelar ventana|Cancel window|Annuler la période|Zeitfenster absagen
confirmStop|¿Cancelar esta ventana?|Cancel this window?|Annuler cette période ?|Dieses Zeitfenster absagen?
noWindows|No hay mantenimientos previstos.|No maintenance planned.|Aucune maintenance prévue.|Keine Wartung geplant.
addServices|Añade un monitor para crear alertas.|Add a monitor to create alerts.|Ajoutez un moniteur pour créer des alertes.|Füge einen Monitor hinzu, um Alarme zu erstellen.
changes|Gestionar|Manage|Gérer|Verwalten
noRules|Crea tu primera regla para recibir avisos.|Create your first rule to get alerts.|Créez votre première règle pour recevoir des alertes.|Erstelle deine erste Regel, um Meldungen zu erhalten.
quiet|Sin avisos|Muted|En sourdine|Stumm
autoPublic|Para clientes|For customers|Pour les clients|Für Kunden
serviceList|Servicios|Services|Services|Dienste
mailbox|Bandeja de prueba|Test inbox|Boîte de test|Testpostfach
letters|Modelos de correo|Email templates|Modèles d’e-mails|E-Mail-Vorlagen
audienceTeam|Equipo interno|Internal team|Équipe interne|Internes Team
audienceSub|Suscriptores|Subscribers|Abonnés|Abonnenten
desktop|Escritorio|Desktop|Ordinateur|Desktop
phone|Móvil|Mobile|Mobile|Mobil
inviteMail|Invitación|Invitation|Invitation|Einladung
confirmMail|Confirmación|Confirmation|Confirmation|Bestätigung
confirmTitle|Confirma tu suscripción|Confirm your subscription|Confirmez votre abonnement|Bestätige dein Abonnement
confirmIt|Confirmar suscripción|Confirm subscription|Confirmer l’abonnement|Abonnement bestätigen
manageSub|Gestionar suscripción|Manage subscription|Gérer mon abonnement|Abonnement verwalten
viewBoard|Ver estado|View status|Voir l’état|Status ansehen
subscribeTitle|Recibe avisos por correo|Get email updates|Recevez des alertes par e-mail|Meldungen per E-Mail
subscribeLead|Elige los servicios que te interesan. No necesitas una cuenta.|Choose which services to follow. No account needed.|Choisissez les services à suivre. Aucun compte requis.|Wähle die gewünschten Dienste aus. Du benötigst kein Konto.
subscribeBtn|Enviar confirmación|Send confirmation|Envoyer la confirmation|Bestätigung senden
events|Cuándo avisarme|When to notify me|Quand me prévenir|Wann benachrichtigen?
updates|Incidencias y recuperación|Incidents and recovery|Incidents et rétablissements|Vorfälle und Behebung
planned|Mantenimiento previsto|Planned maintenance|Maintenance prévue|Geplante Wartung
checkMail|Revisa tu correo|Check your inbox|Consultez votre messagerie|Prüfe dein Postfach
waitingText|Si la dirección es válida, recibirás un enlace para confirmar o gestionar tu suscripción en|If the address is valid, a confirmation or management link will be sent to|Si l’adresse est valide, vous recevrez un lien de confirmation ou de gestion à l’adresse|Wenn die Adresse gültig ist, erhältst du einen Link zum Bestätigen oder Verwalten unter
changeAddress|Cambiar dirección|Change address|Changer d’adresse|Adresse ändern
okTitle|Suscripción confirmada|Subscription confirmed|Abonnement confirmé|Abonnement bestätigt
okBody|Te avisaremos cuando haya novedades en los servicios que has elegido.|You’ll receive updates about the services you selected.|Vous recevrez les actualités des services sélectionnés.|Du erhältst Meldungen zu den ausgewählten Diensten.
removeSub|Darme de baja|Unsubscribe|Me désabonner|Abmelden
cancelTitle|¿Cancelar los avisos?|Stop receiving updates?|Arrêter les alertes ?|Meldungen abbestellen?
cancelInfo|Dejarás de recibir los avisos de este espacio.|You’ll stop receiving updates for this workspace.|Vous ne recevrez plus les alertes de cet espace.|Du erhältst keine Meldungen mehr für diesen Bereich.
cancelled|Suscripción cancelada|Unsubscribed|Abonnement résilié|Abonnement beendet
cancelledInfo|Ya no recibirás correos de esta página de estado.|You’ll no longer receive emails from this status page.|Vous ne recevrez plus les e-mails de cette page d’état.|Du erhältst keine E-Mails mehr von dieser Statusseite.
needCheck|Elige al menos un servicio y un tipo de aviso.|Select at least one service and one type of update.|Sélectionnez au moins un service et un type d’alerte.|Wähle mindestens einen Dienst und eine Meldungsart.
noticeLanguage|Idioma del correo|Email language|Langue des e-mails|E-Mail-Sprache
readOnly|Solo para el equipo|Team only|Équipe uniquement|Nur für das Team
receipt|Vista previa del correo|Preview email|Aperçu du message|E-Mail-Vorschau
delivery|Detalle del aviso|Delivery details|Détail de l’envoi|Versanddetails
msgPreview|Vista previa del correo|Email preview|Aperçu de l’e-mail|E-Mail-Vorschau
publicOnly|Solo se incluyen los servicios públicos.|Only public services are included.|Seuls les services publics sont inclus.|Nur öffentliche Dienste sind enthalten.
nameWindow|Nombre del mantenimiento|Maintenance title|Intitulé de la maintenance|Name der Wartung
cancelAction|Volver|Go back|Retour|Zurück
filterBy|Filtrar por canal|Filter by channel|Filtrer par canal|Nach Kanal filtern
recoveryOptions|Recuperación y recordatorios|Recovery and reminders|Rétablissement et rappels|Wiederherstellung und Erinnerungen
failed|Error de envío|Failed|Échec|Fehlgeschlagen
queued|En cola|Queued|En attente|Wartend
historyHint|Consulta el historial para ver el resultado de cada canal.|See the history for each channel’s delivery status.|Consultez l’historique pour voir l’état de chaque envoi.|Der Verlauf zeigt den Versandstatus für jeden Kanal.
verifiedOnly|Los avisos del equipo llegan a tu correo verificado de KaiCorp Account.|Team alerts go to your verified KaiCorp Account email.|Les alertes sont envoyées à l’adresse vérifiée de votre compte KaiCorp.|Teamalarme gehen an die bestätigte E-Mail-Adresse deines KaiCorp-Kontos.
mailDisabled|El administrador debe configurar SMTP para activar el correo.|An administrator must configure SMTP to enable email.|Un administrateur doit configurer SMTP pour activer les e-mails.|Ein Administrator muss SMTP für den E-Mail-Versand einrichten.
secretHint|El destino queda oculto al guardar. Para sustituirlo, escribe el nuevo valor.|The destination is hidden after saving. Enter a new value to replace it.|La destination sera masquée. Saisissez une nouvelle valeur pour la remplacer.|Das Ziel wird nach dem Speichern ausgeblendet. Gib einen neuen Wert ein, um es zu ersetzen.
telegramHint|Token del bot / ID del chat|Bot token / Chat ID|Jeton du bot / ID du chat|Bot-Token / Chat-ID
endpoint|URL del webhook HTTPS|HTTPS webhook URL|URL du webhook HTTPS|HTTPS-Webhook-URL
channelSafety|Los avisos internos incluyen la dirección del monitor. Elige destinos de confianza.|Internal alerts include the monitor address. Use trusted destinations.|Les alertes internes contiennent l’adresse du moniteur. Choisissez des destinations fiables.|Interne Alarme enthalten die Monitoradresse. Verwende vertrauenswürdige Ziele.
previewHint|Vista previa sin envío. Los enlaces están desactivados.|Preview only. Links are disabled and no messages are sent.|Aperçu sans envoi. Les liens sont désactivés.|Vorschau ohne Versand. Links sind deaktiviert.
linkExpired|Este enlace ya no es válido. Vuelve a suscribirte para recibir uno nuevo.|This link is no longer valid. Subscribe again to receive a new one.|Ce lien n’est plus valide. Abonnez-vous à nouveau pour en recevoir un autre.|Dieser Link ist nicht mehr gültig. Melde dich erneut an, um einen neuen zu erhalten.
confirmInfo|Activa los avisos de los servicios que elegiste. Puedes darte de baja desde cualquier aviso.|Activate notifications for your selected services. You can unsubscribe from any update.|Activez les notifications des services choisis. Chaque alerte permet de se désabonner.|Aktiviere Benachrichtigungen für die ausgewählten Dienste. Du kannst dich in jeder Meldung abmelden.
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
