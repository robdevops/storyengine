# L’éditeur

[English](../editor.md) · [中文](../zh/editor.md) · **Français** · [Deutsch](../de/editor.md) · [Español](../es/editor.md) · [日本語](../ja/editor.md) · [한국어](../ko/editor.md) · [Русский](../ru/editor.md)

[campfires.ink/fr/write](https://campfires.ink/fr/write/) permet d’écrire une histoire
par messages dans le navigateur : une carte de l’histoire, à côté un téléphone qui joue
en direct ce que vous écrivez, et des boutons pour chaque type de ligne. Il s’ouvre sur
l’histoire de départ, prête à modifier. Les lignes elles-mêmes sont dans
[Votre première histoire en dix minutes](first-story.md). Toutes les pages sont dans
l’[index](README.md).

*Débogage*, une section repliable sous le téléphone, sert à faire des essais : régler à
la main les variables de l’histoire, passer ses attentes et voir sur la carte le passage
en cours.

Sur la carte, les icônes d’un passage montrent ce qu’il contient : images, vidéos,
messages vocaux, positions, sons, musiques et attentes, avec les variables qu’il définit
(un signet) ou utilise (une fourche) et qui y parle. Laissez le pointeur sur une icône
pour lire ce que c’est. Un clic sur une zone vide de la carte range tous les passages
ouverts dans la barre du bas.

Chaque nouveau passage prend la couleur suivante de la palette. *Couleur* lui en donne
une autre. Les fins sont toujours noires, et le noir leur est réservé.

## Enregistrer une histoire et l’emporter ailleurs

- Vos histoires sont gardées dans votre navigateur pendant que vous écrivez, et nulle
  part ailleurs tant que vous ne les publiez pas. *Exporter le projet (zip)*, dans le
  menu, en enregistre une dans un fichier, avec ses images et ses sons ; *Importer*
  l’ouvre sur un autre ordinateur.
- *Ouvrir une histoire publiée* va chercher une de vos histoires dans la bibliothèque,
  avec votre clé d’accès ou votre fichier de clé, pour la continuer sur un autre
  ordinateur ou après la perte des données du navigateur. Publiée à nouveau, elle garde
  son lien. Si vous avez publié une version plus récente depuis un autre ordinateur,
  c’est elle qui s’ouvre. Si ce navigateur a aussi des modifications non publiées, vous
  choisissez, et rien n’est perdu : la version de la bibliothèque s’ouvre à côté de la
  vôtre, qui reste dans *Mes histoires*.
- *Importer* ouvre tout ce que produit l’éditeur : le zip du projet, un fichier `.twee`
  (même s’il vient de Twine ou d’un éditeur de texte), une page web exportée (`.html`)
  et l’appli Android (`.apk`) d’une histoire. *Exporter en Twee* donne un fichier pour
  Twine, qui montre les passages là où vous les avez laissés.
- *Exporter en page web* donne un seul fichier `.html` qui contient le lecteur,
  l’histoire, ses images et ses sons. Il s’ouvre d’un double-clic, sans connexion, et
  marche chez tous les hébergeurs web et sur les sites de jeux. Le menu indique sa
  taille. S’il y a beaucoup de vidéo, publiez plutôt l’histoire : une page doit se
  charger en entier avant que l’histoire commence.

<a id="translate"></a>

## Traduire

*Traductions*, dans le menu, met l’histoire dans d’autres langues : l’original en haut,
une case en dessous pour le titre et pour chaque message, choix et nom, et l’aperçu dans
cette langue. Si vous modifiez l’histoire plus tard, seules les lignes changées sont à
revoir ; une ligne sans traduction s’affiche comme dans l’histoire. On peut importer un
fichier `.twee` traduit ou [un fichier de
traduction](translations.md#a-translation-file), et *Exporter en Twee* en donne un à
envoyer pour traduction. Toutes les langues vont dans le zip, l’histoire publiée et
l’appli.

## Les notes de test

*Notes de test*, dans le menu, montre ce qu’ont écrit les personnes qui testent. Publiez
l’histoire, *Non répertoriée* si vous voulez, et envoyez-leur son lien. Dans les
réglages du lecteur, elles activent *Mode test*, touchent un message pour y écrire une
note et utilisent *Exporter les notes* pour enregistrer un fichier, qu’elles vous
envoient. Importez ce fichier ici : chaque note est avec son passage, le message et les
variables à ce moment-là. *Terminé* la retire, y compris des fichiers que la même
personne enverra plus tard, et *Rétablir la dernière note terminée* annule ce retrait.
Les notes ne font jamais partie de l’histoire publiée.

## Les histoires Twee ordinaires

On peut aussi importer une histoire Twee sans discussion, faite seulement de lignes et
de liens. L’aperçu la joue comme le fait campfire engine : ses lignes à gauche, vos
réponses à droite. Pour la publier, ajoutez d’abord une ligne `[chat Alice]` : les
histoires publiées sont racontées dans des discussions.

## Côte à côte

Dans une fenêtre large, plusieurs passages peuvent rester ouverts à la fois. Faites-en
glisser un sur le côté, par son nom ou sa barre d’outils, où vous voulez : relâchez, et
il se place au plus près, à côté des autres. Si un passage s’y trouve, les deux échangent
leurs places.

## Les panneaux

Un panneau à droite, comme *Thème* ou *Rechercher*, se ferme avec sa croix (×) ou d’un clic sur
une zone vide de la carte. Un autre clic au même endroit réduit les passages ouverts.

## Sur téléphone ou tablette

Touchez un passage pour le sélectionner, puis faites-le glisser pour le déplacer ;
touchez-le deux fois pour l’ouvrir. Ou gardez le doigt sur n’importe quel passage et
faites-le glisser aussitôt ; levez le doigt sans glisser, et il est sélectionné avec les
autres. Un doigt déplace la carte, deux doigts zooment.
Quand le clavier est ouvert, le passage se réduit à la place au-dessus, pour que les
boutons sous le texte restent visibles.

## Le thème

*Thème* règle les couleurs, les polices et les sons, qu’[un fichier de
thème](looks.md#a-theme-file) permet de reprendre dans une autre histoire.
