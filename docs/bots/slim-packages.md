# Slim packages

A slim copy of a game's package holds only what storyengine reads of it: its story
files, code and the pictures its story shows, without its sounds and music, or a
build's player and libraries. It takes a few MB in place of tens. All the bot pages
are in the [index](README.md).

```
storyengine slim game.apk
```

- It is written only if every story plays the same from it.
- Beside the package in the stories folder, it is read in the package's place. slim
  then gives the `rm` command that deletes the full package; `slim -delete` deletes
  it itself.
- To play the game in a browser too, keep the full package: that needs
  its look, music and sounds.

## What a copy keeps

`storyengine slim [-delete] [PACKAGE|FOLDER] [-o OUT]` writes a slim copy of an
[official](game-packages.md#official-packages) Android game package, or of a Unity build, zipped or in a folder
([Unity builds](#unity-builds)): a package of the same layout, the same APKs by
the same names (a zip of split APKs of a Unity build becomes one APK), holding
only what storyengine reads of it, so that it takes a few MB in place of tens.
Given a folder, or nothing for the current one, it slims each package in it, not
in its folders, and OUT is a folder; a folder with no package but a Unity build
has the build slimmed. It keeps:

- the app's `AndroidManifest.xml` and `resources.arsc`, whole;
- the story files in `assets/` the package is read from ([Game
  packages](game-packages.md)), and its string tables;
- where the story's code is read (a Twee story, or a waypoints story
  with an `engine.js`), all of its `classes*.dex` and its layouts
  (`res/layout*`);
- each picture the story can show: its speakers' pictures, each picture
  the code can choose for a picture row, and each an `<<img>>` names;
- each sound clip an `<<audio NAME>>` plays: the file NAME of the main
  APK, by its path in it, as a picture's;
- for a compiled-ink story ([Compiled ink](formats/compiled-ink.md)): every ink
  part and the JSON files read with them, each texture the story's
  picture names are looked up among, whether found or not, so the copy
  finds the same pictures, each voice clip, and its journey map's
  files: its tables, tiles and path pictures. Music and sound effects
  are left out;
- for a story with a map, each file the map screen draws with, for
  every way to give each of the screen's variables no value or one the
  story's `<<set>>`s give it, up to 512 ways: its layout,
  its pictures in the story's language and a phone's density and those
  they name, and its fonts, in the APK each is in. Past 512 ways, each
  value of one variable is tried with the first of the others', and
  every resource the screen's code holds as a number is kept too, and
  every drawable if the code looks pictures up by name. Without a map,
  the split APKs after the main one are left out.

An iPhone package is
[refused](game-packages.md#official-packages), as is any that isn't official. A
copy of one made before has the files storyengine takes them for, in
`assets/`, with its `Info.plist`, `InfoPlist.strings` files and, where
the story's code is read, its executable, as `app.macho`. Pictures it
uses are in `pictures/`; if any is out of the asset catalog, the whole
catalog is kept, as `pictures/Assets.car`. Where the story's code is
read, its storyboards' interface files are in `nibs/`, and for a story
with a map, the app's fonts in `fonts/`; past 512 ways to try, every
picture in the app's folder is kept.

Everything else is left out: other sounds, music, videos, native libraries,
signatures, other densities' and other unused pictures, fonts, and an
APK within the APK. The files kept are the package's own bytes, and the
same package always gives the same copy. Nothing in the copy points
back to the full package: storyengine reads it as it reads any package,
deriving everything from it as before.

The copy is for storyengine's own engine. The web player reads more of a
package: its `res/` pictures and split APKs for the app's look, its music and
sounds, its fonts, splash and launcher icon. Given a slim copy, it plays the
story in its own plain look, without the app's look (its pictures, fonts and
icon), music or sounds; give it the full package for those.

## How a copy is checked, and when to remake it

The copy is checked before it is written: each story read from it must be what
the full package gives, as `storyengine check -v` reports it and in every field,
with the same bytes for every picture shown and every sound clip, and its map
drawn the same, as pixels, for the first values tried, with each file the map
draws with for any of them, or kept for values not tried, the same bytes. If
anything differs, nothing is written, and slim says which story differs.

Each copy holds the list of the files slim left out of it, by their
names in the package, before the zip itself, as the program
of a zip that unpacks alone is: no entry of the zip holds it, so no reader of the
zip sees it, and the copy reads and plays as it did without it. When
storyengine reads a copy with its list, it works out what slim would
keep of the full package today, from the copy and the names on its
list, as if the files named were there: each file kept by its name
(story files, code and layouts, the manifest and resource table, a zip
of APKs' main APK), each picture, sound clip and map file its stories
name, and, for a Unity build, each file its story is read from that its
reading looks for and doesn't find, the files that make it a Unity
build, and each assembly of its code it would choose among the copy's
and the list's. A reader that chooses files by what is in the package
would never see one left out in the copy's own reading, so a
compiled-ink story is learnt a second time, with the list's textures
and voice clips in the package, and its pictures and clips are taken
from that; and each JSON file on the list that is read with its parts
(in no language, or one of its parts') is a story file. As those are
chosen by their contents, the list also says, of a compiled-ink
package, which of the `.xnb` files left out are textures (not a
font, a sound, one compressed with LZX or one whose header can't be
read, which storyengine never shows) and which of the JSON files left
out can be read (not too big); only those are taken as in the
package. A copy from
which no story is read at all is judged by the same rules. If any of
those is on the list, the bot
logs, once each time it loads the stories, `NAME: slim copy left out N
files this storyengine reads (KINDS); remake it with storyengine slim
on the full package`, and `storyengine check` says the same at every
level; it is read and played as before. KINDS says how many of each
kind (pictures, sound clips, story files, …), never the files' names,
which can be a game's own words. Only that copy is noted, whatever
storyengine is newer: one that reads nothing it left out is not. The
bot works this out when it first reads the copy, and keeps the answer
in its story cache with the stories, so a load from the cache costs
nothing more. The limits, as the list holds names, not contents: a
compiled-ink part, which slim keeps by its contents, and the tiles of
a compiled-ink story's map, chosen by their sizes, are judged as they
were when the copy was made; a JSON file on the list that fits on its
own but not with the files read before it is taken as read; a list
that doesn't say which `.xnb` files are textures and which JSON files
can be read takes none of them as in the package; a Unity build's assemblies past
the most it reads are chosen in the copy's order, then the list's, as
sizes are not on it; and a Unity build's file of a
picture's pixels is not looked for until the picture is shown.

Copies made before copies held their list are stamped, in their zip
comment, with the revision of what slim keeps (`storyengine slim
revision N`), which grows whenever slim starts keeping something it
left out before; a copy with no stamp but named `NAME.slim.zip` is of
the first revision. That name is the only mark such an older copy
carries, so one renamed or written with `-o` to another name is read
as a full package and never noted. A copy without its list, of an
older revision, can be missing files this storyengine reads: the bot
logs `NAME: slim copy from an older storyengine; remake it with
storyengine slim on the full package` when it reads one, and
`storyengine check` says the same, but it is read and played as
before. Remake each such copy once, from the full package, to give it
its list; from then on it is noted only if storyengine reads a file it
left out.

## Where the copy goes

By default the copy of a package the server reads, in the stories folder or a
game's folder in it, is written beside the package, from wherever slim is run,
where the server reads it in the package's place
([below](#a-copy-beside-its-package)); of any other package, to the current
folder, or to its `slim/` folder for a package in it; named for the package with
`.slim.zip` in place of its extension (`game.apk` gives `game.slim.zip`). `-o
OUT` names its file, or, for a folder (an existing one, or a name ending in
`/`), the folder to write it in by that name. A folder that isn't there is made.
In the stories folder, a `slim/` folder would be read as a game folder of its
own; given the stories folder, slim writes each package's copy beside it, and
skips the packages that are slim copies themselves (as it does in any folder it
is given). Its name must be a package's (`.apk`, `.zip`, `.xapk`, `.apks`,
`.apkm`), and it is never written over the package, nor, unless `-o` names it,
over a file there that is not a copy of the same app, like another package's
copy. Of packages in a folder whose copies would have one name (`g.apk` and
`g.zip`), only the first is slimmed; slim each other alone, naming its copy with
`-o`. A slim copy is not slimmed: slim its full package. slim copies each fix
file of the package (`PACKAGE.fix.XX.json`) beside the copy, named for the
copy's name (`OUT.fix.XX.json`), so the same fixes apply to it; one already
there with other fixes is left as it is.

## Deleting the full package

Once a package's copy is written, slim says the package can go: `you
can now safely run rm PACKAGE`, with PACKAGE as you would type it where
slim was run, to a POSIX shell (sh, bash, zsh: the release builds are
for Linux), in single quotes if it holds a space, a quote or another
character a shell reads, and starting with `./` if it starts with `-`.
Of a package in the stories folder or a game's folder whose copy `-o`
put anywhere but beside it, it says instead `PACKAGE: keep it, as its
copy COPY is not beside it, where the server would read the copy in its
place`: the server would go on reading the package, and deleting it
would take its game away.
For a package that is a symbolic link, it adds that rm deletes the
link, not the file it links to. It says nothing of rm for a
package one of whose fix files was not copied beside the copy, nor for
a Unity build's folder.

`-delete` deletes each package whose copy was written, once the copy, in its
place, is the file checked, holds the same stories by their ids, each read, and
leaves out nothing they read (as a copy's list says, above): `PACKAGE: deleted`.
It keeps the package, and says why, if its copy was not written (refused, not
playing the same, a copy of another app there, another package's copy of that
name in a folder slimmed): `PACKAGE: not deleted, as no copy of it was written`;
if the copy does not read back the same, or one of the package's fix files is
not beside the copy, or, of a package the server reads, the copy is not beside
it (as above): `PACKAGE: not deleted, as …`; and on an error removing it:
`PACKAGE: can't be deleted: …`. Then slim exits 1. Given a folder, it deletes
each package whose copy was written and keeps the others. It never deletes a
slim copy (never slimmed itself), a fix file, the package's or the copy's, nor
a Unity build's folder (`not deleted, as slim -delete deletes a package file,
not a build's folder`); of a package that is a symbolic link it deletes the link
only, and says so: `PACKAGE: deleted, the link only: FILE, which it linked to,
is kept`. In the stories folder or a game's folder, the server already reads the
copy beside it in place of the full package, so deleting the package while it
runs changes nothing: its next reload reads the same stories, by the same ids,
and saves go on.

## A copy beside its package

A package and its slim copy in one folder, the stories folder or a
game's folder, are the same app, and storyengine reads the copy,
whatever their names, leaving the full package out: `check` says
`PACKAGE: left out: COPY is its slim copy`. The copy keeps the app's
manifest, so it says which version of the app it was made from: if the
full package beside it is another version (the app was updated), the
full package is read, and the server logs, as a warning, and `check`
says, `COPY: left out: it is a slim copy of the app at VERSION, and PACKAGE
beside it is at VERSION; remake it with storyengine slim on the full
package`. So is a copy made by an older storyengine that has no list
of what it left out: `COPY: left out: it is a slim copy from an older
storyengine; remake it with storyengine slim on the full package`.
A copy and its package give the same story ids, as both
are of one app, so saves stay with the story whichever is read. Of two
full packages of one app, or two copies, the first by name is read.
Run as root, slim gives each file and folder
it makes the owner and group of the folder it is in; run as another
user, they are that user's.

## Unity builds

A zipped Unity build, or one in an Android package ([Unity
builds](formats/unity.md)), is made slim too: the copy is a zip of the same
layout, its data folder by the same name, holding only the files storyengine
opens to read its story and its pictures, each kept whole, stored or compressed
as in the package:

- its bundle, `data.unity3d`, if it has one; else its
  `globalgamemanagers`, its scenes (`levelN`) and each asset file
  (`sharedassetsN.assets`, and the like) they refer to that is read;
- its code: for a build made with Mono, each `.dll` right in
  `Managed/`; for one made with IL2CPP, its metadata
  (`global-metadata.dat`) and its native library (`libil2cpp.so` in
  `lib/ABI/`, `GameAssembly.so` beside the data folder, or an iPhone
  app's `UnityFramework`);
- each resource file (`.resS`, `.resource`) a shown picture's pixels are
  streamed from;
- for Android, the package's `AndroidManifest.xml`, which holds the
  app's id, so the copy is the same app; for a zipped macOS app, its
  `Info.plist`, for the same.

Its player and other native libraries, `MonoBleedingEdge/`, `Plugins/`,
an APK's dex code, its sounds', music's and videos' resource files,
every other file, and macOS's copies are left out. A zip of split APKs,
its data folder in `base.apk` and its native library in its ABI's split
(`config.arm64_v8a.apk`), becomes one APK: the files kept, each at its
place in its APK, with `base.apk`'s manifest, so it is read as one
APK is; its list names the files left out as they would be in that
APK. No Unity file is cut or rewritten: a
bundle is kept whole, sounds and all. The copy is checked as above,
each story and picture against the full build's, and written only if
they are the same; its fix files are copied beside it the same way.

A build unpacked into a folder is made slim the same way. Give slim the
folder: the build is found in it as a game folder's is, by its data
folder, `NAME_Data` or a macOS app's. The copy is a zip of the build's
files as a zip of the folder holds them, each stored, named after the
folder: `slim mygame/` writes `mygame.slim.zip`. A macOS app's folder,
`NAME.app`, is held in the zip by its name, and the copy is
`NAME.slim.zip`. A folder with a package with a story in it is read
from the package, so slim slims its packages, and not a build beside
them. A build with only other zips beside it, of music, say, is
slimmed.

A build with no `.dll` in `Managed/` whose IL2CPP code can't be
copied, as it has no IL2CPP metadata, its native library is missing, or
it is of a kind storyengine can't read (32-bit, Windows or macOS), is
not supported: slim says so, and writes nothing.
