# Apparence

[English](../looks.md) · [中文](../zh/looks.md) · **Français** · [Deutsch](../de/looks.md) · [Español](../es/looks.md) · [日本語](../ja/looks.md) · [한국어](../ko/looks.md) · [Русский](../ru/looks.md)

À quoi peut ressembler une histoire dans le [lecteur](player.md), sur le web et dans
l’appli Android : [un habillage](#a-skin) pour commencer, ses propres couleurs et
sons et, pour aller plus loin, [une feuille de style](#a-style-sheet). Toutes les pages
sont dans l’[index](README.md).

<a id="a-skin"></a>

## Un habillage

Ces réglages, dans `StorySettings` ou sous forme de tags en haut d’un fichier ink,
donnent à l’histoire sa propre apparence dans le [lecteur](player.md). Ils sont tous
facultatifs :

```
skin: default
skin name: Serre
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| Réglage | Ce que c’est |
|---|---|
| `skin` | L’habillage de départ de l’histoire : `default`, `bubblegum`, `paper`, `wildflower`, `nightgarden`, `neon`, `terminal`, `riot`, `brick`, `orbit`, `walnut`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim` ou `xitter`. Tout autre nom donne celui par défaut |
| `lock skin` | `off` : on peut choisir un autre habillage, et une appli ou une page créée avec l’histoire les contient tous ; sinon, l’habillage reste celui de l’histoire ([Verrouiller l’habillage](#lock-the-skin)) |
| `mode` | L’aspect de l’histoire tant que le *Mode nuit* du lecteur est sur *auto*, comme au départ. `light` ou `dark` : toujours clair ou toujours sombre. Sans ce réglage, l’histoire suit l’appareil |
| `skin name` | En fait l’habillage propre à l’histoire, listé sous ce nom à côté des autres. Les réglages ci-dessous le font aussi, sous le titre de l’histoire si ce nom manque. C’est `skin` avec leurs changements |
| `light NOM`, `dark NOM` | Une des couleurs ci-dessous, pour le mode clair ou sombre : `rgb` ou `rrggbb`, sans `#`, qui commence un tag en ink |
| `bubbles`, `pictures` | Les coins des messages et des photos de profil : `round`, `soft` ou `square` |
| `text font`, `title font` | WOFF2, WOFF, TTF ou OTF, 2 Mo au plus |
| `message sound`, `sent sound`, `choice sound` | Pour un message qui arrive, un message envoyé et des choix qui apparaissent : MP3, 2 Mo au plus. Avec un `message sound`, le réglage *Sons des messages* est activé au départ : on entend les messages et les notifications. Sans lui, ce réglage n’apparaît pas et ils sont muets |
| `layout` | `log` : une seule colonne de texte au lieu de la liste des discussions, sans en-tête, avec les choix en dessous. Les messages de toutes les discussions y sont, dans l’ordre : cela convient à une histoire avec une seule discussion |

Les couleurs : `background`, `panel`, `text`, `muted` (petit texte), `line`, `button`,
`bubble` et `bubble text` (les messages des autres), `mine` et `mine text` (ceux de la
personne qui lit), `accent` et `accent text` (boutons, repères), `active` (liens,
personnes en ligne), `wait` et `wait text` (la carte d’une attente).

Les polices et les sons sont lus dans `media` seulement. Un réglage inutilisable est
ignoré, avec une note à l’ouverture de l’histoire, et `storyengine check` le signale. L’histoire
s’affiche avec cet habillage, sauf si elle permet d’en [choisir un
autre](#lock-the-skin). Les photos des personnages sont dans les [lignes `[profile
…]`](chat-format.md#messages-and-bracket-lines).

<a id="lock-the-skin"></a>

## Verrouiller l’habillage

Une histoire garde son habillage de départ : les réglages du lecteur n’ont pas *Thème*, et
un habillage choisi auparavant n’est pas utilisé. Cela vaut aussi pour les couleurs de
l’histoire et `skin.css`, qui s’ajoutent à `skin`, et pour le `mode` éventuel : les
réglages n’ont alors pas *Mode nuit* non plus. `lock skin: off` permet de choisir un autre
habillage. Dans l’éditeur, c’est *Permettre de changer le thème (fichiers plus lourds)*, sous *Thème*.

```
skin: neon
lock skin: off
```

Un lien qui finit par `?look=neon` ouvre quand même une histoire en ligne avec cet
habillage ; `lock skin: on` empêche cela aussi.

Une appli Android d’une histoire, créée sur le site ou avec
[`mobile/build.sh`](../../../mobile/README.md), une page web exportée de l’éditeur et
une page créée avec `node scripts/storyonly.js web/player.html DOSSIER_HISTOIRE` ne
contiennent que l’habillage de l’histoire, ce qui allège la page du lecteur d’environ un
quart ; avec `lock skin: off`, elles les contiennent tous. Avec plusieurs langues, chaque
fichier doit avoir le même `skin`, sinon tous restent. Une page publiée par Twine et une
page de la bibliothèque d’histoires contiennent toujours tous les habillages, mais ne
montrent que celui de l’histoire.

<a id="a-style-sheet"></a>

## Une feuille de style

Un fichier nommé `skin.css`, de 256 Ko au plus, dans `media` ou à côté de l’histoire, lui
donne son propre habillage avec cette feuille de style : elle peut alors ne plus du tout
ressembler à une messagerie. Aucun réglage ne le nomme : il est utilisé s’il est là,
celui de `media` s’il y en a deux, par toutes les histoires du dossier. [Un
exemple](../../../testdata/field-notes) est une page de carnet. Il s’ajoute à `skin` ; un
autre habillage choisi dans les réglages s’affiche sans lui. Les images et les polices
qu’il utilise sont dans `media`. Sans `skin.css`, un passage Twee marqué du tag
`stylesheet`, où Twine garde la sienne, est utilisé. Ses règles dans `@media
(prefers-color-scheme: dark)` suivent le *Mode nuit* du lecteur et le `mode` de
l’histoire.

Ces classes sont les parties qu’elle peut mettre en forme, et elles resteront. Les
balises et les attributs marchent aussi, mais seuls ceux d’ici sont garantis :

| Classe | Ce que c’est |
|---|---|
| `.story` | Tout l’écran |
| `.chats`, `.chat-row` | La liste des discussions, et l’une d’elles |
| `.title`, `.search`, `.buttons` | Au-dessus de la liste : le titre de l’histoire, le champ de recherche et les boutons des discussions, de la recherche et des réglages |
| `.filters` | Les boutons pour toutes les discussions, les non lues et les groupes, à partir de quatre discussions |
| `.people` | Une rangée de visages, qui ouvrent chacun leur discussion, à partir de cinq discussions |
| `.chat`, `.header` | La discussion ouverte, et sa ligne du haut avec le nom |
| `.scroll`, `.messages` | Ce qui défile dans la discussion, et la colonne de messages qu’elle contient |
| `.turn`, `.turn-body` | Des messages à la suite d’une même personne, avec sa photo ; et sans elle |
| `.message` | Un message, ou une ligne de l’histoire : `data-from` vaut `me`, `other` ou `notice`, `data-name` est l’expéditeur, et `data-kind` vaut `say`, `picture`, `video`, `voice`, `location`, `typing`, `status` ou `gap` |
| `.name`, `.photo` | Le nom de l’expéditeur, et une image ou une vidéo, dans un message. Le nom est là dans toutes les discussions, même au-dessus des messages de la personne qui lit, mais il ne s’affiche que pour les autres, dans un groupe |
| `.sent` | Un mot sous le dernier message envoyé |
| `.intro` | Une carte en haut d’une discussion : le visage, le nom et la bio |
| `.face` | Une photo de profil, où qu’elle soit |
| `.typing` | Les points de quelqu’un qui écrit |
| `.choices`, `.question` | Ce qui est sous les messages, et le titre de la fin |
| `.choice` | Un choix |
| `.answer` | Le champ d’une réponse écrite. Si l’histoire a des `[ask …]`, gardez-le visible |
| `.wait` | La carte d’une attente |
| `.ending` | Les boutons après une fin |
| `.profile`, `.profile-photo`, `.bio` | La page d’un profil, sa photo et son texte |

Tous les habillages ne montrent pas `.search`, `.filters`, `.people`, `.name`, `.sent`
et `.intro` : `display: block` ou `flex` en fait apparaître un, `none` le cache. Les
habillages sont eux-mêmes des feuilles de style de ce genre, un bloc chacun dans [le
lecteur](../../../web/player.html), et de bons points de départ ; ils utilisent les noms
que la page donne à ses parties.

Sur un ordinateur ou une tablette, une histoire hébergée sur campfires.ink, comme dans sa
bibliothèque d’histoires, s’affiche dans un téléphone. Ces classes en sont les parties,
pour des règles à elles, et rien d’autre dans le lecteur ne les utilise :

| Classe | Ce que c’est |
|---|---|
| `.phone` | Le téléphone. `--pt`, `--pr`, `--pb` et `--pl` disent de combien sa coque dépasse l’écran en haut, à droite, en bas et à gauche, `--case` et `--glass` les coins de la coque et de l’écran, et `--wide` et `--tall` la taille maximale de l’écran (de 320 à 440 pixels de large) |
| `.phone-case` | Ce qui est dessiné de la coque, sous l’écran. `::before` et `::after` peuvent la compléter |
| `.phone-screen` | Le bord de l’écran |
| `.phone-room` | Ce qu’on voit derrière le téléphone |

Elles ne peuvent ni cacher ni couvrir l’écran. Sur téléphone, l’écran est seul. Le
téléphone est au départ celui du `skin` auquel la feuille s’ajoute. Ces habillages ont le
leur :

| Habillage | Son téléphone |
|---|---|
| `bubblegum` | Un téléphone à clapet rose, avec des touches en gelée et un pendentif |
| `paper` | Une simple feuille de céramique blanche : le plus sobre |
| `wildflower` | De la porcelaine peinte de coquelicots, de bleuets et de marguerites |
| `nightgarden` | De la laque noire aux pivoines dorées, sous une grande lune |
| `neon` | Un baladeur des années 80, avec poignées et sangle ; des palmiers et une grille, de nuit |
| `terminal` | Un terminal informatique beige : ambre le jour, vert la nuit |
| `riot` | Punk : peinture écaillée, ruban adhésif, clous et affiches déchirées |
| `brick` | Un téléphone des années 90, avec antenne, touches et écran d’une seule couleur |
| `orbit` | Une plaque de verre sur une arête en titane, au-dessus d’une planète |
| `walnut` | Une chaîne hi-fi des années 70 en noyer, avec un cadran et deux vumètres |

Les neuf autres ont un téléphone fin à leurs couleurs, devant un décor flou. Avec l’un
de ces neuf, une histoire qui a ses propres couleurs ou sa propre feuille de style
reçoit plutôt un téléphone sombre tout simple :

| Habillage | Derrière son téléphone |
|---|---|
| `default` | Un campement au bord d’un lac ; la nuit, le feu brûle |
| `umessage` | Un bureau bien rangé près d’une fenêtre, avec un café glacé et une grande plante |
| `whazzup` | Une cuisine familiale, avec du thé, des fruits et des dessins sur le frigo |
| `bookface` | Un salon où un chat dort dans le fauteuil |
| `instasham` | Un coin arrangé pour les photos, et le désordre à côté |
| `wegossip` | Une table à thé au-dessus d’une ville chinoise, avec de la pastèque |
| `crapchat` | Une chambre d’ado, avec le logo de l’habillage en peluche |
| `telegrim` | Un bureau sous les combles, au-dessus de toits enneigés, avec des avions en papier |
| `xitter` | Un bureau de rédaction, avec l’oiseau de l’habillage en peluche |

Les couleurs sont disponibles sous la forme `var(--background)`, `var(--bubble-text)`,
etc., avec un `-` pour chaque espace. Sur un habillage autre que `default`, certaines
règles ont besoin de `!important`. Une règle peut porter sur les classes ci-dessus, dans
`@media` ou `@supports` ou en dehors, et `@keyframes` et `@font-face` marchent ; une règle
dans une autre règle ne marche pas. On nomme un fichier comme dans `url(stars.png)` : une
image, ou une police pour `@font-face`.

Tout le reste est ignoré, avec une note à l’ouverture de l’histoire : `@import`, les
adresses web, `data:`, `image-set()`, et les classes et identifiants absents de cette
page. Tout le monde peut écrire un fichier d’histoire : sa feuille de style ne peut donc
ni contacter un autre ordinateur, qui en saurait trop sur la personne qui lit, ni changer
ou couvrir ce qui n’est pas à l’histoire. Les réglages restent toujours accessibles, en
haut à droite.

<a id="a-theme-file"></a>

## Un fichier de thème

*Exporter le thème*, dans [l’éditeur](https://campfires.ink/fr/write/), crée un zip qui
donne la même apparence à une autre histoire, et *Importer un thème* en lit un :

- `theme.txt` : les réglages d’[un habillage](#a-skin) que possède l’histoire, un par
  ligne, `nom: valeur`.
- `skin.css` : sa feuille de style, si elle en a une.
- Les polices, sons et images que nomment ces fichiers.

Seul l’éditeur le lit. Pour une histoire écrite sans l’éditeur, copiez les lignes de
`theme.txt` dans `StorySettings` et les autres fichiers dans `media`.
