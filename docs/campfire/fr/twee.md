# Aller plus loin en Twee

[English](../twee.md) · [中文](../zh/twee.md) · **Français** · [Deutsch](../de/twee.md) · [Español](../es/twee.md) · [日本語](../ja/twee.md) · [한국어](../ko/twee.md) · [Русский](../ru/twee.md)

Une histoire par messages est surtout faite de messages et de [lignes entre
crochets](chat-format.md). À la base, on trouve Twee, la forme texte d’une histoire
[Twine](https://twinery.org), et l’essentiel de Twee marche aussi dans une histoire par
messages. Une première histoire n’a besoin de rien de tout cela. Toutes les pages sont dans
l’[index](README.md).

## Passages

- **`:: Nom`** commence un passage. Tout ce qui suit le nom entre `[tags]` ou `{…}` est ignoré,
  sauf pour un passage avec le tag `stylesheet` ([Apparence](looks.md#a-style-sheet)).
- **Le départ :** au passage que Twine marque comme départ, sinon à `Start`, sinon au premier.
- **`StoryTitle`** contient le titre. Sans lui, celui du fichier est utilisé.
- **`StoryInit`** s’exécute une fois avant le départ, pour définir des variables. Ses liens ne
  sont pas suivis.
- **`StorySettings`** contient les [réglages](chat-format.md#settings), un par ligne.
- **Un nom défini deux fois :** le dernier passage remplace le précédent, et la vérification le
  signale.
- **Une ligne qui commence par `//`** est un commentaire, jamais affiché.

## Liens

| Lien | Ce qui se passe |
|---|---|
| `[[texte\|Cible]]` | Un choix, un bouton même s’il est le seul |
| `[[Cible]]` | Un choix s’il y en a d’autres ; seul, il passe directement à Cible |
| `[[Oui^Cinq sur cinq, Bob\|Cible]]` | Le bouton affiche les mots avant le `^`, et la personne qui lit envoie ceux qui le suivent |
| `[[texte->Cible]]`, `[[Cible<-texte]]` | Comme `[[texte\|Cible]]` |
| `[[delay 1h30m\|Cible]]` | Attend ce temps, pour de vrai, puis continue. `[wait 1h30m]` est plus simple |
| `[[delay 1h30m^Bob est sorti\|Cible]]` | Pareil, avec `[Bob est sorti]` comme statut de l’attente |
| `[[delay 90s]]` | Attend là, puis le passage continue. Pas dans un `[if …]` |
| `<<textinput $prenom "[[OK\|Cible]]">>` | La personne qui lit écrit sa réponse, gardée dans `$prenom` ; le texte qui précède sur la même ligne pose la question. `[ask prenom Comment t’appelles-tu ?]` est plus simple |
| aucun lien | L’histoire se termine ici |

- **Les durées** s’écrivent comme `30s`, `15m`, `2h`, `1h30m`, `1.5h` ou `1d`, de 1 seconde à 30
  jours. Un lien n’est une attente que si tout son texte est `delay` et une durée.
- **La réponse écrite** est une seule ligne de 40 caractères au plus, sans signes comme `*`, `_`,
  `<` et `[`. Un troisième argument remplace les mots de la question par une réplique :
  `<<textinput $animal "[[OK|Baptisé]]" "Il s’appelle $animal.">>`. Dans une histoire par messages,
  le lecteur accepte jusqu’à 60 caractères et garde ces signes, mais les crochets deviennent des
  parenthèses, et la réplique est toujours la réponse écrite par la personne qui lit. La réponse
  d’un `<<textinput>>` est toujours du texte, comme dans Twine.
- **`never ask: $age, $email`** dans `StorySettings` nomme des variables qu’un `<<textinput>>` ne
  demande jamais, comme des données personnelles : il est ignoré, comme après un refus.

## Passages spéciaux pour les retours et les fins

`StoryCheckpoints` nomme les passages où une fin permet de revenir, sous forme de liens
dont le texte est celui du bouton. Les lignes `[checkpoint …]` ont le même effet :

```
:: StoryCheckpoints
[[Début du jour 2|jourdeux]]
```

`StoryEndings` nomme les passages qui terminent l’histoire, sous forme de liens dont le texte
éventuel est le nom de la fin. L’histoire se termine quand les lignes d’un tel passage sont
envoyées, sans suivre ses liens. Une ligne `[ending …]` a le même effet :

```
:: StoryEndings
[[Hors de danger|sauvetage]]
[[perdu]]
```

## Variables

`[set …]` et `[if …]` suffisent à la plupart des histoires
([If](chat-format.md#if-lines-shown-only-sometimes)). Ceci marche aussi, même au milieu d’une
ligne :

- **Définir :** `<<set $v = 1>>`, `<<set $v to "texte">>`, `<<set $v = $v - 1>>`, `+=`, `-=`, et
  plusieurs à la fois, séparés par `;`.
- **Conditions :** `<<if $v is 1>> … <<elseif $v gt 2>> … <<else>> … <<endif>>` (`<</if>>` marche
  aussi), sur une ligne ou sur plusieurs, l’une dans l’autre.
- **Opérateurs :** `is`, `eq`, `==`, `===` et `=` ; `is not`, `isnot`, `neq`, `!=` et `!==` ;
  `gt`, `gte`, `lt` et `lte`, ainsi que `>`, `>=`, `<` et `<=` ; `and` et `&&`, `or` et `||` ;
  `not` et `!` ; `+`, `-`, `*`, `/`, `%` et les parenthèses. `not` passe avant tous les autres :
  `!$a == 1` signifie `(!$a) == 1`.
- **Un texte qui est un nombre** compte comme ce nombre quand on le compare à un autre : si la
  réponse est `10`, `$age gt 9` est vrai. Avec du texte, `+` met les deux valeurs bout à
  bout.
- **Jamais définie :** une telle variable vaut 0 dans une condition, et s’affiche telle quelle dans
  du texte.
- **Affichage :** `$prenom` dans un message affiche sa valeur, et `<<print $v + 1>>`, `<<= $v>>` ou
  `<<$v>>` une valeur calculée.
- **`_nom`** est une variable qui dure jusqu’au passage suivant. Affichez-la avec
  `<<print _nom>>`.
- **`<<silently>> … <<endsilently>>`** exécute ce qu’il contient sans rien afficher.
- **`visited()`** est le nombre de visites de ce passage pendant cette lecture, celle-ci comprise,
  et `visited("Entrée")` celui d’un autre.
- **`either("chat", "chien")`** est une de ses valeurs, au hasard, et **`random(1, 6)`** un nombre
  entier du premier au second.
- **`previous()`** nomme le passage d’où vient l’histoire.
- **Listes :** `[1, "deux", $v]` en est une, et `$liste[0]` son premier élément.
  `<<set $liste.push(4)>>` ajoute un élément à la fin, `<<set $liste.unshift(4)>>` au début. Une
  liste est vraie si elle a des éléments.
- **`.toLowerCase()` et `.toUpperCase()` :** le texte d’une valeur en minuscules ou en majuscules.
- **`<<display "Nom">>`** affiche là le passage Nom, comme si son texte y était écrit, jusqu’à 8
  niveaux.
- Les autres macros sont ignorées.

## Ce qu’une histoire par messages ignore

Des lignes entre crochets remplacent ceci : `StorySpeakers`, `default speaker`, `StoryBusy`,
`StoryBusyLong`, `StoryWaiting`, `StoryStatus`, `<<beat>>`, `<<typing>>`, `<<slow>>` et
`<<fast>>`. `<<img>>` et `<<audio>>` ne sont pas non plus pour une histoire par messages :
écrivez `[picture gate.png]` et `[voice steps.mp3]`.
