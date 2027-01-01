# Le lecteur

[English](../player.md) · [中文](../zh/player.md) · **Français** · [Deutsch](../de/player.md) · [Español](../es/player.md) · [日本語](../ja/player.md) · [한국어](../ko/player.md) · [Русский](../ru/player.md)

[campfires.ink/play](https://campfires.ink/play/) lit une histoire par messages dans le
navigateur, et n’envoie aucun des fichiers que vous y déposez. L’appli Android est le même
lecteur. Cette page décrit ce qu’on peut y faire. Toutes les pages sont dans
l’[index](README.md).

Il ouvre aussi [quelques jeux commerciaux par messages](../games/README.md), à partir de
votre propre exemplaire.

## Lire une histoire par messages

- **Fichiers :** une histoire est un fichier Twee ou ink et son dossier `media` (images,
  messages vocaux, musiques, vidéos, polices). Déposez le dossier, son `.zip` ou les
  fichiers eux-mêmes. Dans un dossier, les médias sont lus dans `media` et ses
  sous-dossiers, quelles que soient les majuscules des noms, et `skin.css` dans l’un ou
  l’autre. S’il y a plusieurs histoires, le lecteur demande laquelle, et s’il y a
  plusieurs langues, laquelle aussi, une seule fois ; une page ou une appli créée avec sa
  propre histoire prend directement la langue de l’appareil, si l’histoire l’a. *Langue*,
  dans les réglages, la change à tout moment, pour l’histoire comme pour le lecteur, et
  la progression est gardée. On peut aussi déposer plus tard des fichiers de traduction
  et des médias, sur l’histoire ouverte.
- **Fautes.** Quand on dépose une histoire, une note liste les lignes sans doute mal
  écrites, avec une suggestion pour chacune, les `[if …]` sans `[end if]`, et les
  histoires où aucune ligne n’ouvre de discussion. Une page web de Twine ou un fichier
  `.ink` n’est pas lu, et la note dit quoi exporter à la place. Une page ou une appli
  créée avec sa propre histoire n’affiche rien de tout cela.
- **Le temps est réel.** Les attentes continuent quand la page est fermée, et un
  rechargement reprend au même endroit. Aucun bouton ne passe une attente. Si *Temps
  d’attente* est désactivé dans les réglages, aucune ne dépasse 5 secondes. Dans
  l’histoire, `show countdown: on` montre le temps qui reste, et `show time away: on` la
  durée de l’absence.
- **Réponses :** on peut toucher un choix ou l’écrire avec ses propres mots. Au clavier,
  la touche A prend le choix du haut, B le suivant, etc., même si aucune lettre
  n’est affichée. Des mots qui ne correspondent pas à un seul choix ne sont pas envoyés :
  une ligne que personne d’autre ne voit redemande.
- **Profils :** toucher une photo, dans l’en-tête d’une discussion ou à côté d’un
  message, ouvre le profil de la personne : sa photo, son nom et la bio que l’histoire lui
  a donnés jusque-là (`[profile Alice alice.png: …]`) ; celui d’un groupe montre ses
  membres. Toucher le nom dans l’en-tête liste toujours les personnes et les images de la
  discussion. Une image, de profil ou envoyée, s’ouvre en plein écran et s’agrandit :
  deux doigts, un double appui, la molette, ou `+`, `-` et les flèches. Le bouton en
  haut à gauche, Échap et le bouton Retour de l’appareil reviennent d’un pas à chaque
  fois.
- **Revenir à un point de reprise** déjà passé n’est proposé qu’à une fin. *Recommencer
  l’histoire*, sous la liste des discussions, ramène au début à tout moment.
- **Les erreurs** d’une histoire, par exemple un lien vers un passage manquant, sont
  signalées et ne comptent pas comme des fins. Si l’erreur suit votre réponse, on peut répondre à
  nouveau à la question ; après une attente, l’histoire s’arrête là, propose les mêmes
  retours qu’une fin, et recommence l’essai au rechargement.
- **Les rappels** d’une question ouverte arrivent aux délais de l’histoire, 1 et 24 heures
  si elle n’en donne pas, sous forme d’une ligne dans la discussion, et d’une notification
  si elles sont activées.
- **La musique** passe en fondu d’un morceau au suivant, se met en pause quand la page est
  masquée, et commence au premier appui si le navigateur l’exige. Après un rechargement,
  un morceau à jouer une seule fois recommence s’il n’était pas terminé.
- **Les effets sonores** (`[sound door.mp3]`) jouent une fois par-dessus la musique, trois
  au plus à la fois, quand l’histoire y arrive : aucun ne joue en retard, après un
  rechargement ou une absence. Un effet en cours se met en pause quand la page est
  masquée. *Son*, dans les réglages, les désactive. Un navigateur n’en joue aucun avant le
  premier appui sur la page.
- **Les réglages** s’ouvrent avec la roue dentée au-dessus de la liste des discussions, ou
  en dessous avec certains habillages : *Son* et *Musique* (chacun seulement si l’histoire en a),
  *Notifications*, *Sons des messages*, *Plein écran* (seulement dans l’appli mobile),
  *Temps d’attente*, *Mode nuit*, *Langue* (seulement si l’histoire en a plusieurs) et
  *Thème* (seulement si l’histoire permet de le choisir).
- **Le mode nuit** est sur *auto* au départ : sombre ou clair selon le `mode` de
  l’histoire, ou sinon selon l’appareil. *activé* et *désactivé* gardent toutes les
  histoires sombres ou claires. Une histoire qui règle un `mode` et ne laisse pas
  choisir l’habillage ne le propose pas.
- **Un message fait un son** en arrivant, comme sa notification, seulement dans une
  histoire qui a son propre `message sound`, tant que *Sons des messages* reste activé.
  Ce réglage est désactivé quand *Son* l’est ; l’activer active aussi *Son*.
- **Habillages :** *Par défaut*, dix thèmes à nous (*Bubblegum*, *Paper*, *Wildflower*,
  *Night garden*, *Neon*, *Terminal*, *Riot*, *Brick*, *Orbit* et *Walnut*), huit inspirés
  de messageries connues (*uMessage*, *Whazzup*, *Bookface*, *InstaSham*, *WeGossip*,
  *Crapchat*, *Telegrim* et *Xitter*), chacun avec sa disposition et son dessin, et celui
  de l’histoire, si ses réglages ou un `skin.css` dans son dossier ou dans `media` en
  définissent un ([Un habillage](looks.md#a-skin)) ; une histoire commence avec le sien.
  Une histoire peut permettre d’en [choisir un autre](looks.md#lock-the-skin) : *Thème*
  est alors dans les réglages, et le choix est conservé. La [feuille
  de style](looks.md#a-style-sheet) ne touche que les discussions et ne charge rien
  d’ailleurs ; s’il y en a une, la roue dentée est en dehors, en haut à droite.
- **Si le fichier de l’histoire change** pendant la lecture, elle reprend au dernier
  endroit que le nouveau fichier contient toujours.
- **Non pris en charge :** `StoryExtras` et `StoryAfterEnd` et, en ink, [ce qui n’est pas
  accepté](chat-format.md#files).

**Les textes du lecteur** suivent la langue de l’histoire : anglais, allemand, français,
espagnol (un seul pour les deux), italien, portugais, néerlandais, polonais, suédois, turc,
russe, ukrainien, japonais, coréen et chinois ; les autres langues ont l’anglais. L’écran
de départ, les erreurs au chargement d’une histoire et les notes destinées à qui l’a
écrite restent en anglais. De même pour les petits mots des réponses écrites (« not »,
« the ») : le lecteur ne connaît que ceux de l’anglais.

## Notifications

Quand la page est ouverte mais masquée (autre onglet ou fenêtre réduite), une ligne qui
arrive après une attente s’affiche dans les notifications du navigateur, tout comme le
rappel d’une question restée ouverte. Ne s’affichent pas : les messages de la personne qui
lit, la rangée de boutons d’une fin et, sauf dans les cas ci-dessous, tout ce qui arrive
quand la page est visible ou fermée.

- **Dans l’appli mobile** ([mobile/README.md](../../../mobile/README.md)), elles arrivent
  aussi quand l’appli est fermée, pour toutes sortes d’histoires et de jeux, et sont
  activées tant qu’on ne les désactive pas.
- **Une à la fois.** Après une notification, aucune autre n’apparaît, quoi qu’il arrive,
  avant que la page soit redevenue visible. Seule exception, les rappels : pour une
  question restée ouverte ou après une fin, chacun s’affiche à son heure, à la place du
  précédent.
- **Quand la page est visible**, une histoire par messages signale un message d’une autre
  discussion que celle qui est ouverte, si sa bulle disparaît sans clic. La notification
  reste jusqu’à l’ouverture de cette discussion.
- **Toucher une notification** affiche la page et, dans une histoire par messages, ouvre la
  discussion du message.
- Le titre est la personne qui parle (pour un groupe, le nom du groupe, et celui de la
  personne avant le texte), sinon le titre de l’histoire, et le texte est la ligne sans sa
  mise en forme. Elle est muette dans une histoire-chat sans `message sound`, et partout où
  *Sons des messages* est désactivé dans les réglages, comme au départ dans une histoire
  qui n’est pas un chat.
- **Activées d’emblée**, et réglées histoire par histoire. Au premier toucher dans
  une histoire, le navigateur demande son autorisation. En cas de refus, ou si le
  navigateur n’a pas de notifications, les réglages le disent et l’histoire continue. On
  les coupe avec *Notifications* dans les réglages.
- Une fois autorisées, leur activation en montre une aussitôt, pour essayer. Si le
  navigateur refuse de l’afficher, un court message donne sa raison.
- Un téléphone met une page en pause peu après l’ouverture d’une autre appli (Android 14 et
  les versions suivantes peuvent le faire après 10 secondes), et une page en pause ne
  notifie rien. Dans une histoire par messages, un court message le signale au retour.
  L’appli mobile n’est pas concernée : elle confie ses notifications au téléphone à
  l’avance.
- **Quand la page est fermée**, elles arrivent quand même sur campfires.ink, dans Chrome
  sur Android et dans la plupart des navigateurs d’ordinateur : le site réveille le
  navigateur à l’heure dite, sans connaître ni l’histoire ni le texte. Une page hébergée
  ailleurs n’en affiche aucune : les attentes continuent, et les lignes sont là à la
  réouverture. Le navigateur ralentit les minuteries d’un onglet masqué, donc une
  notification peut arriver en retard. Elles n’ont pas de bouton pour répondre.
- **Chrome sur Android** n’affiche les notifications d’une page que par un service
  worker : sur votre propre site, placez
  [`sw.js`](../../../web/README.md#notifications-and-no-connection) à côté du lecteur.

## En appli web

Une appli web a sa propre icône, s’ouvre sans les barres du navigateur et marche sans
connexion une fois l’histoire chargée. On l’obtient avec *Installer l’appli web* sur la
page d’une histoire (sauf dans Firefox sur ordinateur).

- **Sur Android et sur ordinateur**, c’est Campfires, une seule appli pour toutes les
  histoires. Sur Android, les liens vers les histoires de campfires.ink s’ouvrent alors
  dedans.
- L’appli web et l’appli Android Campfires peuvent toutes deux ouvrir ces liens. Dans
  l’appli Android, *Ouvrir les liens campfires.ink*, dans les réglages d’une histoire,
  active ou désactive cela (à partir d’Android 12).
- **Sur iPhone et iPad**, et dans Safari sur Mac, chaque histoire est une appli web à
  part, avec son image comme icône. Dans Safari, aucune page ne peut l’installer :
  touchez *Partager*, puis *Sur l’écran d’accueil* (sur Mac, *Fichier*, puis *Ajouter au
  Dock*). Sur iPhone et iPad, les notifications n’arrivent que là, à partir d’iOS 16.4 ;
  une page dans Safari n’en a pas. Les liens s’ouvrent toujours dans le navigateur.
- **Votre progression n’est pas transférée.** Ce qui a été joué dans le navigateur y reste,
  et l’histoire reprend du début dans l’appli web.

## Ma bibliothèque

L’écran d’accueil a quatre onglets :

- *Toi* montre toutes les histoires que vous avez ouvertes, la dernière en premier.
- *Top* montre les histoires de campfires.ink dont les fins sont le plus souvent
  atteintes. Les fins précoces ne comptent pas. Pour cela, le lecteur indique à la
  bibliothèque de quelle histoire il s’agit et combien de choix ont été faits, rien
  d’autre.
- *Nouveau* montre les plus récentes. Sans connexion, les deux le signalent et proposent
  *Recharger* ; tirez la liste vers le bas pour la recharger.
- *Importer* ouvre vos propres fichiers, ou une histoire à partir de son lien.

*Ma bibliothèque*, sous la liste des discussions et dans le menu d’un jeu, liste toutes les
histoires que vous avez ouvertes, la dernière en premier. Touchez-en une pour reprendre où
vous en étiez. *Ouvrir…*, sous *Importer*, permet de choisir les fichiers d’une autre ; les déposer sur
l’écran marche aussi.

- Les fichiers de chaque histoire restent dans ce navigateur, ou dans l’appli, jusqu’à ce
  que vous la supprimiez avec la corbeille à côté. Même alors, votre progression est gardée.
- Un point orange signale une histoire qui a reçu des messages pendant qu’une autre était
  ouverte. Dans l’appli, seule la dernière histoire consultée envoie des notifications. Les
  autres n’en envoient pas et montrent les nouveautés à l’ouverture.
- Une histoire lue depuis son lien sur campfires.ink est listée aussi, dans le navigateur
  comme dans l’appli. Dans le navigateur, elle s’ouvre à son lien et n’a pas de point
  orange, et la corbeille ne retire que l’entrée.
- Une page ou une appli créée pour une seule histoire n’a pas de bibliothèque.

## Limites

- La progression n’existe que dans ce navigateur. Avec `file://`, certains navigateurs
  partagent le stockage entre tous les fichiers locaux, et Safari refuse parfois de garder
  les fichiers déposés : déposez-les alors à chaque visite.
- Le son commence après un appui ou une touche si le navigateur bloque la
  lecture automatique.
- Si une histoire est ouverte dans deux onglets, le dernier ouvert garde la progression.
