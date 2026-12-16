export const languages = { es: 'Español', en: 'English', fr: 'Français', de: 'Deutsch' }
const rows = `
lab|Demo local|Local demo|Démo locale|Lokale Demo
offerLink|Dominio propio · De pago|Custom domain · Paid|Domaine personnalisé · Payant|Eigene Domain · Kostenpflichtig
paid|Servicio de pago bajo solicitud|Paid add-on by request|Option payante sur demande|Kostenpflichtig auf Anfrage
introQuote|Usa una dirección de tu marca para la página de estado de {n}.|Use a branded address for the {n} status page.|Utilisez une adresse à votre nom pour la page d’état de {n}.|Nutze für die Statusseite von {n} eine Adresse unter deiner eigenen Domain.
quote|Solicita un presupuesto|Request a quote|Demander un devis|Angebot anfragen
quoteInfo|Te enviaremos el precio y los pasos por correo. Solo activaremos el dominio si aceptas el presupuesto.|We’ll email you the price and next steps. We’ll only activate the domain if you accept the quote.|Vous recevrez le tarif et les étapes par e-mail. Nous activerons le domaine après votre accord.|Wir schicken dir den Preis und die nächsten Schritte per E-Mail. Erst wenn du das Angebot annimmst, aktivieren wir die Domain.
preferred|Subdominio deseado|Preferred subdomain|Sous-domaine souhaité|Gewünschte Subdomain
optional|Opcional|Optional|Facultatif|Optional
draft|Preparar correo|Draft email|Préparer l’e-mail|E-Mail vorbereiten
copyRequest|Copiar solicitud|Copy request|Copier la demande|Anfrage kopieren
draftNote|Revisa el borrador y envíalo a {n}. Solicitar presupuesto es gratis.|Review the draft and send it to {n}. Requesting a quote is free.|Relisez le brouillon et envoyez-le à {n}. Le devis est gratuit.|Prüfe den Entwurf und sende ihn an {n}. Die Anfrage ist kostenlos.
subject|Presupuesto para un dominio personalizado|Custom domain quote request|Demande de devis pour un domaine personnalisé|Angebot für eine eigene Domain
message|Hola, me gustaría recibir un presupuesto para usar mi propio dominio en mi página de estado de StatusDrop.|Hello, I’d like a quote for using my own domain on my StatusDrop status page.|Bonjour, je souhaite obtenir un devis pour utiliser mon propre domaine sur ma page d’état StatusDrop.|Hallo, ich hätte gerne ein Angebot für eine eigene Domain auf meiner StatusDrop-Statusseite.
requestHost|Me gustaría usar {n}.|I’d like to use {n}.|J’aimerais utiliser {n}.|Ich möchte {n} verwenden.
thanks|Gracias.|Thank you.|Merci.|Vielen Dank.
sample|Vista previa|Preview|Aperçu|Vorschau
workspace|Espacio|Workspace|Espace|Arbeitsbereich
title|Dominio personalizado|Custom domain|Domaine personnalisé|Eigene Domain
desc|Conecta tu propia dirección a la página de estado de {n}.|Connect your own address to the status page for {n}.|Associez votre adresse à la page d’état de {n}.|Verbinde deine Domain mit der Statusseite von {n}.
scenes|Escenarios|Scenarios|Scénarios|Szenarien
miss|El TXT aún no aparece|TXT record pending|TXT en attente|TXT noch nicht sichtbar
wrong|Destino CNAME incorrecto|Wrong CNAME target|Cible CNAME incorrecte|Falsches CNAME-Ziel
blocked|Certificado bloqueado|Certificate blocked|Certificat bloqué|Zertifikat blockiert
lost|Se ha perdido la conexión|Connection lost|Connexion perdue|Verbindung unterbrochen
setup|Configuración del dominio|Domain setup|Configuration du domaine|Domain einrichten
domain|Dominio|Domain|Domaine|Domain
own|Propiedad|Ownership|Propriété|Inhaber
step1|Confirma tu dirección|Confirm your address|Confirmez votre adresse|Bestätige deine Adresse
hint|Hemos autorizado este subdominio para tu espacio. Comprueba que está libre antes de continuar.|This subdomain is approved for your workspace. Make sure it’s unused before continuing.|Ce sous-domaine est approuvé pour votre espace. Vérifiez qu’il est libre avant de continuer.|Diese Subdomain ist für deinen Arbeitsbereich freigegeben. Prüfe zuerst, ob sie noch frei ist.
sub|Subdominio|Subdomain|Sous-domaine|Subdomain
invalid|Escribe solo el subdominio, sin https://, rutas ni comodines.|Enter only the subdomain, without https://, paths or wildcards.|Saisissez le sous-domaine seul, sans https://, chemin ni astérisque.|Gib nur die Subdomain ein, ohne https://, Pfade oder Platzhalter.
taken|Esta dirección está reservada o ya está vinculada. Elige otra.|This address is reserved or already linked. Choose another.|Cette adresse est réservée ou déjà utilisée. Choisissez-en une autre.|Diese Adresse ist reserviert oder schon vergeben. Wähle eine andere.
start|Continuar|Continue|Continuer|Weiter
step2|Verifica la propiedad|Verify ownership|Vérifiez la propriété|Bestätige den Besitz
ownhint|Añade este registro en tu proveedor DNS para demostrar que controlas el subdominio. Aún no se desvía tráfico.|Add this record at your DNS provider to prove you control the subdomain. This won’t redirect traffic yet.|Ajoutez cet enregistrement chez votre fournisseur DNS pour prouver que vous contrôlez le sous-domaine. Le trafic reste inchangé.|Lege diesen Eintrag bei deinem DNS-Anbieter an, um die Kontrolle über die Subdomain nachzuweisen. Der Datenverkehr bleibt unverändert.
record|Tipo|Type|Type|Typ
name|Nombre completo|Full name|Nom complet|Vollständiger Name
value|Valor|Value|Valeur|Wert
target|Destino|Target|Cible|Ziel
ttl|Automático|Auto|Auto|Automatisch
check|Comprobar {n}|Check {n}|Vérifier le {n}|{n} prüfen
checking|Comprobando…|Checking…|Vérification…|Prüfung läuft…
step3|Conecta el DNS|Connect your DNS|Configurez le DNS|Richte DNS ein
dnshint|Crea el CNAME en tu proveedor DNS. Si usas Cloudflare, selecciona «Solo DNS» para esta prueba.|Create the CNAME at your DNS provider. If you use Cloudflare, select “DNS only” for this pilot.|Créez le CNAME chez votre fournisseur DNS. Avec Cloudflare, choisissez « DNS uniquement » pour ce test.|Lege den CNAME bei deinem DNS-Anbieter an. Wähle bei Cloudflare für diesen Test „Nur DNS“.
mfix|Comprueba el nombre y el valor del TXT. Si acabas de guardarlo, espera a que se propague.|Check the TXT name and value. If you just saved it, allow time for DNS propagation.|Vérifiez le nom et la valeur du TXT. Si vous venez de l’ajouter, attendez la propagation DNS.|Prüfe Namen und Wert des TXT-Eintrags. Nach dem Speichern kann die DNS-Aktualisierung etwas dauern.
lfix|El CNAME ya no apunta a StatusDrop. Restaura el destino para reactivar la dirección. El enlace original sigue disponible.|The CNAME no longer points to StatusDrop. Restore the target to reconnect. The original link still works.|Le CNAME ne pointe plus vers StatusDrop. Rétablissez la cible pour réactiver l’adresse. Le lien initial reste disponible.|Der CNAME verweist nicht mehr auf StatusDrop. Stelle das Ziel wieder her. Der ursprüngliche Link bleibt verfügbar.
fix|Simular corrección|Simulate fix|Simuler la correction|Korrektur simulieren
retry|Reintentar|Retry|Réessayer|Erneut prüfen
issued|Activando HTTPS|Enabling HTTPS|Activation de HTTPS|HTTPS wird aktiviert
stages|Comprobaciones|Checks|Vérifications|Prüfschritte
cf|Dominio validado por Cloudflare|Domain validated by Cloudflare|Domaine validé par Cloudflare|Domain von Cloudflare bestätigt
tls|Certificado HTTPS|HTTPS certificate|Certificat HTTPS|HTTPS-Zertifikat
page|Página pública|Public page|Page publique|Öffentliche Seite
loading|La emisión puede tardar. Tu enlace original sigue funcionando.|Issuance can take time. Your original link still works.|L’émission peut prendre du temps. Votre lien initial reste disponible.|Die Ausstellung kann dauern. Dein ursprünglicher Link bleibt verfügbar.
ok|Tu dirección está activa|Your address is live|Votre adresse est active|Deine Adresse ist aktiv
renew|HTTPS se renueva automáticamente mientras la configuración siga siendo válida.|HTTPS renews automatically while your configuration remains valid.|Le renouvellement HTTPS est automatique si la configuration reste valide.|HTTPS verlängert sich automatisch, solange die Konfiguration gültig bleibt.
open|Ver página|View page|Voir la page|Seite ansehen
unlink|Desconectar|Disconnect|Déconnecter|Trennen
stop|Cancelar configuración|Cancel setup|Annuler la configuration|Einrichtung abbrechen
remove|¿Retirar este dominio?|Remove this domain?|Retirer ce domaine ?|Domain entfernen?
removeHint|Si {n} apunta a StatusDrop, retira primero ese CNAME. El enlace original, los suscriptores y el historial se conservan.|If {n} points to StatusDrop, remove that CNAME first. The original link, subscribers and history stay intact.|Si {n} pointe vers StatusDrop, retirez d’abord ce CNAME. Le lien initial, les abonnés et l’historique sont préservés.|Wenn {n} auf StatusDrop verweist, entferne zuerst diesen CNAME. Der ursprüngliche Link, die Abonnements und der Verlauf bleiben erhalten.
removed|Simular que he retirado el CNAME|Simulate CNAME removal|Simuler le retrait du CNAME|Entfernung des CNAME simulieren
cancel|Cancelar|Cancel|Annuler|Abbrechen
demo|Simulación local. Los registros son ficticios. No cambies tu DNS.|Local simulation. Records are fictional. Leave your DNS unchanged.|Simulation locale. Les données sont fictives. Ne modifiez pas votre DNS.|Lokale Simulation mit fiktiven Einträgen. Ändere dein DNS nicht.
permanent|Enlace permanente|Permanent link|Lien permanent|Permanenter Link
original|Enlace original|Original link|Lien initial|Ursprünglicher Link
always|Siempre disponible|Always available|Toujours disponible|Immer verfügbar
copy|Copiar|Copy|Copier|Kopieren
copied|Copiado|Copied|Copié|Kopiert
manual|Selecciona y copia el texto|Select and copy the text|Sélectionnez et copiez le texte|Text markieren und kopieren
expand|Ampliar vista previa|Expand preview|Agrandir l’aperçu|Vorschau vergrößern
close|Cerrar|Close|Fermer|Schließen
days|Últimos {n} días|Last {n} days|{n} derniers jours|Letzte {n} Tage
today|Hoy|Today|Aujourd’hui|Heute
period|Periodo|Period|Période|Zeitraum
verified|Verificado|Verified|Vérifié|Bestätigt
waiting|Pendiente|Waiting|En attente|Ausstehend
attention|Requiere atención|Needs attention|À vérifier|Prüfung erforderlich
emptyPage|Publica al menos un servicio para usar tu dominio.|Publish at least one service to use your domain.|Publiez au moins un service pour utiliser votre domaine.|Veröffentliche mindestens einen Dienst, um deine Domain zu nutzen.
apiError|No se ha podido comprobar la conexión. Vuelve a intentarlo.|We couldn’t check the connection. Try again.|Impossible de vérifier la connexion. Réessayez.|Verbindung konnte nicht geprüft werden. Versuche es erneut.
conflict|El estado ha cambiado. Revisa los datos antes de continuar.|The state has changed. Check the details before continuing.|L’état a changé. Vérifiez les données avant de continuer.|Der Status hat sich geändert. Prüfe die Angaben erneut.
busy|Hay otra comprobación en curso. Vuelve a intentarlo en unos segundos.|Another check is in progress. Retry in a few seconds.|Une autre vérification est en cours. Réessayez dans quelques secondes.|Eine weitere Prüfung läuft. Versuche es in ein paar Sekunden erneut.
quota|El piloto ha alcanzado su límite. Tu página original sigue disponible.|The pilot is at capacity. Your original page is still available.|La limite du pilote est atteinte. Votre page initiale reste disponible.|Das Pilotkontingent ist ausgeschöpft. Die ursprüngliche Seite bleibt verfügbar.
review|El administrador debe revisar el alta en Cloudflare antes de continuar.|An administrator must review the Cloudflare registration before continuing.|Un administrateur doit vérifier l’inscription chez Cloudflare avant de continuer.|Ein Administrator muss die Registrierung bei Cloudflare prüfen.
pending|El CNAME aún no se ha propagado. Volveremos a comprobarlo.|The CNAME has not propagated yet. We’ll check again.|Le CNAME n’est pas encore propagé. Nous vérifierons à nouveau.|Der CNAME ist noch nicht sichtbar. Wir prüfen erneut.
origin|HTTPS está activo, pero la dirección aún no responde con tu página. Comprueba el destino DNS.|HTTPS is active but the address isn’t serving your page yet. Check the DNS target.|HTTPS est actif, mais l’adresse ne renvoie pas encore votre page. Vérifiez la cible DNS.|HTTPS ist aktiv, aber die Adresse zeigt deine Seite noch nicht. Prüfe das DNS-Ziel.
removing|Terminando la desconexión|Finishing disconnection|Déconnexion en cours|Verbindung wird getrennt
localTxt|Simular y verificar TXT|Simulate and verify TXT|Simuler et vérifier le TXT|TXT simulieren und prüfen
localDns|Simular y conectar|Simulate and connect|Simuler et connecter|Simulieren und verbinden
removeReal|He comprobado que el CNAME ya no apunta a StatusDrop|I’ve checked that the CNAME no longer points to StatusDrop|J’ai vérifié que le CNAME ne pointe plus vers StatusDrop|Der CNAME verweist nicht mehr auf StatusDrop
badCname|El CNAME apunta a otro destino. Si ya está en uso, utiliza un subdominio libre.|The CNAME points elsewhere. If it’s in use, choose a free subdomain.|Le CNAME pointe ailleurs. Si cette adresse est utilisée, choisissez un sous-domaine libre.|Der CNAME verweist auf ein anderes Ziel. Falls es verwendet wird, wähle eine freie Subdomain.
blockedInfo|Revisa que el DNS siga apuntando al destino y que los registros CAA permitan la emisión.|Check the DNS target and make sure CAA records allow certificate issuance.|Vérifiez la cible DNS et que les enregistrements CAA permettent l’émission.|Prüfe das DNS-Ziel und ob die CAA-Einträge die Ausstellung zulassen.
back|Páginas de estado|Status pages|Pages d’état|Statusseiten
expires|Las altas pendientes caducan a las 48 horas.|Pending requests expire after 48 hours.|Les demandes en attente expirent après 48 heures.|Ausstehende Anfragen verfallen nach 48 Stunden.
`
const table = {}
for (const row of rows.trim().split('\n').filter(Boolean)) {
  const [key, ...strings] = row.split('|')
  if (table[key] || strings.length !== 4 || strings.some((x) => !x)) throw Error(key)
  table[key] = strings
}
export const translator =
  (lang) =>
  (k, n = '') =>
    table[k][Object.keys(languages).indexOf(lang)].replaceAll('{n}', () => String(n))
