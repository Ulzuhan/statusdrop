export const languages = { es: 'Español', en: 'English', fr: 'Français', de: 'Deutsch' }
const copy = `
customize|Personalizar|Customize|Personnaliser|Anpassen
spaces|Mis espacios|My workspaces|Mes espaces|Meine Arbeitsbereiche
personal|Personal|Personal|Personnel|Persönlich
team|Equipo|Team|Équipe|Team
domainHint|Vista ilustrativa. El enlace de StatusDrop sigue siendo la dirección pública. El dominio propio aún no se puede conectar.|Preview only. Your StatusDrop link remains the public address. Custom domains cannot be connected yet.|Aperçu uniquement. Le lien StatusDrop reste l’adresse publique. La connexion d’un domaine personnalisé sera disponible ultérieurement.|Nur Vorschau. Der StatusDrop-Link bleibt die öffentliche Adresse. Eigene Domains lassen sich noch nicht verbinden.
saved|Página guardada|Page saved|Page enregistrée|Seite gespeichert
reset|Descartar cambios|Discard changes|Annuler les modifications|Änderungen verwerfen
resetAsk|Se recuperará la última versión guardada de esta página.|The last saved version of this page will be restored.|La dernière version enregistrée de cette page sera restaurée.|Die zuletzt gespeicherte Version dieser Seite wird wiederhergestellt.
discard|Salir sin guardar|Leave without saving|Quitter sans enregistrer|Ohne Speichern verlassen
discardAsk|Los cambios pendientes se perderán.|Unsaved changes will be lost.|Les modifications non enregistrées seront perdues.|Ungespeicherte Änderungen gehen verloren.
publish|Cambiar visibilidad|Change visibility|Modifier la visibilité|Sichtbarkeit ändern
publishAsk|Cualquiera con el enlace podrá ver los servicios publicados y sus incidencias. Los servicios ocultos dejarán de enviar avisos a los suscriptores.|Anyone with the link can view published services and their incidents. Subscribers will stop receiving alerts for hidden services.|Toute personne ayant le lien pourra voir les services publiés et leurs incidents. Les abonnés ne recevront plus d’alertes pour les services masqués.|Alle mit dem Link können veröffentlichte Dienste und ihre Störungen sehen. Abonnenten erhalten für ausgeblendete Dienste keine Meldungen mehr.
conflict|Recargar página|Reload page|Recharger la page|Seite neu laden
conflictAsk|Hay cambios más recientes en este espacio. Recarga para revisarlos. Se descartará tu borrador.|This workspace has newer changes. Reload to review them and discard your draft.|Cet espace a été modifié. Rechargez la page pour voir les changements et abandonner le brouillon.|Es gibt neuere Änderungen. Beim Neuladen wird dein Entwurf verworfen.
copy|Copiar enlace|Copy link|Copier le lien|Link kopieren
copied|Enlace copiado|Link copied|Lien copié|Link kopiert
saveOpen|Guarda la página para abrir o copiar su enlace.|Save the page to open or copy its link.|Enregistrez la page pour ouvrir ou copier son lien.|Speichere die Seite, um ihren Link zu öffnen oder zu kopieren.
groupRequired|Pon un nombre a cada grupo.|Give every group a name.|Nommez chaque groupe.|Gib jeder Gruppe einen Namen.
checks|Comprobaciones|Checks|Vérifications|Prüfungen
failed|Fallidas|Failed|Échecs|Fehlgeschlagen
latency|Latencia p95 en 24 h|24h p95 latency|Latence p95 sur 24 h|P95-Latenz in 24 Std.
mailNote|Vista previa. No se envía ningún correo.|Preview only. No email is sent.|Aperçu uniquement. Aucun e-mail ne sera envoyé.|Nur Vorschau. Es wird keine E-Mail gesendet.
pages|Páginas de estado|Status pages|Pages de statut|Statusseiten
edit|Editor|Editor|Éditeur|Editor
locale|Idioma|Language|Langue|Sprache
save|Guardar cambios|Save changes|Enregistrer|Speichern
draft|Cambios sin guardar|Unsaved changes|Modifications non enregistrées|Ungespeicherte Änderungen
undo|Deshacer|Undo|Annuler la modification|Rückgängig
redo|Rehacer|Redo|Rétablir|Wiederholen
close|Cerrar|Close|Fermer|Schließen
cancel|Cancelar|Cancel|Annuler|Abbrechen
back|Volver al editor|Back to editor|Retour à l’éditeur|Zurück zum Editor
brand|Marca|Brand|Marque|Marke
services|Servicios|Services|Services|Dienste
options|Opciones|Settings|Options|Optionen
name|Nombre de la página|Page name|Nom de la page|Seitenname
logo|Logotipo|Logo|Logo|Logo
upload|Subir logo|Upload logo|Importer|Logo hochladen
original|Usar inicial|Use initial|Utiliser l’initiale|Initiale verwenden
invalidImage|Elige una imagen PNG, JPG o WebP de hasta 2 MB.|Choose a PNG, JPG or WebP image up to 2 MB.|Choisissez une image PNG, JPG ou WebP de 2 Mo maximum.|PNG, JPG oder WebP bis 2 MB auswählen.
accent|Color de marca|Brand color|Couleur de marque|Markenfarbe
custom|Color personalizado|Custom color|Couleur personnalisée|Eigene Farbe
cover|Portada|Cover|Bannière|Titelbild
mountains|Cumbres|Peaks|Sommets|Gipfel
orbit|Órbita|Orbit|Orbite|Orbit
shore|Costa|Coast|Côte|Küste
theme|Tema de la página|Page theme|Thème de la page|Seitendesign
auto|Auto|Auto|Auto|Auto
light|Claro|Light|Clair|Hell
dark|Oscuro|Dark|Sombre|Dunkel
preview|Vista previa|Preview|Aperçu|Vorschau
page|Página|Page|Page|Seite
email|Correo|Email|E-mail|E-Mail
desktop|Escritorio|Desktop|Ordinateur|Desktop
phone|Móvil|Mobile|Mobile|Mobil
expand|Ampliar|Expand|Agrandir|Vollbild
open|Abrir página|Open page|Ouvrir la page|Seite öffnen
link|Enlace público|Public link|Lien public|Öffentlicher Link
taken|Este enlace ya está en uso. Prueba con otro.|This link is already taken. Try another one.|Ce lien est déjà utilisé. Choisissez-en un autre.|Dieser Link ist bereits vergeben. Wähle einen anderen.
badSlug|Usa entre 3 y 48 letras minúsculas, números o guiones. El enlace debe ser único.|Use 3–48 lowercase letters, digits or hyphens. The link must be unique.|Utilisez 3 à 48 minuscules, chiffres ou tirets. Le lien doit être unique.|3–48 Kleinbuchstaben, Ziffern oder Bindestriche verwenden. Der Link muss eindeutig sein.
badName|Escribe un nombre para la página.|Enter a page name.|Indiquez un nom de page.|Seitennamen eingeben.
domain|Simular dominio propio|Preview custom domain|Simuler un domaine personnalisé|Eigene Domain simulieren
period|Período inicial|Default period|Période par défaut|Standardzeitraum
days|días|days|jours|Tage
show|Mostrar|Show|Afficher|Anzeigen
hide|Ocultar|Hide|Masquer|Ausblenden
history|Historial de incidencias|Incident history|Historique des incidents|Störungsverlauf
updates|Nuevas suscripciones|New subscriptions|Nouveaux abonnements|Neue Abos
percent|Porcentajes de disponibilidad|Uptime percentages|Taux de disponibilité|Verfügbarkeit in Prozent
groups|Grupos de servicios|Service groups|Groupes de services|Dienstgruppen
groupHint|Arrastra para ordenar. Usa el menú de cada servicio para cambiarlo de grupo.|Drag to reorder. Use each service’s menu to move it to another group.|Faites glisser pour trier. Le menu de chaque service permet de changer de groupe.|Zum Sortieren ziehen. Über das Dienstmenü lässt sich die Gruppe ändern.
add|Añadir grupo|Add group|Ajouter un groupe|Gruppe hinzufügen
new|Nuevo grupo|New group|Nouveau groupe|Neue Gruppe
remove|Eliminar grupo vacío|Delete empty group|Supprimer le groupe vide|Leere Gruppe löschen
empty|Arrastra un servicio aquí|Drag a service here|Déposez un service ici|Dienst hierher ziehen
noServices|Sin servicios visibles|No visible services|Aucun service visible|Keine sichtbaren Dienste
move|Mover a|Move to|Déplacer vers|Verschieben nach
up|Subir|Move up|Monter|Nach oben
down|Bajar|Move down|Descendre|Nach unten
rename|Cambiar nombre|Rename|Renommer|Umbenennen
group|Grupo|Group|Groupe|Gruppe
more|Más opciones|More options|Plus d’options|Weitere Optionen
ok|Todo operativo|All systems operational|Tout est opérationnel|Alle Systeme verfügbar
healthy|Operativo|Operational|Opérationnel|Verfügbar
schedule|Mantenimiento programado|Scheduled maintenance|Maintenance prévue|Geplante Wartung
today|Hoy|Today|Aujourd’hui|Heute
past|Últimas incidencias|Recent incidents|Incidents récents|Letzte Störungen
investigate|Investigando|Investigating|En cours d’analyse|In Prüfung
resolved|Resuelta|Resolved|Résolu|Behoben
noEvents|Sin incidencias en este período|No incidents in this period|Aucun incident sur la période|Keine Störungen in diesem Zeitraum
subscribe|Suscribirme|Subscribe|S’abonner|Abonnieren
mailType|Tipo de correo|Email type|Type de message|E-Mail-Typ
incident|Incidencia|Incident|Incident|Störung
recovery|Recuperación|Recovery|Rétablissement|Wiederherstellung
confirm|Confirmación|Confirmation|Confirmation|Bestätigung
built|Con tecnología de|Powered by|Propulsé par|Bereitgestellt von
`
  .trim()
  .split('\n')
  .map((row) => row.split('|'))
const words = Object.fromEntries(copy.map(([k, ...v]) => [k, v]))
export const translator = (lng) => {
  const i = Object.keys(languages).indexOf(lng)
  return (k) => words[k]?.[i] ?? k
}
