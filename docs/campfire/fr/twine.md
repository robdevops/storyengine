# Twine

[English](../twine.md) · [中文](../zh/twine.md) · **Français** · [Deutsch](../de/twine.md) · [Español](../es/twine.md) · [日本語](../ja/twine.md) · [한국어](../ko/twine.md) · [Русский](../ru/twine.md)

[Twine](https://twinery.org) montre une histoire sous forme de cases sur une carte. Notre
format d’histoire lui permet de lancer une histoire par messages et de colorer ses lignes.
Pour savoir comment en écrire une, voyez
[Votre première histoire en dix minutes](first-story.md). Toutes les pages sont dans
l’[index](README.md).

## Ajouter notre format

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

Avant cela, tout autre format affiche les lignes entre crochets comme du texte.

## Ce qu’il fait

- **Écriture** : les lignes entre crochets, les noms et les liens sont colorés, et les
  boutons et menus au-dessus du passage écrivent tous les types de lignes : messages,
  choix, images, sons, attentes, conditions, discussions, fins, mots en gras et plus
  encore. Une ligne vient de la dernière personne qui a parlé, et la partie à remplacer
  est sélectionnée.
- **Erreurs** : une ligne sans doute mal écrite, un `[if …]` sans `[end if]` et `Me:` au
  lieu de `You:` passent en rouge pendant la frappe. Tout autre texte entre crochets est
  un message système.
- ***Jouer* et *Tester*** recommencent l’histoire à chaque fois, et listent d’abord les
  lignes sans doute mal écrites. *Tester* désactive aussi *Temps d’attente*, et *Tester à
  partir d’ici* commence au passage ouvert. Twine n’a ni les images ni les sons de
  l’histoire : déposez son dossier `media` sur la page, ou utilisez *Add pictures and
  sounds*. Le navigateur les garde pour la fois suivante.
- **La barre sous l’histoire**, avec *Jouer* et *Tester*, donne le nom du passage en
  cours : vous savez lequel corriger. Ses boutons recommencent ce passage ou toute
  l’histoire, passent les attentes et montrent les variables, que vous pouvez modifier.
- ***Publier dans un fichier*** crée une seule page web qui joue l’histoire et garde la
  progression. Ses images et ses sons sont cherchés dans un dossier nommé `media`, à côté
  de la page.
- **Style** : la *Feuille de style* de Twine sert de `skin.css` à l’histoire, si elle n’a
  pas de fichier de ce nom. Son *JavaScript* n’est pas exécuté.

## Sortir une histoire de Twine

- *Build → Export As Twee* (Twine 2.6 ou version plus récente) donne le fichier `.twee`
  qu’acceptent le lecteur, l’éditeur, la page Publier et le créateur d’applis, à côté du
  dossier `media` de l’histoire.
- Le fichier commence au passage que Twine marque comme départ, ou à `Start` si aucun ne
  l’est.
- Le format d’histoire choisi dans Twine n’a pas d’importance pour ce fichier : le
  lecteur joue l’histoire lui-même.
- *Build → Publier dans un fichier* donne [la page web unique](publishing.md#put-it-online).
