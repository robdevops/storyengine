# Traductions

[English](../translations.md) · [中文](../zh/translations.md) · **Français** · [Deutsch](../de/translations.md) · [Español](../es/translations.md) · [日本語](../ja/translations.md) · [한국어](../ko/translations.md) · [Русский](../ru/translations.md)

Une histoire peut exister en plusieurs langues. Chaque personne la lit dans la sienne, si
elle y est, et peut en changer sous *Langue* dans les réglages sans perdre sa
progression. Toutes les pages sont dans l’[index](README.md).

Il y a deux façons de faire, en Twee comme en ink :

- **Un fichier d’histoire par langue :** réécrivez toute l’histoire dans
  `gate_de.twee`, dans le même dossier.
- **Un fichier de traduction** à côté du fichier de l’histoire, avec seulement les lignes
  traduites.

Une image qui contient du texte peut avoir une copie pour une langue, `gate_de.png`,
affichée à la place de `gate.png`. Un message vocal, une vidéo ou une musique aussi :
`steps_de.mp3`.

Si votre histoire est déjà en ligne sous forme de page web, donnez au fichier de la
nouvelle langue le même titre qu’au premier : la progression en dépend. Le créateur
d’applis s’en charge tout seul.

## Un fichier d’histoire par langue

Donnez à chaque fichier le nom de sa langue : `night-walk_en.twee` et
`night-walk_de.twee`, ou `night-walk.de.twee`, avec le code après le dernier `_` ou `.`.
Donnez à tous le même titre. Les codes sont `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`,
`pl`, `sv`, `tr`, `ru`, `uk`, `ja`, `ko`, `zh` (ou `cn`) et `es-419` pour l’espagnol
d’Amérique latine. L’histoire n’apparaît qu’une fois dans la liste.

<a id="a-translation-file"></a>

## Un fichier de traduction

Son nom reprend en entier celui du fichier de l’histoire :
`night-walk_en.twee.fix.fr.json`.

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`** est la langue du fichier, et **`kind`** est toujours `translation` : pour
  corriger une ligne, modifiez l’histoire elle-même.
- **`id`** dit de quelle ligne il s’agit. `T:Start#2` est la troisième ligne du passage
  `Start` : on compte à partir de 0, sans les lignes vides ni les commentaires `//`. En
  ink, c’est le troisième morceau de texte de ce nœud, ceux des choix et des tags
  compris, et `T:#N` est un morceau du texte placé avant tous les nœuds.
- **`en`** est l’empreinte de la ligne dans le fichier de l’histoire, quelle que soit sa
  langue, pour qu’une ligne modifiée plus tard ne s’affiche pas avec son ancienne
  traduction. Elle peut rester vide au début (`""`), et le [programme
  `storyengine`](../../../README.md#the-storyengine-program) les remplit toutes :

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`** est la ligne traduite. Un choix garde son passage :
  `[[Un hérisson, sûrement|Some hedgehog, surely]]`.
- **`base`**, à côté de `lang`, sert pour une variante d’une langue que l’histoire a
  déjà : avec `"lang": "es-419", "base": "es"`, ce que le fichier omet est pris dans
  l’histoire espagnole, pas dans la première. Les `id` et les `en` restent ceux de la
  première.

À savoir :

- Une ligne sans traduction, ou modifiée depuis, reste telle qu’elle est dans le fichier
  de l’histoire, et `storyengine check` dit combien sont dans ce cas.
- Une ligne entre crochets garde son premier mot, son fichier, sa variable et sa durée,
  et une ligne `[if …]` ou `[set …]` reste entière. Le reste peut changer : une légende,
  un titre, le nom d’une discussion ou d’un groupe, une question, un lieu, un point de
  reprise, un statut ou le texte d’un profil.
- Le nom du fichier de l’histoire doit indiquer sa langue (`_en`).
- Un fichier d’histoire dans une langue passe avant une traduction dans cette langue.
