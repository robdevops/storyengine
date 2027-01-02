# L’éditeur

[English](../editor.md) · [中文](../zh/editor.md) · **Français** · [Deutsch](../de/editor.md) · [Español](../es/editor.md) · [日本語](../ja/editor.md) · [한국어](../ko/editor.md) · [Русский](../ru/editor.md)

[campfires.ink/fr/write](https://campfires.ink/fr/write/) permet d’écrire une histoire
par messages dans le navigateur : une carte de l’histoire, à côté un téléphone qui joue
en direct ce que vous écrivez, et des boutons pour chaque type de ligne. Il s’ouvre sur
l’histoire de départ, prête à modifier. Les lignes elles-mêmes sont dans
[Votre première histoire en dix minutes](first-story.md). Toutes les pages sont dans
l’[index](README.md).

À votre première visite, un tutoriel interactif montre en neuf courtes étapes comment
ouvrir un passage, où vont son nom et son texte, à quoi servent les boutons sous le
texte, puis *Relier*, *Aperçu* et *Publier*. Pour le revoir, choisissez *Lancer le
tutoriel interactif* sous *Aide*, dans le menu de l’engrenage. L’histoire commence par
le passage qui porte la maison : le tout premier, jusqu’à ce que vous en choisissiez un
autre avec *Commencer l’histoire ici*.

La poignée en haut de l’écran du téléphone fait descendre une barre de boutons pour les
essais : tirez-la vers le bas ou cliquez dessus, puis repoussez-la ou cliquez de
nouveau pour la fermer ; sur un petit écran, les boutons et les variables sont toujours
affichés sous le téléphone. Avant le trait, l’un relance le passage en cours, avec les
variables telles qu’à l’entrée du passage, le suivant relance toute l’histoire, et le
repère montre le passage dans l’arbre de l’histoire. Après le trait, l’un passe les
attentes et le suivant conserve les variables au redémarrage. Tirée plus bas que la
barre, la poignée affiche aussi les variables de l’histoire, une par ligne, pour les
régler à la main ; une longue liste défile. Repoussée jusqu’à la barre, elle ne range
que les variables ; repoussée jusqu’en haut, ou d’un clic, elle referme tout, et le clic
suivant rouvre le tout tel quel. Le bouton `{x}` (*Variables*) affiche et masque
aussi les variables.

Le bouton en forme d’écran, *Mode ordinateur*, remplit la page avec le fond et le
téléphone du thème, comme on voit une histoire publiée sur un ordinateur, et l’histoire
continue. La × dans le coin le ferme, tout comme Échap après un clic sur le fond. Il
n’apparaît pas sur un petit écran.

Sur la carte, les icônes d’un passage montrent ce qu’il contient : images, vidéos,
messages vocaux, positions, sons, musiques, attentes et points de reprise, avec les
variables qu’il définit (`{x}`) ou utilise (une fourche) et qui y parle. Laissez le
pointeur sur une icône pour lire ce que c’est.

Cliquez sur une ligne pour voir, à côté du pointeur, quels passages elle relie ; un clic
sur un nom met ce passage en évidence sur la carte. Un double clic sur la ligne, ou Entrée, ouvre
les deux. La corbeille à côté des noms, ou la
touche Suppr, supprime la ligne et le choix qui la crée. Le bouton de lecture de la barre du haut joue l’histoire depuis le début ;
un second appui ferme l’aperçu. Un changement dans le passage en cours y apparaît aussitôt ; un changement ailleurs laisse l’aperçu tel quel, et s’y applique quand l’histoire y arrive, ou à votre prochain clic dans l’aperçu si ce passage a déjà été joué.

Une étiquette rouge sur un passage est un avertissement. *Boucle infinie* signale des
passages qui se renvoient en rond, sans choix, question, fin ni `[if]` pour en sortir.
L’aperçu et *Publier* attendent que ce soit corrigé. *Publier* demande aussi une fin
accessible depuis le début.

Les passages ouverts peuvent être réduits dans une barre sous la carte. Le bouton à son
extrémité droite, *Tout réduire*, les y range tous ; un second clic les remet en place.
Quand ils sont nombreux, la barre n’affiche que leurs couleurs : laissez le pointeur sur
l’une d’elles pour lire le nom.

Dans une longue histoire, les deux flèches avec un cercle, dans la barre du haut,
suivent sa ligne principale : elles mènent au passage suivant ou précédent par lequel
passent tous les chemins vers le point le plus éloigné, et où plusieurs se rejoignent,
ou à un point de reprise. Elles partent du passage sélectionné, sinon du milieu de la
carte.

Les touches fléchées du clavier mènent au passage suivant dans leur direction, et la
barre d’espace à celui où conduit le tout premier choix. Échap ferme le passage où vous
êtes. Avec la touche Maj ou Ctrl enfoncée, les flèches déplacent la carte ; si aucun
passage n’est sélectionné, elles la déplacent même sans cette touche. Faites glisser la souris sur une zone vide de la carte pour tracer un cadre qui sélectionne les passages qu’il touche, en plus de ceux déjà sélectionnés avec Ctrl (⌘) ; faites glisser avec Maj ou le bouton du milieu pour déplacer la carte. Sur un écran tactile, le doigt la déplace. Un double clic sur
une zone vide de la carte fait un zoom avant, et avec Maj un zoom arrière.

Double-cliquez sur un passage de la carte : il s’ouvre dans sa propre fenêtre. Cela marche aussi avec les noms à côté d’une ligne sélectionnée, qui sont les deux passages qu’elle relie. Avec Ctrl
enfoncée (⌘ sur un Mac), il s’ouvre en remplaçant l’actuel ; *Retour*, au-dessus du
texte, ramène alors au précédent. *Ouvrir les passages dans de nouvelles fenêtres*, dans
le menu de l’engrenage en haut à droite, inverse les deux. Dans un
texte, cliquez avec Ctrl ou ⌘ enfoncée sur le nom où mène un lien : ce passage s’ouvre
là où ce réglage l’indique, ou à l’inverse avec Alt (⌥) en plus. Un clic avec Alt (⌥)
seule copie le nom. *Copier le titre*, dans
le champ du titre et dans la barre de la carte, copie le titre du passage. Le curseur *Opacité* des fenêtres et des panneaux et
l’aide se trouvent aussi dans ce menu. La langue est à côté, dans le menu du compte. Faites glisser le bord
d’une fenêtre, côté carte, pour changer sa largeur ; un double-clic lui donne la plus grande largeur possible, un autre rétablit la dernière. La carte reste en place. *Voir dans l’arbre de l’histoire*, au-dessus du
texte, amène la carte jusqu’au passage. *Ce qui mène ici* montre les passages qui ont un
lien vers celui-ci : cliquez sur l’un d’eux pour y aller, ou sur la
corbeille à côté pour supprimer son lien. Le repère à côté le montre sur la carte. Dans la liste, Entrée ouvre un passage et Espace le montre sur la carte. La barre de la carte a aussi ce bouton ; dans sa liste, le crayon ouvre le passage.
Son + crée tout près un nouveau passage déjà relié. Le menu *Point de reprise* fait commencer ou finir l’histoire à ce passage,
ou y ajoute un point de reprise. *Relier* crée un lien vers un
autre passage, ou change celui où se trouve le curseur : tapez quelques lettres d’un
nom, puis Tab pour compléter avec la proposition du haut. Ou survolez un passage de la carte
avec la souris, et faites glisser le point qui apparaît dessous jusqu’au passage où il mène, ou cliquez sur le point, puis sur ce passage. Sous le texte, *Choix* → *Une
seule réponse, puis la ligne suivante* écrit une ligne `You:` : un seul bouton, sans
nouveau passage.

Le correcteur orthographique du navigateur souligne les mots qu’il ne connaît pas, dans
la langue de l’histoire. Il marque aussi les noms et les commandes.

| Raccourci | Sur un Mac | Effet |
|---|---|---|
| **Général** | | |
| Ctrl+O | ⌘O | Ouvre *Mes histoires* |
| Ctrl+C | ⌃C | Ouvre les personnages ; si du texte est sélectionné, le copie |
| Ctrl+V | ⌘V | Ouvre les variables |
| Ctrl+M | ⌃M | Ouvre les images, les sons et les vidéos |
| Ctrl+F | ⌘F | Ouvre la recherche |
| Ctrl+P ou Maj+P | ⌘P ou ⇧P | Affiche ou masque l’aperçu |
| Ctrl+E | ⌘E | Exporte la page web |
| Ctrl | ⌘ | Maintenir pour inverser la préférence « nouvelles fenêtres » à l’ouverture d’un passage |
| **Carte** | | |
| Alt+N | ⌃N | Crée un nouveau passage |
| Enter | Enter | Ouvrir le passage sélectionné, ou les deux passages d’une ligne |
| Alt+↑ ou Début | ⌘↑ ou Début | Va au début de l’histoire |
| Alt+↓ ou Fin | ⌘↓ ou Fin | Va à la fin la plus éloignée accessible depuis le passage |
| Alt+←, Alt+→ ou Page préc., Page suiv. | ⌘←, ⌘→ ou Page préc., Page suiv. | Va au point commun ou de reprise précédent ou suivant |
| Maj ou Ctrl avec les flèches | ⇧ ou ⌃ avec les flèches | Déplacer le canevas |
| Glisser | Glisser | Sélectionner les passages dans un cadre |
| Maj+glisser ou glisser avec le bouton du milieu | ⇧ glisser ou glisser avec le bouton du milieu | Déplacer le canevas |
| Ctrl+Z | ⌘Z | Annuler |
| Ctrl+Y ou Ctrl+Maj+Z | ⇧⌘Z | Rétablir |
| Ctrl++, Ctrl+- | ⌘+, ⌘- | Zoom avant ou arrière sur la carte |
| Ctrl+0 | ⌘0 | Ajuste à la fenêtre |
| Ctrl+défilement | ⌘ défilement | Zoom avant ou arrière |
| Maj+double-clic | ⇧ double-clic | Zoom arrière, sur la carte vide |
| Ctrl+clic | ⌘ clic | Sélectionner plusieurs passages |
| **Passage** | | |
| Ctrl+S | ⌘S | Joue à partir du passage |
| Ctrl+L | ⌘L | Relie le passage à un autre |
| Ctrl+R ou Ctrl+E | ⌃R ou ⌘E | Basculer entre le titre et le texte ; Entrée ou Tab dans le titre mène au texte |
| Alt+T | ⌃T | Basculer entre le passage et la carte |
| Ctrl+B, I | ⌘B, I | Met en gras ou en italique les mots sélectionnés, ou le mot où se trouve le curseur |
| Ctrl+Maj+X | ⇧⌘X | Les barre |
| Début, Fin | Début, Fin | Vont aux deux bouts de la ligne, même si elle occupe plusieurs rangées |
| Esc | Esc | Ferme le passage |
| Tab, Maj+Tab | Tab, ⇧Tab | Va au passage ouvert suivant ou précédent |
| Ctrl+glisser | ⌘ glisser | Déplacer le passage, le panneau ou l’aperçu |
| Ctrl+clic | ⌘ clic | Ouvrir le passage cible |
| Alt+clic | ⌥ clic | Copier la cible du lien |
| Ctrl+Alt+clic | ⌥⌘ clic | Ouvrir la cible du lien, en inversant « Ouvrir les passages dans de nouvelles fenêtres » |

Chaque nouveau passage prend la couleur suivante de la palette. *Taille et couleur* lui
en donne une autre. Les fins sont toujours noires, et le noir leur est réservé.

## Enregistrer une histoire et l’emporter ailleurs

- Vos histoires sont gardées dans votre navigateur pendant que vous écrivez, et, quand
  vous êtes connecté, aussi dans votre compte. *Exporter le projet (zip)*, dans le menu,
  en enregistre une dans un fichier, avec ses images et ses sons ; *Importer* l’ouvre
  sur un autre ordinateur.
- *Mes histoires* montre les histoires de ce navigateur et, quand vous êtes connecté,
  les autres que vous avez publiées, pour les continuer sur un autre ordinateur ou après
  la perte des données du navigateur. Publiée à nouveau, une histoire garde son lien. Si
  vous avez publié une version plus récente depuis un autre ordinateur, c’est elle qui
  s’ouvre. Si ce navigateur a aussi des modifications non publiées, vous choisissez, et
  rien n’est perdu : la version de la bibliothèque s’ouvre à côté de la vôtre, qui reste
  dans *Mes histoires*.
- Tant que vous êtes connecté, chaque histoire de *Mes histoires* est aussi gardée dans
  votre compte, peu après chaque modification. Votre navigateur la chiffre d’abord avec
  une clé que seules vos clés d’accès ouvrent : personne d’autre ne peut la lire. Le
  nuage à côté d’une histoire montre si votre compte l’a telle qu’ici ; appuyez dessus
  pour ne plus synchroniser cette histoire, ou pour recommencer. Sur vos autres
  appareils, l’histoire est aussi dans *Mes histoires*. Si vous l’avez modifiée sur deux
  appareils avant qu’ils se synchronisent, l’éditeur demande quelle version garder, ou
  les deux. L’icône à côté de l’engrenage, en haut à droite, montre où se trouve
  l’histoire ouverte : une disquette, dans ce navigateur seulement ; un nuage avec une
  coche, dans votre compte aussi.
- Une histoire supprimée sur un appareil disparaît de tous, et vous pouvez la rétablir
  pendant 30 jours, sous *Supprimées* dans *Mes histoires*. Un compte contient jusqu’à
  100 Mo, une histoire jusqu’à 25 Mo. À la déconnexion, l’éditeur demande si vos
  histoires doivent quitter ce navigateur, et nomme celles qui manquent dans votre
  compte.
- En cas d’accident, l’éditeur garde d’anciennes versions de chaque histoire : quand quelque
  chose change, au plus une fois par heure, il met de côté l’histoire telle qu’elle était,
  avec ses images et ses sons. Dans *Mes histoires*, l’horloge avec une flèche à côté d’une
  histoire les affiche. En ouvrir une laisse l’histoire telle qu’elle est maintenant ; si vous
  modifiez l’ancienne, elle devient une histoire à part. *Revenir à cette version* en refait
  l’histoire, et celle qu’elle remplace rejoint les anciennes versions. Chacune reste une
  semaine, puis la dernière de chaque jour, jusqu’à 200. Elles sont seulement dans le
  navigateur où vous avez écrit, et disparaissent quand vous y supprimez l’histoire
  ou choisissez *Supprimer les copies locales* à la déconnexion.
- *Importer* ouvre tout ce que produit l’éditeur : le zip du projet, un fichier `.twee`
  (même s’il vient de Twine ou d’un éditeur de texte), une page web exportée (`.html`)
  et l’appli Android (`.apk`) d’une histoire. *Exporter en Twee* donne un fichier pour
  Twine, qui montre les passages là où vous les avez laissés.
- *Exporter en page web* donne un seul fichier `.html` qui contient le lecteur,
  l’histoire, ses images et ses sons. Il s’ouvre d’un double-clic, sans connexion, et
  marche chez tous les hébergeurs web et sur les sites de jeux. Le menu indique sa
  taille. S’il y a beaucoup de vidéo, publiez plutôt l’histoire : une page doit se
  charger en entier avant que l’histoire commence.
- Les images, sons et vidéos que l’histoire n’utilise pas ne sont que dans le zip du
  projet, avec un avertissement sur leur taille. La page web, l’appli et l’histoire
  publiée ne les contiennent pas. *Supprimer les médias inutilisés*, dans le panneau des
  images et sons, les efface.

## Les notes de test

*Notes de test*, dans le menu, sert à inviter les personnes qui testent et à voir ce
qu’elles ont écrit. Publiez l’histoire, *Non répertoriée* si vous voulez, et
connectez-vous. Indiquez pour qui est le lien, appuyez sur *Créer un lien de test* et
envoyez-le : chaque personne ou groupe peut avoir son propre lien, jusqu’à 50 par
histoire.

Le lien ouvre l’histoire dans le navigateur avec le *Mode test* activé. On touche un
message pour écrire une note, sans avoir besoin de compte. La note vous parvient avec le
nom du lien, son passage, le message et les variables à ce moment-là. Écrite sans
connexion, elle est envoyée plus tard. Chacun peut modifier ou supprimer ses notes, dans
l’histoire ou sous *Notes* dans les réglages du lecteur.

Les passages qui ont des notes sont marqués sur la carte. *Terminé* retire une note de
la liste, et *Rétablir la dernière note terminée* annule ce retrait ; elle est
supprimée au bout de 30 jours. *Désactiver* met fin à un lien et garde ses notes.
Personne d’autre que vous ne peut lire les notes, et elles ne font jamais partie de
l’histoire publiée.

## Les histoires Twee ordinaires

On peut aussi importer une histoire Twee sans discussion, faite seulement de lignes et
de liens. L’aperçu la joue comme le fait le lecteur : ses lignes à gauche, vos réponses
à droite. Pour la publier, ajoutez d’abord une ligne `[chat Alice]` : les histoires
publiées sont racontées dans des discussions.

## Côte à côte

Dans une fenêtre large, plusieurs passages peuvent rester ouverts à la fois. Ils se
placent sur les bords pour laisser voir le milieu de la carte tant que la place le
permet, et se resserrent à partir du troisième. Faites-en glisser un sur le côté, par
son nom ou sa barre d’outils : relâchez, et il se place au plus près. Si un passage s’y
trouve, les deux échangent leurs places. Avec Ctrl (⌘), un passage ou un panneau se
déplace en le saisissant n’importe où, même par son texte. Un contour montre où il va se placer.

Le tout premier s’ouvre à gauche, le suivant à droite, et ainsi de suite vers le milieu.
L’aperçu en direct est lui aussi une fenêtre, à droite tant que vous ne la déplacez pas.
Faites-la glisser par le bord supérieur ou inférieur du téléphone, ou n’importe où avec Ctrl (⌘),
vers le bord gauche ou droit de la carte ; ce navigateur retient votre choix.

Tirez le bord de l’aperçu côté carte pour changer sa largeur, juste en dessous pour sa
hauteur, ou le coin pour les deux. Le téléphone prend cette forme, et un double clic sur
un bord rétablit la taille habituelle. Pincez-le avec deux doigts pour changer sa taille
sans changer sa forme.

Une fenêtre a la hauteur de son texte, avec un peu d’espace libre en dessous. Si deux
tiennent ainsi, elles se placent l’une sous l’autre ; quand l’espace libre s’épuise,
l’une se décale sur le côté.

Un passage peut aussi se placer sous l’aperçu : il s’y ouvre quand la place suffit, ou
faites-le glisser dessous, et l’aperçu rétrécit pour lui.

## Les panneaux

Les cinq boutons groupés à part dans la barre du haut ouvrent et ferment *Rechercher*,
*Personnages*, *Images et sons*, *Variables* et l’aperçu en direct. Tous peuvent rester
ouverts ensemble : chacun est aussi haut que son contenu, et ils se rangent d’eux-mêmes
à droite, les uns sous les autres et en colonnes. Si la place manque, celui qui était
ouvert avant les autres se ferme. Sur un téléphone, un seul est ouvert à la fois.

Faites glisser un panneau par son titre, ou par l’espace au-dessus, pour le placer ailleurs : sous un autre, à la
place d’un autre ou contre le bord gauche ou droit de la carte. Il s’y rouvre tant que vous ne
fermez pas l’histoire.

Dans *Personnages* et *Variables*, le bouton en forme de flèche insère l’élément dans le
passage ouvert : un personnage sur une nouvelle ligne, prête pour ses paroles, une
variable sous la forme `$name` à l’endroit du curseur. Le bouton voisin copie le nom.

Les autres panneaux, comme *Thème*, s’affichent là aussi. Chacun se ferme avec sa croix
(×). Un clic sur une zone vide de la carte ferme aussi un tel panneau, mais ne touche ni
à ces cinq-là ni aux passages ouverts.

Le résultat désigné à la souris ou avec les flèches s’illumine sur la carte.
Cliquez sur un passage trouvé par la recherche et la carte le montre, comme le fait le
bouton d’à côté ; un double-clic l’ouvre. Au clavier, Espace le montre et Entrée l’ouvre.

## Sur téléphone ou tablette

Touchez un passage pour le sélectionner, puis faites-le glisser pour le déplacer ;
touchez-le deux fois pour l’ouvrir. Ou gardez le doigt sur n’importe quel passage et
faites-le glisser aussitôt ; levez le doigt sans glisser, et il est sélectionné avec les
autres. Un doigt déplace la carte, deux doigts zooment.
Quand le clavier est ouvert, le passage se réduit à la place au-dessus, pour que les
boutons sous le texte restent visibles. La barre en bas de la carte est alors masquée.

## Le thème

*Thème* règle les couleurs, les polices et les sons, qu’[un fichier de
thème](looks.md#a-theme-file) permet de reprendre dans une autre histoire.

*Infos*, dans le menu, contient le titre, la vignette, les tags et la langue de l’histoire, ainsi
que ses [réglages](chat-format.md#settings) : rappels, statut occupé, etc. Une image
nommée `icon`, ajoutée dans *Images et sons*, devient la vignette.
