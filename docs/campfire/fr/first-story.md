# Votre première histoire en dix minutes

[English](../first-story.md) · [中文](../zh/first-story.md) · **Français** · [Deutsch](../de/first-story.md) · [Español](../es/first-story.md) · [日本語](../ja/first-story.md) · [한국어](../ko/first-story.md) · [Русский](../ru/first-story.md)

Une histoire par messages est une liste de messages, écrite comme un dialogue de
théâtre : `Alice: Tu es là ?`. Un navigateur web suffit, sans rien installer. Toutes
les pages sont dans l’[index](README.md).

Le plus rapide est [l’éditeur](https://campfires.ink/fr/write/), sans rien à
télécharger : une carte de l’histoire, à côté un téléphone qui joue en direct ce que
vous écrivez, et des boutons pour chaque type de ligne. Il s’ouvre sur l’histoire de
départ, prête à modifier. Passez à [Publier](publishing.md) quand la vôtre est
terminée, ou lisez la suite : les lignes sont les mêmes partout. Le reste de ce qu’il
sait faire est dans [L’éditeur](editor.md).

Toutes les lignes et tous les réglages sont dans [Le format des
discussions](chat-format.md). Le dépôt contient un exemple plus long et complet : [en
Twee](../../../testdata/between-floors), avec ses images, ses sons, son habillage et sa
traduction allemande, et [en ink](../../../testdata/between-floors-ink).

## 1. Prendre l’histoire de départ

Téléchargez l’[histoire de départ](https://campfires.ink/starter/story.zip) et
décompressez-la. C’est un dossier, `starter`, avec une petite histoire en anglais : une
image, des choix, une condition, une attente et trois fins.

Ouvrez [le lecteur](https://campfires.ink/play/) et déposez-y le dossier `starter`.
L’histoire se lance. Elle reste sur votre ordinateur : le lecteur n’envoie rien. (Les
deux sont aussi dans ce dépôt : `starter` et `web/player.html`.)

## 2. La modifier

Au choix :

- **Twine**, qui montre l’histoire sur une carte. Ouvrez
  [twinery.org](https://twinery.org) et choisissez *Use in your browser*, puis
  *Bibliothèque → Import* et `base-camp_en.twee`. Double-cliquez sur une case pour la
  modifier. Ajoutez aussi notre format d’histoire, comme indiqué plus bas.
- **Un éditeur de texte**, par exemple le Bloc-notes : ouvrez `base-camp_en.twee`.
- **[Inky](https://www.inklestudios.com/ink/)**, si vous connaissez ink : ouvrez
  `base-camp.ink`. Voir [En ink](#in-ink).

**Notre format pour Twine** colore les lignes de l’histoire, ajoute des boutons qui les
écrivent et permet au bouton *Jouer* de Twine de les lancer. Ajoutez-le une seule fois :
*Twine → Formats d’histoire → Ajouter*, avec cette adresse, puis choisissez *Use As
Default Story Format* :

```
https://campfires.ink/campfire.js
```

Pour une histoire importée ou déjà commencée, choisissez-le aussi sous *Histoire →
Détails*. Avant cela, les boutons au-dessus d’un passage sont ceux d’un autre format.
*Jouer* ouvre ensuite l’histoire dans un nouvel onglet. Twine n’a pas ses images ni ses
sons : déposez une fois le dossier `media` de l’histoire sur cet onglet.
[En savoir plus](twine.md).

Chaque case de la carte est un passage et contient des lignes comme celles-ci :

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …` est un message d’Alice. Les messages de la personne qui lit sont les choix
  qu’elle touche.
- Une ligne entre crochets **simples** lance une action : ouvrir une discussion, montrer
  une image, attendre, terminer l’histoire.
- Une ligne entre crochets **doubles** est un choix. `[[There are four]]` mène au
  passage de ce nom ; `[[I'll find my torch|Torch]]` mène à `Torch`. Dans Twine, un
  nouveau choix crée son passage tout seul. Un choix qui a son propre texte est un
  bouton, même s’il est le seul ; un `[[Torch]]` isolé passe directement à `Torch`.

La première ligne d’une histoire est `[chat Alice]` ou, pour un groupe,
`[group Voisins: Alice, Bob]`.

## 3. La faire se souvenir : les conditions

Dans l’histoire de départ, la marche vers la quatrième tente dépend de ce qu’on a fait
avant :

```
:: Torch
[set has_torch]
Alice: In your left boot, as always.
```

```
:: Fourth tent
[wait 5m]
[if has_torch]
[[Nobody. But the sleeping bag is warm|Empty tent]]
[else]
[[What? It's pitch dark in here|Too dark]]
[end if]
```

`[set has_torch]` retient un fait ; vous choisissez le nom, sans espaces. Chacune de ces
lignes est seule sur la sienne, et chaque `[if …]` se termine par `[end if]`. On peut
aussi y mettre des messages. Pour compter, écrivez `[set confiance + 1]` et
`[if confiance > 2]`. Le reste est dans
[If : des lignes affichées dans certains cas](chat-format.md#if-lines-shown-only-sometimes).

## 4. La lire

Dans Twine, *Jouer* suffit pendant que vous écrivez. Pour en sortir l’histoire, utilisez
*Build → Export As Twee* et mettez le fichier dans le dossier `starter`, à la place de
`base-camp_en.twee`. Dans un éditeur de texte, enregistrez, c’est tout.

Déposez à nouveau le dossier sur [le lecteur](https://campfires.ink/play/). Si une ligne
semble mal écrite, il vous le dit : *Vouliez-vous dire [picture …] ?* Désactivez *Temps
d’attente* dans ses réglages pour tester sans les attentes.

Voilà, c’est tout. Le reste de cette page est là si vous voulez aller plus loin.

## Plus de lignes

| Ligne | À quoi elle sert |
|---|---|
| `[group Voisins: Alice, Bob]` | Une discussion de groupe |
| `[chat Alice]` | Retour à une discussion privée |
| `[wait 25m]` | Une attente : `10s`, `25m`, `3h` |
| `[Alice dort 8h]` | Une attente avec un statut dans vos propres mots |
| `[Bob est hors ligne]` | Un statut sans attente |
| `[plus de réseau]` | Un message système : les mots de votre choix entre crochets |
| `**gras**`, `*italique*` ou `_italique_`, `~~barré~~` | Des mots mis en forme, n’importe où dans un message (Markdown). Une ligne ink ne peut pas commencer par `*` ou `~` : mettez un nom devant, `Alice:` |
| `// Alice est au courant` | Une note pour vous, jamais affichée |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location Le portail]` | D’autres messages |
| `[ask prenom Comment t’appelles-tu ?]` | Une question à réponse libre, affichée plus tard avec `$prenom` en Twee, `{prenom}` en ink (là, déclarez-la d’abord : `VAR prenom = ""`) |
| `[[picture gate.png: Ce portail\|maison]]`, en ink `* [picture gate.png: Ce portail] -> maison` | Un choix en image |
| `[day Jour 2]` | Un nouveau jour |
| `[profile Alice alice.png: S’occupe du jardin.]` | La photo d’Alice et le texte de son profil, à partir de là (dans le navigateur). Si Alice a déjà écrit, la discussion dit aussi « Alice a mis à jour son profil ». Un groupe peut aussi avoir un profil |
| `[checkpoint Le portail]` | Un endroit où revenir après une fin |

- **Pas disponible.** Dans une discussion privée, un `[wait …]` de 30 secondes ou plus
  affiche tout seul `[Alice n’est pas disponible]`. N’écrivez cette ligne vous-même que
  pour un statut sans attente ou, avec une durée (`[Alice n’est pas disponible 25m]`),
  dans un groupe.
- **Les jours sont des points de reprise.** Après une fin, on peut revenir à chaque
  jour, sauf celui du départ. Ajoutez un `[checkpoint …]` pour un autre endroit, par exemple
  juste avant la dernière décision.
- **Rappels.** Une question restée ouverte est suivie de `[Alice attend ta réponse]`
  après 1 heure, puis après 24. `reminders: 25m, 6h` dans les réglages donne d’autres
  délais, et `reminders: off` les supprime.

Les réglages vont dans un passage nommé `StorySettings`, un par ligne ; en ink, chacun
est un tag en haut du fichier, comme `# reminders: off`.

<a id="in-ink"></a>

## En ink

L’histoire de départ encore, un peu plus courte, telle qu’on l’écrirait dans Inky.

```
# title: Base camp

VAR has_torch = false

[chat Alice]
Alice: Uh... count the tents.
* [There are four] -> fourth_tent
* [I'll find my torch] -> torch

== torch
~ has_torch = true
Alice: In your left boot, as always.
-> fourth_tent

== fourth_tent
Alice: We brought three. Go and look.
[wait 5m]
{ has_torch:
    * [Nobody. But the sleeping bag is warm] -> empty_tent
- else:
    * [What? It's pitch dark in here] -> too_dark
}

== empty_tent
[ending Still warm]
-> END

== too_dark
[ending In the dark]
-> END
```

La condition est celle d’ink. Utilisez *File → Export to JSON* et déposez le fichier
`.json`, pas le `.ink`.

## Ajouter des images et des sons

Une histoire est un fichier Twee ou ink et ses médias. Terminez le nom du fichier par la
langue de l’histoire : `gate_fr.twee`, `gate_fr.json`. Donnez-lui un dossier, avec les
images, sons, musiques, vidéos, polices et la feuille de style dans un sous-dossier
nommé `media` :

```
gate/
  gate_fr.twee
  media/
    gate.png
    hum.mp3
```

- Les images sont en PNG ou JPEG et les messages vocaux en MP3, 2 Mo au plus chacun. Les
  vidéos sont en MP4.
- **La musique** ne joue que dans le navigateur. `music: rain.mp3` dans les réglages
  tourne en boucle sous toute l’histoire. `[music chase.mp3]` la change à partir de
  cette ligne, `[music chase.mp3 once]` joue un morceau une fois, et `[music off]`
  l’arrête. MP3, 20 Mo au plus chacune.
- **Les effets sonores**, eux aussi dans le navigateur seulement : `[sound door.mp3]`
  joue une fois, par-dessus la musique, et n’affiche rien. MP3, 2 Mo au plus chacun.
- N’utilisez que ce que vous avez créé ou avez le droit d’utiliser.

## Choisir une apparence

Dans le navigateur, l’histoire peut commencer avec un des
[habillages](looks.md#a-skin) du lecteur et avoir ses propres couleurs, formes, polices
et sons. Ce sont aussi des réglages :

```
skin: whazzup
skin name: Crépuscule
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

Avec `mode: time`, l’histoire est claire le jour et sombre la nuit, selon sa propre
horloge (`[time 23:40]`) ; `mode: dark` la garde sombre. Avec `lock skin: on`,
l’habillage ne peut plus être changé, et une appli créée avec l’histoire n’en contient
pas d’autre.

Pour une histoire qui ne doit pas du tout ressembler à une messagerie, il y a
`layout: log` et votre propre feuille de style : nommez-la `skin.css`, mettez-la dans
`media` ou à côté de l’histoire, et elle est utilisée. Elle peut aussi habiller le
téléphone autour d’une histoire hébergée. [Cet exemple](../../../testdata/field-notes)
est un carnet. Tout est dans [Apparence](looks.md).

## La vérifier

- **Les lignes :** le lecteur dit lesquelles semblent mal écrites. `storyengine check -v
  gate` signale aussi les fichiers manquants et les passages inaccessibles ; il fait
  partie du [programme `storyengine`](../../../README.md#the-storyengine-program).
- **Sans les attentes :** désactivez *Temps d’attente* dans les réglages du lecteur.
  `skip delays: on` dans les réglages de l’histoire fait de même pour tout le monde :
  retirez-le quand vous avez fini.

## Ensuite

- [La traduire](translations.md)
- [La publier](publishing.md) : sur campfires.ink sans site ni compte, sur votre propre
  site ou en appli Android
- Elle se joue aussi dans un bot, sur Signal, Telegram, Discord ou Slack : le
  [README principal](../../../README.md) dit comment.
