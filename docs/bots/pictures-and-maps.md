# Pictures, galleries and maps

How a game's pictures are posted, and the maps and profiles drawn from its app. All
the bot pages are in the [index](README.md).

## Stickers

A line's own picture, if a still PNG and see-through in a tenth or more
of its pixels, as an emblem is, is posted as a sticker, its text a
message after it. A photo, a map, a speaker's picture and a call's are
pictures as before, and so is a WebP, which the engine can't read. The
engine only marks the picture; signalbot sends it as the chat's network
can: as a sticker on Telegram, and on Discord and Slack, or wherever the
sticker is refused, as a picture on dark grey (`#333333`), so that light
art shows. That needs a signalbot whose addon images take `sticker`; an
older one sends the picture as it is in the package.

**On Signal** a sticker comes only from a published pack. The engine
looks for the picture in `stickerpacks.json`, built into it, and names
the pack that has it; any other picture is on dark grey there:

- `packs` lists the packs: each one's `packId` and `packKey`, and in
  `stickers` each picture's hash and its sticker's number.
- `same` lists the hashes of one picture that apps hold in different
  sizes, so that one pack serves the Android and the iPhone copy.

A hash is of a picture's pixels (`pictureHash` in `sticker.go`), not of
its file, so a release with other art is never given the wrong sticker.
Neither the engine nor signalbot publishes a pack: that is done by hand,
once, and can't be undone.

## Galleries

Pictures a chat game sends at once are one post, a gallery: from one
sender, under a second apart, with no text but the name. When the app
announces them itself, its notice is the caption. Pictures sent
further apart keep their pause and stay separate.

Each network has its own limit of pictures per post (10 on Telegram,
Discord and Slack, 32 on Signal); signalbot says so, and one too old to
takes two. More go as the fewest posts that hold them, as even as can
be: 12 where 10 fit are 6 and 6. The caption is on the first, or on the
last if that has buttons. `/story evidence NUMBER` shows a set the same
way: its first gallery is the answer, any others are posts.

## Maps

A story read from a package whose app has a map screen gets its map in
the chat. Like the passages derived from a package, the screen is found
by the shape of the app's code and layouts, never by a game's names:

- **Which screen:** a method of the app taking a `View` that makes an
  `Intent` of a class it names (`const-class`) and starts it; a view of
  a layout naming that method as its `android:onClick`, neither it nor
  its parent `gone`; the class an activity of the manifest, whose
  `onCreate` sets a layout (`setContentView` of a constant), and whose
  `onCreate` or `onResume` reads a story variable (a call given the
  string `"$name"` alone, returning a value). The first such screen in
  the code is the map; `storyengine check -v` counts any others left.
- **When it opens:** if the code hides the button (`setVisibility(8)`
  on the view, or a field it was kept in) with a constant string loaded
  at most 12 instructions before, the map opens once a passage of that
  name has been played in the playthrough, and the code must show it
  again somewhere (`setVisibility(0)`), else the story has no map. A
  constant that is no passage of the story keeps it shut. With no such
  code, it is open from the start. An extra story has its story's map.
- **A map at all:** the story's `<<set>>`s of the screen's variables
  must give a value that shows a marker on it.
- **The screen's run:** its `onCreate`, then its `onResume`, run on the
  story's variables with a small model of what they call: strings,
  `StringBuilder`, `HashMap`, `hashCode` and `equals` (a null's ends the
  way, as its exception would), `findViewById`, `getIdentifier` by the
  app's resources' names, the pictures set on views
  (`setImageResource`, `setImageBitmap`, `setImageDrawable`),
  `setText`, `setTypeface` of an asset's font, `setVisibility`, and
  the app's strings file. A test it can't decide is followed both ways,
  and a way that finishes the screen or starts another is dropped; the
  first way through is the screen as it opens. At most 64 ways and
  20,000 instructions; past those, the map isn't available. Nor is it
  while the way through sets no picture.
- **Places:** a playthrough's places are its variables that a marker
  the screen shows depends on, with their values. A value whose marker
  is no picture is no place.
- **Posts:** the line "[command unlocked: /story map]" is posted, 2
  seconds after the line before it, with no "typing…", when the map
  opens; and the map, a picture alone, after a passage that leaves a
  place still to be posted in the playthrough. Both go just before the
  passage's question, if its last line asks it, else after its lines,
  the line first. Every new playthrough starts over, as speakers'
  pictures do: `/story restart`, starting a story afresh,
  another story, and a rewind too (`/story rewind`, with a label or
  without, to the start or to a checkpoint that is gone, ⏪, or a past
  choice changed). So after one, the map is posted again on coming to
  each place, the first passage played included. The line comes again
  only on reaching the point where the map opens again (for a map open
  from the start, the start), not after a rewind to where it was
  already open. A line still to come when one replaces the
  play is posted by the new one. A rewind to before the map opened
  shuts `/story map` again.
- **`/story map`:** the map of the story on as it is now, a picture
  alone, once it is open; "The map isn't available yet." before, "This
  story has no map." in a story without one, and "No story is on.
  /story lists them." after an ending. It changes nothing in the play.
