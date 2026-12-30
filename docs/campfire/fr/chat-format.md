# Le format des discussions

[English](../chat-format.md) · [中文](../zh/chat-format.md) · **Français** · [Deutsch](../de/chat-format.md) · [Español](../es/chat-format.md) · [日本語](../ja/chat-format.md) · [한국어](../ko/chat-format.md) · [Русский](../ru/chat-format.md)

Une histoire racontée comme une discussion : chaque ligne est un message, `Alice: texte`,
ou une ligne entre crochets pour le reste, une image, une attente, une fin. Les lignes sont
les mêmes en Twee, donc dans Twine, et en [ink](https://www.inklestudios.com/ink/), donc
dans Inky. Pour une première histoire, [ce guide](first-story.md) est plus court.

Toutes les pages sont dans l’[index](README.md). L’aspect d’une histoire est dans
[Apparence](looks.md), et les autres langues dans [Traductions](translations.md).

Une histoire Twee est une histoire par messages si une de ses lignes ouvre une discussion :
`[chat Alice]` ou `[group Voisins: Alice, Bob]`. Le champ standard pour le format d’une
histoire, `"format": "campfire"` dans son `StoryData`, l’indique aussi : Twine l’écrit tout
seul dans une histoire créée avec [notre format](twine.md), et une histoire sans ce champ se
lit exactement pareil.

```
:: StoryTitle
Balade nocturne

:: Start
[chat Alice]
[day Jour 1, le soir]
Alice: Tu dors ?
[picture gate.png: Regarde ça !]
[[Sûrement un hérisson]]
[[Jette un œil|Dehors]]

:: Sûrement un hérisson
Alice: Sa lanterne est allumée, pourtant.
[Alice dort 8h]
[ending Une nuit calme: Rien à signaler.]

:: Dehors
Alice: Ne raccroche pas.
[[Je reste en ligne|Portail]]

:: Portail
[wait 25m]
[group Gardiens du jardin: Alice, Bob]
Bob: Qui a laissé le portail ouvert ?
[ending Trois gardiens]
```

En ink, les réglages sont des tags en haut du fichier, et `title` est le titre. Là aussi,
c’est une histoire par messages dès qu’une ligne ouvre une discussion :

```
# title: Balade nocturne

[chat Alice]
Alice: Tu dors ?
* [Sûrement un hérisson] -> calme
* [Jette un œil] -> dehors

== calme
Alice: Sa lanterne est allumée, pourtant.
[ending Une nuit calme: Rien à signaler.]
-> END

== dehors
Alice: Ne raccroche pas.
* [Je reste en ligne] -> portail

== portail
[ending Trois gardiens]
-> END
```

<a id="messages-and-bracket-lines"></a>

## Les messages et les lignes entre crochets

| Ligne | Ce qu’elle fait |
|---|---|
| `Alice: Tu dors ?` | Un message. Un nom est celui d’un personnage seulement si une ligne `chat`, `group` ou `joined`, n’importe où dans l’histoire, le contient ; devant tout autre nom, la ligne est du texte. L’espace après le deux-points est facultatif, et une ligne où rien ne le suit, par exemple si sa variable est vide, n’est pas envoyée |
| `You: J’ai la lampe.` | Un message de la personne qui lit : un seul bouton avec ces mots. Une fois touché, l’histoire continue à la ligne suivante. `You: Oui^Oui, je l’ai.` affiche les mots avant le `^` et envoie ceux qui le suivent. Une image, `You: [picture me.png]`, ou un lieu conviennent aussi, mais ni un message vocal ni une vidéo. Si une ligne `chat`, `group` ou `joined` nomme un personnage appelé You, le message est de lui |
| `[picture gate.png]`, `[picture gate.png: Regarde !]` | Une image et sa légende. Elle vient de la dernière personne qui a parlé ou, après un nom (`Bob: [picture gate.png]`), de celle-ci ; de même pour les trois suivantes. |
| `[voice steps.mp3]`, `[voice steps.mp3: J’entends des pas]` | Un message vocal et ses paroles. Le lecteur les affiche en dessous |
| `[video fox.mp4]` | Une vidéo ; elle peut avoir une légende, comme une image |
| `[location Portail nord]` | Un lieu sur la carte |
| `[chat Alice]` | La suite est dans la discussion privée avec Alice |
| `[group Gardiens du jardin: Alice, Bob]` | La suite est dans ce groupe, avec ces personnes. Plus tard, `[group Gardiens du jardin]` y revient |
| `[Bob joined]`, `[Bob left]` | Quelqu’un entre dans le groupe ou le quitte. Dans une discussion privée, une telle ligne est ignorée, et la vérification le signale |
| `[wait 8s]` | Une attente. À partir de 30 secondes, dans une discussion privée, elle affiche `[Alice n’est pas disponible]` : voir *La ligne d’une attente* |
| `[Alice dort 8h]` | Un statut à vous, affiché pendant l’attente : les mots de votre choix, avec une durée à la fin. Dans une discussion privée, un simple `[wait …]` dit déjà « n’est pas disponible » ; dans un groupe, écrivez `[Alice n’est pas disponible 25m]` |
| `[Alice est hors ligne]`, `[Alice n’est pas disponible]` | Un statut sans durée : affiché, sans attente, dans une discussion privée ou un groupe |
| `[day Jour 2, le soir]` | Un nouveau jour, affiché, et un point de reprise de ce nom |
| `[time 21:14]`, `[skip 3h]` | Règle l’horloge de l’histoire, ou l’avance, sans attente. Les attentes l’avancent aussi |
| `[ask animal Quel nom pour le hérisson ?]` | Pose une question à réponse libre, gardée dans `$animal` (en ink, `animal`) |
| `[music chase.mp3]`, `[music chase.mp3 once]` | À partir d’ici, cette musique joue en boucle ; ou une fois, puis la musique précédente reprend |
| `[music off]` | Plus de musique à partir d’ici |
| `[sound door.mp3]` | Un effet sonore, entendu une fois quand l’histoire arrive ici, par-dessus la musique, qui continue. Rien ne s’affiche |
| `[profile Alice alice.png: S’occupe du jardin.]` | Ce que montre à partir d’ici le profil d’une personne ou d’un groupe, dans un lecteur qui a des profils : l’image, le texte après le deux-points, ou les deux. Ce qu’une ligne ne nomme pas reste tel quel : `[profile Alice night.png]` ne change que l’image ; `[profile Alice:]` efface le texte. Dès qu’Alice a écrit dans l’histoire, chaque ligne de ce genre envoie aussi *[Alice a mis à jour son profil]* ; avant, elle ne dit rien, puisque c’est son profil de départ. Celle d’un groupe ne l’envoie jamais. Un nom qui n’est ni celui d’un groupe ni celui d’un personnage de l’histoire n’a pas de profil : la ligne s’affiche alors comme un statut |
| `[checkpoint Le portail]` | Un endroit de plus où revenir après une fin |
| `[ending Toujours là: Personne n’a rien su.]` | Une fin : son titre et ses derniers mots, s’il y en a |

- **Les durées** s’écrivent `5s`, `20m`, `3h`, `1h30m`, `1d`, jusqu’à 30 jours.
- **La ligne d’une attente** nomme la personne de la discussion privée ; un groupe n’en
  affiche pas, sauf si vous y écrivez un statut. Elle est dans la langue de l’histoire,
  d’après la fin du nom de fichier (`_de`), ou en anglais sans cela. Un statut affiché
  depuis son dernier message, comme `[Alice est hors ligne]`, en tient lieu. Dans
  `StorySettings`, `busy: own only` n’en affiche aucune, et `busy: every delay` en affiche
  une aussi pour les attentes plus courtes.
- **Gras, italique et barré** sont ceux de Markdown : `**gras**` ou `__gras__`,
  `*italique*` ou `_italique_`, `~~barré~~`. Ils marchent dans les messages, les légendes,
  les lignes système et les derniers mots d’une fin ; un bouton affiche son texte sans les
  signes. Les signes touchent les mots mis en forme, au début du premier et à la fin du
  dernier : `2*3*4` et `nom_de_fichier` restent donc tels quels. Les balises `<b>`, `<i>` et
  `<s>`, chacune refermée, ont le même effet. En ink, une ligne ne peut pas commencer par
  `*` ou `~` (voir [Les caractères à surveiller](#characters-to-take-care-with)) : un nom de
  personnage devant suffit.
- **Effet sonore ou message vocal ?** `[sound …]` est une porte ou le tonnerre qu’on
  entend en lisant ; un enregistrement envoyé dans la discussion est un `[voice …]`. Un
  effet ne joue jamais en retard : ni après une absence, ni en revenant en arrière. Il
  ne prend pas de temps dans l’histoire : ajoutez un `[wait 3s]` s’il doit d’abord se
  terminer. Trois au plus jouent à la fois.
- **Les mots qui commencent une ligne** (`picture`, `chat`, `ending`) sont en anglais dans
  toutes les langues, et en minuscules. Un statut accepte n’importe quelle langue :
  `[plus de réseau 5m]`.
- **Les choix** sont ceux du format : les liens de Twee, les `*` et `+` d’ink. Celui
  qu’on prend est envoyé comme message de la personne qui lit. En Twee, `[[Rentrer^Je
  rentre, il est tard.|Maison]]` affiche les mots avant le `^` et envoie ceux qui le
  suivent. Les crochets d’une réponse écrite deviennent des parenthèses.
- **Un choix unique est aussi un bouton.** `[[Je reste en ligne|Portail]]`, seul lien du
  passage, attend qu’on le touche, comme un `* [Je reste en ligne] -> portail` isolé en
  ink. Un lien sans texte propre, `[[Portail]]`, continue directement s’il est le seul,
  comme `-> portail`. Pour continuer dans le même passage, à la ligne suivante, écrivez
  `You: Je reste en ligne`.
- **Un choix en image :** `[[picture gate.png|Portail]]` en Twee, `* [picture
  gate.png] -> portail` en ink, ou `picture gate.png: Notre portail` avec une légende.
- **Un arrêt sans ligne `[ending]`** ne compte comme une fin que si l’histoire n’a aucune
  ligne `[ending]`.
- **Chaque jour est un point de reprise**, sans ligne pour cela : une fin d’une histoire de
  trois jours propose donc chaque jour suivant. Le jour de départ n’en crée pas : recommencer
  est toujours proposé. `[checkpoint …]` en ajoute d’autres, par exemple avant la dernière
  décision. Juste avant ou après une ligne `[day …]`, il donne seulement un autre nom au
  point de reprise de ce jour.
- **Un retour dans le passé, ou un voyage dans le temps :** `[day …]` accepte n’importe quels
  mots et `[time …]` n’importe quelle heure, même antérieure : `[day Dix ans plus tôt]`, puis
  `[time 09:30]`. La liste des messages suit l’ordre du récit, et ce que retient `[set …]` ne
  change pas.
- **Les rappels** suivent une question sans réponse, au bout de 1 heure, puis de 24, dans un
  groupe aussi. Ils nomment la dernière personne qui a parlé, dans la langue de l’histoire :
  `[Alice attend ta réponse]`. `reminders` ([Les réglages](#settings)) donne d’autres
  délais, ou aucun.
- **En Twee, les variables, les liens qui attendent et d’autres choses encore** marchent
  aussi dans une histoire par messages, et une partie de Twee est ignorée : voir [Aller plus
  loin en Twee](twee.md).

<a id="if-lines-shown-only-sometimes"></a>

## If : des lignes affichées dans certains cas

En Twee, une histoire retient des faits avec `[set …]`, et `[if …]` affiche des lignes, ou
propose des choix, seulement si une condition est vraie. Chacun est seul sur sa ligne :

```
:: Pierre
[set a_cle]
Alice: La clé est dessous.
[[Essayer le portail|Portail]]

:: Portail
[if a_cle]
Alice: Il s’ouvre !
[[Entrer|Jardin]]
[else]
Alice: Fermé.
[end if]
[[Rentrer|Maison]]
```

| Ligne | Ce qu’elle fait |
|---|---|
| `[set a_cle]` | Retient que ce fait est vrai |
| `[set confiance to 3]`, `[set animal to "Rose"]` | Retient un nombre ou du texte ; le texte est entre guillemets droits |
| `[set confiance + 1]`, `[set confiance - 1]` | Ajoute à un nombre, ou en retire. Un nombre jamais défini commence à 0 |
| `[if a_cle]`, `[if not a_cle]` | La suite s’affiche seulement si ce fait est vrai, ou seulement s’il ne l’est pas |
| `[if confiance > 2]`, `[if animal is "Rose"]` | Une comparaison : `is`, `is not`, `>`, `<`, `>=`, `<=`. `and`, `or` et `not` les combinent |
| `[else if confiance > 0]` | Ce qu’on affiche si rien n’était vrai plus haut et que ceci l’est |
| `[else]` | Ce qu’on affiche si rien n’était vrai plus haut |
| `[end if]` | La fin. Chaque `[if …]` en a besoin, dans le même passage |

- **Un nom** se compose de lettres, de chiffres et de `_`, ne commence pas par un chiffre et
  n’a pas d’espace : `a_cle`. La réponse à `[ask animal …]` est gardée dans un nom de ce
  genre, donc `[if animal is "Rose"]` marche. Pour l’afficher dans un message, mettez un `$`
  devant : `Alice: Viens ici, $animal !`
- **Un `[if …]` peut en contenir un autre**, avec son propre `[end if]`.
- Ce sont les `<<if $a_cle>>`, `<<elseif>>`, `<<else>>`, `<<endif>>` et `<<set $a_cle to
  1>>` de SugarCube, qu’on peut toujours écrire, même au milieu d’une ligne. Ceux de Harlowe,
  `(if: $a_cle)[…]`, ne marchent pas.
- En ink, utilisez ceux d’ink : `VAR a_cle = false` en haut, `~ a_cle = true`, et
  `{a_cle: … - else: … }`.

<a id="settings"></a>

## Les réglages

Ce sont des lignes de `StorySettings`, ou des tags en haut d’un fichier ink. L’aspect d’une
histoire se règle là aussi ([Apparence](looks.md)). D’autres, comme `kept`, sont dans [Aller
plus loin en Twee](twee.md). Les trois derniers sont désactivés, sauf avec `on` :

- `reminders: 1h, 24h` : le délai entre une question et chaque rappel, si elle est
  toujours sans réponse : jusqu’à 10 durées d’une minute ou plus, séparées par des
  virgules. `reminders: off` n’en envoie aucun. Ces deux délais sont ceux d’une histoire sans
  cette ligne.
- `music: rain.mp3` : une musique qui tourne en boucle sous toute l’histoire, jusqu’à ce
  qu’une ligne `[music …]` la change.
- `skip delays: on` : aucune attente ne dépasse 5 secondes. L’horloge de l’histoire avance
  tout de même de la durée entière.
- `show countdown: on`, `show time away: on` : pour un lecteur qui montre le temps qui reste
  dans une attente, ou la durée de l’absence.

<a id="files"></a>

## Les fichiers

Une histoire est un fichier Twee ou ink, qui la définit en entier, apparence comprise, et un
dossier `media` avec ses images, messages vocaux, musiques, vidéos et polices. Une autre
langue peut avoir son propre fichier :

```
stories/night-walk/
  night-walk_en.twee      ou night-walk_en.json, exporté d’Inky
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           affiché dans l’histoire allemande à la place de gate.png
    steps.mp3
```

- **Les images**, photos de profil comprises, sont des fichiers PNG ou JPEG de 2 Mo au plus,
  **les messages vocaux** des MP3 de 2 Mo au plus, tout comme **les effets sonores**, **la
  musique** des MP3 de 20 Mo au plus, et **les vidéos** des MP4. Un fichier manquant, trop
  lourd ou d’un autre type est ignoré : sa légende est envoyée seule, ou `[picture]` s’il n’en
  a pas, et une note, ou `storyengine check`, dit pourquoi. Seuls les fichiers de `media` sont
  lus.
- **Depuis Twine**, utilisez *Build → Export As Twee* (Twine 2.6 ou version plus récente). Le
  fichier commence au passage que Twine marque comme départ, ou à `Start` si aucun ne l’est.
  Le format d’histoire choisi dans Twine n’a pas d’importance, car le lecteur joue l’histoire
  lui-même. *Jouer*, *Tester* et *Publier* de Twine connaissent les lignes entre crochets une
  fois [notre format](twine.md) ajouté ; avec tout autre format, ils les affichent comme du
  texte.
- **Depuis Inky**, utilisez *File → Export to JSON*, car un fichier `.ink` ne peut pas être
  lu. Un `.json` qui n’est pas une histoire ink exportée est ignoré. Ce qui marche : nœuds
  (*knots*), sous-nœuds (*stitches*), choix, regroupements (*gathers*), variables, conditions,
  séquences, cycles, mélanges (*shuffles*), `RANDOM` et `SEED_RANDOM` ; les fonctions, tunnels,
  *threads*, listes et fonctions externes ne marchent pas, et `storyengine check` le signale
  dans une histoire qui en contient. Les tirages au hasard suivent les règles d’ink : un mélange
  montre chacune de ses parties une fois avant d’en répéter une, et une lecture rechargée suit le
  même chemin. Les balises de gras, d’italique et de barré (`<b>`, `<i>`, `<s>`) et les codes de
  caractères comme `&amp;` dans une ligne, un choix ou une question s’affichent comme en Twee.
  Entre un fichier Twee et un fichier ink du même nom, c’est le Twee qui est lu.

<a id="characters-to-take-care-with"></a>

## Les caractères à surveiller

Les crochets, les deux-points et les lettres accentuées ne posent aucun souci dans les deux
éditeurs. Dans Twine, une ligne ne peut pas commencer par `::`, et tout ce qui a l’air d’une macro
(`<<`) ou d’un lien (`[[`) en est un. En ink, certains caractères ont leur propre sens ; écrivez
un `\` devant chacun pour l’afficher :

| Dans une ligne | ink le lit comme | Écrivez |
|---|---|---|
| `#` | le début d’un tag, non affiché | `\#` |
| `//` | un commentaire : il coupe une adresse web | `\/\/` |
| `\|` | une faute, sauf dans `{ }` | `\\|` |
| `{`, `}` | du code | `\{`, `\}` |
| `->` | un saut vers un nœud | `\->` |
| `*`, `+`, `-`, `~` en premier caractère | un choix, un regroupement, du code | `\*`, `\+`, `\-`, `\~` |

Une ligne ne peut pas commencer par `==`, `TODO:`, `INCLUDE` ou `VAR`, même avec un `\` ; avec un
nom de personnage devant, elle le peut.

- **Les crochets d’un choix** sont ceux d’ink : `* [Jette un œil]` affiche les mots sur le bouton.
  `* Jette un œil` le fait aussi, et n’est pas envoyé deux fois.
- **La variable d’une réponse** doit être déclarée : `VAR animal = ""` pour
  `[ask animal Quel nom pour le hérisson ?]`.

Un `[ask …]` dont la variable commence par un nombre, `<<set $age = 0>>` dans `StoryInit` ou `VAR
age = 0` en ink, garde un nombre écrit en réponse comme nombre : `$age + 1` fait alors une
addition. En Twee, toute autre réponse est gardée comme texte ; en ink, la variable ne change pas.
La réponse d’un `<<textinput>>` est toujours du texte, comme dans Twine.

## Ce qu’on voit en lisant

Le [lecteur](player.md) montre une liste de discussions et les messages dans des bulles, avec
l’heure de l’histoire à côté ; les images, vidéos et messages vocaux dans la discussion ; les
profils, la musique, les effets sonores et l’apparence de l’histoire ; et, si
l’histoire le demande, le temps qui reste dans une attente et la durée de l’absence.

Pendant la lecture, les choix déjà faits restent fermés. Une fin propose les points de reprise
déjà passés, et de recommencer.

Le même fichier se joue dans un bot, qui n’en reprend qu’une partie : le [README
principal](../../../README.md) dit où c’est expliqué.

## Vérifier une histoire par messages

Le lecteur et l’éditeur signalent les lignes qui semblent mal écrites. `storyengine check` en
trouve davantage. Il fait partie du [programme
`storyengine`](../../../README.md#the-storyengine-program) :

```
storyengine check -v night-walk
```

Il signale ce qui ne peut pas être joué, les passages où rien ne mène et, avec la ligne ou le
nœud :

- un mot qui est sans doute un mot-clé mal écrit (`[pictrue gate.png]`), avec une suggestion, et
  un mot-clé auquel il manque la suite ;
- un `[if …]` sans `[end if]`, et l’inverse ;
- le `(if: …)` de Harlowe, et une histoire faite de messages où aucune ligne n’ouvre de
  discussion ;
- une page web de Twine ou un fichier `.ink`, et ce qu’on doit exporter à la place ;
- un nom de personnage avec rien après son deux-points ;
- `[Bob joined]` ou `[Bob left]` dans une discussion privée, si on les rencontre en 40 parcours de
  l’histoire ;
- en Twee, une ligne après un `[ending]`, jamais atteinte, ou un choix juste avant, jamais
  proposé ;
- une durée qui n’en est pas une, comme dans `[wait 20 min]` ou dans `reminders` ;
- un nom devant un deux-points qui n’est dans aucune ligne `chat`, `group` ou `joined`, s’il est
  utilisé plus d’une fois, s’il ressemble à un nom d’une de ces lignes, ou s’il est suivi d’une
  image ou autre : sinon, il est pris pour du texte simple ;
- une image, un message vocal, une vidéo, une musique, un effet sonore, une police ou un son
  d’habillage manquant, trop lourd ou du mauvais type ;
- une valeur fausse dans un réglage d’habillage ;
- en ink, un `[ask]` dont la variable n’est pas déclarée ;
- une histoire sans ligne `[ending]`, ou dans laquelle personne ne peut parler ;
- un fichier de traduction ignoré, et pourquoi, et combien de lignes d’une traduction restent dans
  la première langue.