- **A map of places the story opens** ([chat node
  components](formats/unity-chat-nodes.md)): the map is posted after the line
  that opens a place, though not between the pictures of one gallery nor right
  after a line of the reader's. Each open place has a letter on the map, A for
  the first opened, so a place keeps its letter as more open. The letters are
  storyengine's own, not the app's. `/story map` shows the same.
  - Where the chat shows buttons, there is one under the map for each
    open place, "📍 A. Name", a name too long for a button cut short with
    "…". It leaves the question asked as it is, and goes on working, under
    an older map too, while the place is open and its story on; else a
    press does nothing but say so.
  - Where the chat can also change a post's picture (Telegram, Slack and
    Discord, with a bot new enough), a place's button changes the map's
    own post. A place with pictures shows them one at a time, under
    "**Location:** Name" and what the map says of it, with buttons for the
    map (🌍) and the picture before (⬅️) and after (➡️), each only where
    there is one. A place with none is told of the same way under the map
    itself, its button highlighted; pressed again, it leaves the map
    alone. "Location" is storyengine's own word, in the story's language,
    or English if storyengine lacks it. The map always shows the places
    open now. Text over 1000 characters is cut, to fit a caption; `/story
    map A` shows it all. Each chat's latest 50 maps change so; the
    buttons of an older one post anew.
  - Where it can't, a button posts what the map says of the place and its
    pictures, as one gallery.
  - Elsewhere the places are listed under the map, each after its letter.
  - `/story map A`, in either case, shows a place anywhere, and so does
    `/story map PLACE`: the name can be a part of one, as a contact's
    can, though a place's letter comes before any name. Only a place that
    is open is found. A story whose title is that text starts instead.

  A rewind shuts the places opened since. A play saved before the places
  were kept has those it must have passed, and any its chapter offered
  on a way it didn't take. A map that can't be drawn is left out, and
  the story goes on.
- **`/story profile` and `/story evidence`:** what a story that keeps it ([chat
  node components](formats/unity-chat-nodes.md)) records about each contact. A
  name can be a part of one, from the start of a word; one that fits several
  contacts asks which. The numbers count what was given in the order it came, so
  one stays the same as more comes. What is in lines still to be posted isn't
  shown. A story whose title starts with either word still starts by its title.
  They change nothing in the play. The line that says a command is unlocked
  comes once in a playthrough, after the line that gave it something to show and
  before a menu; a rewind to where it had something already doesn't say it
  again.
- **Contacts in one post:** where the chat can change a post's picture
  (Telegram, Slack and Discord, with a bot new enough), `/story profile`
  posts all the contacts' pictures in one, with a button for each contact.
  A press puts that contact's picture and profile in the same post, their
  button highlighted, and "Contacts" goes back. `/story profile NAME`
  posts it at that contact. A profile over 1000 characters, too long for
  a caption, goes in pages, with ⬅️ and ➡️ between them. A post always
  has a picture, so a contact without one is shown under the picture of
  all. A button stays its contact's as more are met, and works while
  their story is on. The typed list comes instead where the chat can't
  change a picture, where no contact has one, and where there are more
  contacts than the chat's buttons have room for. A press changes
  nothing in the play.
- **Drawing:** the screen's layout as a phone in portrait shows it, 411
  by 820 dp, 1080 pixels across: `FrameLayout`s stacked in one cell,
  `LinearLayout`s in a row or a column by weight, margins, padding,
  gravity, `ImageView` scale types, backgrounds (a colour, a picture,
  a tiled bitmap, a `layer-list`, a 9-patch), and text in the app's
  font where the code sets one, else Android's system font, Roboto
  (embedded, Apache-2.0). Each resource is the one a phone takes: its
  value in the story's language, else in none, at the density nearest
  xxhdpi, from the app's split APKs too. Not drawn: WebP pictures,
  `RelativeLayout`'s rules, other views' own drawing, and characters
  no font has (Chinese, Japanese or Korean text in a font without
  them). A PNG, which keeps its text and lines sharp, or a JPEG
  if that is over 2 MB, drawn smaller till it fits. At most one is
  drawn at a time, and the last 6 are kept; a map not drawn within
  15 seconds of its turn is left out, and the log says so.

An iPhone package's map is found the same way, if its app is written in
Swift, for 64-bit phones, and not encrypted:

- **Which screen:** a storyboard's button sends its screen a message
  whose code opens another of the storyboard's screens by its name
  (`instantiateViewController`), and that one's own code
  (`viewDidLoad`) looks up a story variable. It opens from the start if
  none of its code hides or shows the button (then a button hidden in the
  storyboard has no map), else once a passage named in the code that
  does has been played.
- **The screen's run:** its `init(coder:)`, then its `viewDidLoad`, run
  by the interpreter that runs macros, on the story's variables, the
  app's strings file and the story's language. What they set is kept:
  a view's picture (none, where the app has no picture by that name),
  its text, and whether it is hidden. Code that calls what the
  interpreter doesn't know has no map.
- **Places:** the variables without which a picture would be another.
- **Drawing:** the storyboard's views (`.nib` files) where it lays them
  out, each `UIImageView`, `UILabel` and `UIButton` with its background,
  colour, picture and font: the app's own font if it has it, else
  Roboto. The size is the storyboard's own; the rules that move views
  for other sizes of phone aren't followed, and what is empty on every
  side of them is left out.
