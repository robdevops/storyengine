# The story format

Stories are Twee: plain text, split into passages. It's the text form of
[Twine](https://twinery.org) 1 and [Tweego](https://www.motoslave.net/tweego/)
stories, so you can write in Twine and export, or write by hand.

```
:: StoryTitle
The Relay Station

:: Start
Is this channel open?
I'm Mara. I keep the relay station on the ridge running.
<<choice [[Of course. What can you see?|Look]]>> | <<choice [[What do you need first?|Plan]]>>

:: Look
<<set $calm = 1>>
Thanks. Deep breath.
[[Plan]]

:: Yard
Heading out now. Back soon.
[[delay 2m|Shed]]

:: Shed
<<if $calm is 1>>Slow and steady.<<else>>My hands are shaking.<<endif>>
It caught! The lights are coming back on.
```

## Passages

- **`:: Name`** starts a passage. Anything after the name in `[tags]` or
  `{…}` is ignored. A name written `[[Name`, a typo some apps read past,
  is read as `Name`; a header with no name is left out with its text.
  `storyengine check` reports both.
- **Where it starts:** the story starts at `Start`, or the first passage
  if there's no `Start`.
- **Title:** `StoryTitle`'s text is the story's title; if there are two,
  the first. Without one, the file's name is used. A build stamp at its
  end, a last word of six or more digits, is left out: `Alice 240101`
  is `Alice`.
- **`StoryInit`:** runs once before `Start`, for setting variables; its
  links are not followed.
- **`StoryBusy`:** posted as each `[[delay …]]` of 30 seconds or more
  starts, such as `[Bob is busy]`, in italics; a shorter delay is
  silent. It may use `$variables` and `<<if>>`, so it can change as the
  story goes, like for another character, and `_speaker`, the
  speaker of the last line posted (below); a `<<set>>` in it changes
  nothing. Empty, or without one, `[user is away]` is posted.
- **`StoryBusyLong`:** if there is one, posted in place of `StoryBusy`
  at a delay of an hour or more.
- **`StoryWaiting`:** posted to remind the reader of a question left
  unanswered, an hour after it is asked and again a day later, such as
  `[Bob is waiting for you.]`, in italics. Like `StoryBusy`, it may use
  `$variables`, `<<if>>` and `_speaker`, the speaker of the question's
  last line, by its tag or `<<d>>` ID in lower case (`""` for none):
  `<<if _speaker is "bob">>[Bob is waiting]<<else>>[Alice is
  waiting]<<endif>>`. A `<<set>>` in it changes nothing.
  Empty, or without one, `[Waiting for your answer.]` is posted.
- **`StoryCheckpoints`:** where a story can be rewound to, as links whose
  text is the button's label:

  ```
  :: StoryCheckpoints
  [[Start of Day 2|daytwo]]
  [[Start of Day 3|daythree]]
  ```

  `Start` is always the first, labelled "Start of Story" unless a link
  to it here gives another label; `[[Start]]` gives none, but
  `[[Start|Start]]`, its text written apart, is labelled "Start". A
  rewind restores `_speaker` as it was on reaching the checkpoint. Reaching a checkpoint saves
  the variables as they are on entering it. An ending offers a rewind to
  each one reached, with those variables; `/story rewind` goes to the
  last. A label is shown after "⏪ " on a button, so past 30
  characters it is cut there; `/story rewind <label>` takes it whole.
- **`StoryEndings`:** the story's endings, as links whose text, if any,
  names the ending:

  ```
  :: StoryEndings
  [[Rescued|saved]]
  [[lost]]
  ```

  The story ends once a listed passage's lines are sent, without
  following its links; useful where every ending leads on to one shared
  last passage. "— The End: Rescued —" is posted for a named one. A
  passage with no links is still an ending too. `storyengine check`
  doesn't report a passage only listed endings lead to as unreachable.
- **`StorySpeakers`:** the tags that mark who speaks, a line each, the
  tag's name, `:` and the speaker's name:

  ```
  :: StorySpeakers
  alice: Alice
  bob: Bob
  ```

  A line in `<alice>…</alice>` is then shown after the speaker's name,
  in bold: `**Alice:** line`. A tag open at the end of a line, or never
  closed, goes on to the lines after it; a speaker's tag opened in a
  line names that line's speaker over one left open before it. Tags it
  doesn't name are shown as below.

  `<<d alice>>…<<endd>>` marks a line as Alice's too: wherever it is on
  the line, the whole line is hers, and it goes on to no other line,
  with or without its `<<endd>>`. An ID `StorySpeakers` doesn't name,
  like `<<d system>>`, is shown plain.
- **`StoryEndMarker`:** words, a line each, that mark an ending where
  a line of a passage is one of them alone, case aside, like
  `THE END`. The line is never posted, and the story ends at its
  passage, unless a link before it in the passage is taken, which goes
  on as usual; a link after it is not taken, and `check` reports it. A
  marker in a tag, `<alice>THE END</alice>`, is one too. A line that
  is only the words game over, written as one word or joined by an
  underscore (not as two words), or as Korean (with a space between or
  none), Japanese, Chinese, Russian, German, French or Spanish write
  them, case, bold, italics and the number of spaces between their words
  aside, is a marker in any story, as the apps' own engine has it. The
  web player takes only the English one.
- **`StoryExtras`:** other stories that start at one of the story's
  passages, each with a title of its own, as links whose text is the
  title, and, after `^`, if any, the line that offers it:

  ```
  :: StoryExtras
  [[Bob's Night^Bob has a story of his own too.|Night]]
  ```

  Each is listed as a story of its own, just after the story, in the
  same languages, and has the story's `released:` date. It starts
  afresh at its passage, after `StoryInit`, none of the story's
  variables kept, with its own endings found, and
  rewinds within it: its checkpoints are the
  story's it can reach, its passage first, labelled "Start of Story"
  unless `StoryCheckpoints` gives it a label. Each ending of the story
  offers it, after its rewinds: a "▶️ Bob's Night" button, or, where
  there are no buttons, the command that starts it, `/story "Bob's
  Night"`; the line after `^` is posted with the ending. An ending
  offers at most 5. Its id is the story's with `.extra` and its link's
  place in `StoryExtras` added before its language code:
  `mygame.extra1_en` for `mygame_en`, `relay.extra2` for `relay`'s
  second. The languages of an extra story are those with its place in
  their `StoryExtras`, so keep the links in one order in each; like a
  story's languages, they are listed with one title, the one most of
  them have, or else the English one; an ending's button shows its own.
  Give each a title no other story has, its own story's included, or
  `/story "Title"` can't tell them apart. `storyengine check` names
  each, with its count of endings, and doesn't report the passages one
  reaches as unreachable. A link with no title, to a passage that isn't
  there or to a special passage, or to a passage an earlier link names,
  is left out, and check says so, as it does of an extra story with its
  story's title.
- **`StorySettings`:** settings, a line each, `name: value`:
  - `choices: joined` makes only links joined by `|` on one line, like
    `[[Yes|A]] | [[No|B]]`, a choice, as some apps read Twee: any other
    link goes straight on, the first one taken winning, even where
    other links follow it. As those apps do, a passage is played only
    to the end of its first line with a link outside any `<<if>>`:
    the lines, macros and links after it are not, and `storyengine
    check` reports them.
  - `default speaker: alice` makes a line in no speaker's tag or
    `<<d>>` Alice's, unless it is wholly in square brackets.
  - `never ask: $age, $email` names variables a `<<textinput>>` never
    asks for, like personal data: such a `<<textinput>>` is left
    out, as if declined.
  - `busy: every delay` posts the busy line at every delay, not only
    from 30 seconds.
  - `released: 2019-03-07` is when the story came out: `/story` lists
    the stories oldest first, and those with no date after them. The
    date may also be written `7 March 2019`, `March 7, 2019`, with the
    month cut to three letters or not, or as `2019-03`, `March 2019` or
    `2019`, which count as their first day. Give each language's file
    the date: a story in several is listed by the earliest of theirs,
    and the bot's log and `storyengine check` of its folder say when
    they differ. A date it can't read leaves the story undated, and
    `storyengine check` reports it. An extra story (`StoryExtras`) has
    its story's date, and is listed just after it whatever its date.
  - `formerly: mygame_en` names ids the story had before, a comma or
    space between two: when the engine starts, saves kept under one of
    them that no story has now move to this story, as when a game's
    folder is replaced by its package in the stories folder itself
    (Game packages, below). Put it in each language's add-on, with that
    language's old id; its extra stories' saves move with it.

  Other settings in it are ignored.
- **A name defined twice:** the later passage replaces the earlier, as
  in Tweego. The checker says so.

## Text

Each line of a passage is one message. It's sent after a pause that grows
with its length, the time to read it, or, if the line before it is
longer, the time to read that one.

An HTML-like tag pair, such as `<green>…</green>`, marks text shown
another way: it becomes bold, `**…**`, unless `StorySpeakers` names it
as a speaker's. A line wholly in square brackets, like `[signal
lost]` but not `[Alice] and [Bob]`, is shown in italics. `<br>` (or
`<br/>`) starts a new line, `<hr>` is dropped, and a tag that isn't
closed in the passage, like `<Bob>`, is shown as written. A `[[` with
no `]]` on its line, a link broken by a typo, is left out with the text
after it on that line; a macro after it still runs. So is a second `[[`
before a link's own, as in `[[[[Go|A]]`: the link starts at the last
one; but one just after a link's `|` or `->`, as in `[[Go|[[A]]`, a
typo some apps read past, is dropped, and `storyengine check` notes it.
A link's text and its reply show tags the same way; a link with no text,
`[[|Bob_waits]]`, shows its passage's name, `_` as spaces, and
`storyengine check` reports it.

## Links: what happens next

| Link | What happens |
|---|---|
| `[[Target]]` or `[[text\|Target]]` | goes straight on to Target |
| `[[delay 2h\|Target]]` | waits 2 hours, for real, then goes on |
| `<<choice [[text\|Target]]>>`, two or more | the reader picks one; a `\|` between or after them is ignored |
| two or more plain links | also a choice, unless `StorySettings` has `choices: joined` |
| `<<textinput $name "[[text\|Target]]">>` | the reader types an answer (below), kept in `$name`, then goes on to Target |
| no link | the story ends here |

- **Delays:** written like `30s`, `15m`, `2h`, `1h30m`, `1.5h` or `1d`,
  from 1 second to 30 days. A link is a delay only if its whole text is
  `delay` and a length: `[[Delay the launch|Target]]` is an ordinary
  link, and `storyengine check` notes it.
- **Pauses:** a delay link with no passage, `[[delay 4m]]` or
  `[[delay 4m^Bob is away]]`, outside any `<<if>>` and
  `<<silently>>`, waits there, then the passage goes on: the engine
  splits the passage at it, the rest becoming a passage named after it
  and ` ~1`, ` ~2`…. In an `<<if>>` it is an ordinary link, and
  `storyengine check` reports it. A `<<display>>` of a passage with a
  pause brings the pause along, its link taking over the passage that
  shows it; check warns of it.
- **Typed answers:** `<<textinput $name "[[text|Target]]">>` asks the
  reader to type an answer, the text before it on its line asking it:
  `My name is <<textinput $name "[[OK|Greet]]">>.`. The next message
  the reader sends is the answer: one line, without `*`, `_`, `<`, `>`,
  `[`, `]` and other marks, at most 40 characters. It is kept in
  `$name`, said as the reader's reply, the asking text, the answer and
  the text after the macro (or `.`): "➜ My name is Alice.", and the
  story goes on to Target. A passage with one asks it whatever links it
  has. `never ask` in `StorySettings` leaves one out, as does
  `<<silently>>` around it, which check notes.
- **Link forms:** `[[text->Target]]` and `[[Target<-text]]` work too.
- **Replies:** in `[[Yes^Loud and clear, Bob|Target]]`, the text after
  `^` is what the player says by the choice, its button showing `Yes`;
  a delay's, `[[delay 2h^Bob is out|Target]]`, is its busy line, posted
  in brackets as the delay starts.
- **Endings:** a passage with no links, or one `StoryEndings` lists, is
  an ending; so is one with no link before an end marker
  (`StoryEndMarker`). One whose links are all in branches, as in an
  `<<if>>` with no `<<else>>`, ends the story where none is taken; it
  counts as an ending for a chat once it has ended there, so the total in
  "N of M endings found" can grow as a chat finds one. It stops counting
  if a newer version of the story gives it a link outside a branch. The story
  posts "— The End —" (with its name, if it has one) and how many of its
  endings the chat has found.
- **A stray `>>`** just after a link, as in `[[text|Target]]>>`, is left
  out, and `storyengine check` warns of it.

## Variables

- **`<<set $v = 1>>`** sets a variable. Also `<<set $v to "text">>`,
  `<<set $v = $v - 1>>`, `+=`, `-=`, and several separated by `;`.
- **Conditions:** `<<if $v is 1>> … <<elseif $v gt 2>> … <<else>> …
  <<endif>>` (`<</if>>` works too). They can be on one line or across
  lines, and can be nested.
- **Operators:**
  - `is`, `eq`, `==`, `===` and `=` (equal);
  - `is not`, `isnot`, `neq`, `!=` and `!==` (not equal);
  - `gt`, `gte`, `lt` and `lte`, also `>`, `>=`, `<` and `<=`;
  - `and` and `&&`, `or` and `||`;
  - `not` and `!`, which bind tighter than the rest, as in JavaScript:
    `!$a == 1` is `(!$a) == 1`;
  - `+`, `-`, `*`, `/`, `%` and brackets.
- **Unset variables:** a variable that was never set is 0.
- **Words:** a word no expression knows, like `garden` in `<<set
  $place to garden>>` or `<<if $place is garden>>`, is its own text,
  `"garden"`, as apps reading Twee have it; `storyengine check` notes
  each such word, in case it is a typo for a variable. A `<<set $v ==
  1>>` sets `$v`, and `<<set v = 1>>` sets `$v`, as they do too; check
  notes both.
- **`_name`:** a temporary variable, apart from `$name`. It lasts until
  the next passage is entered, and isn't saved. It's not shown in text:
  use `<<print _name>>`.
- **`<<silently>> … <<endsilently>>`:** runs the macros inside and shows
  nothing.
- **`$name` in text:** shows its value. A name never set is shown as
  written.
- **`<<print $v + 1>>`, `<<= $v>>` and `<<$v>>`** show a value, worked
  out like a condition; a variable never set, printed alone, shows
  nothing.
- **`visited()`:** how many times the passage being played has been
  entered in this playthrough, this time included: `<<if visited() gt
  1>>Back again?<<endif>>`. `visited("Hall")` counts another passage's.
  The counts are saved with the variables, and a rewind or a past choice
  goes back to them as they were there.
- **`either("a", "b", …)`:** one of its values, picked at random each
  time it is worked out: `<<set $pet to either("cat", "dog")>>`.
- **`random(1, 6)`:** a whole number from the first to the second, at
  random.
- **`<<display "Name">>`** (or `<<display Name>>`) shows passage Name
  there, as if its text were written in its place: its lines, macros
  and links, with the same variables. A passage only shown so is not an
  ending, nor reported as unreachable; one that isn't there shows
  nothing, and `storyengine check` reports it. Nested more than 8 deep,
  it shows nothing, so a passage that shows itself stops.
- **A line starting `//`** is a comment, never shown.
- **Other macros** are ignored.

## Languages

A story in several languages is a file for each, named after its
language: `mystory_en.twee`, `mystory_de.twee`, or `mystory.de.twee`,
the code after the last `_` or `.`, each with the same `StoryTitle`. The
codes are `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`,
`ru`, `uk`, `ja`, `ko` and `zh` (or `cn`). The list shows them as one
story with a flag for its language, and `/story mystory_de` still starts
one. Each has its own add-on file, such as `mystory_de.add.twee`.

A game's files can also go in a folder named after the game, with their
own names, so two games whose files have the same names don't clash:

```
stories/mygame/
  StoryData_en.txt
  StoryData_en.add.twee
  StoryData_de.txt
```

- **Ids:** each file is a story, its id the folder's name, `_` and the
  language its name ends in, as above, in lower case: `mygame_en`,
  `mygame_de`. A file whose name ends in no language is the story
  `mygame`, listed apart, unless it is an older copy of one language's
  file: if 90% or more of its passages, of that language's alone, are
  each a passage of the same name and text there (line endings,
  trailing spaces and a byte order mark aside, in any order), it is
  not listed, nor is its add-on, `storyengine check` says so ("an
  older copy of the _en story (19 of 20 passages the same); not
  listed"), and its saves, and its extra stories', move to that
  language's. Two files with one id, like `a_en.txt` and
  `b.en.twee`, are one too many: the second by name is left out. A file
  in the stories folder itself keeps its id over a folder's.
- **Title:** the `StoryTitle` most of the files have, or, on a tie, the
  English one's, so they are listed as one story even if a translation
  has its own; with none, the folder's name.
- **Add-ons:** beside each file, named after it: `StoryData_en.add.twee`.
  Failing that, the one add-on in the folder whose name ends in the
  file's language code is its add-on, whatever the rest of its name:
  `notes_en.add.twee`. Two that end in the same code give neither.
- A `.txt` file with no `::` passage line, like notes or a licence, is
  ignored.
- A folder with `waypoints_XX.json` files is a story in that format
  (below), and its Twee files are ignored.
- `storyengine check stories/mygame` checks each file with its add-on,
  and says what it left out.

### Game packages

A game folder can hold the game's Android package in place of its story
files: a zip of split APKs (`base.apk` and `config.*.apk`), an `.xapk`,
`.apks` or `.apkm`, one `.apk`, the unzipped `base.apk`, or the app
unpacked, with `assets/` in it. Its story files are read from the top of
`assets/`: of the zip, else of its `base.apk` or
`splits/base-master.apk`, else of its only other `.apk` but a config's.

- **Ids, titles and saves:** as if those files had been copied into the
  folder: `stories/mygame/game.zip` is `mygame_en` if its
  `assets/` has `StoryData_en.txt`, or `waypoints_en.json`.
- **Add-ons:** in the folder, named after the file,
  `StoryData_en.add.twee`, or after the id, `mygame_en.add.twee`; the
  first wins if both are there. (This goes for a folder of Twee files
  too.) A Twee story gets passages derived from the package (below),
  which an add-on's replace.
- Only story files are read: Twee files with a `::` line, and the
  waypoints, categories and strings files, JSON or Android XML; and the
  APK's code (below). Others are left out, without a note.
- A folder with story files of its own is read from those, and its
  package left out, with a note. Of two packages, the first with story
  files is read: `assets/`, then `base.apk`, then the others by name.
  Hidden files, like `._game.zip`, are not packages.
- A package file can also go in the stories folder itself, with no
  folder of its own (below).
- A nested APK may hold up to 256 MB, a story file 64 MB, and a
  package's story files 256 MB in all.
- `storyengine check stories/mygame`, or `stories/mygame/game.zip`,
  says why a package is not read, or can't be.

#### A package in the stories folder itself

A package file put straight in the stories folder, `stories/game.zip`,
is read as a game folder's is, but its id is made from the app's
package id, in the `AndroidManifest.xml` beside its `assets/`, so it
stays the same when the file is renamed:

- **Id:** the package id's last part, in lower case: `org.example.alice`
  is `alice`, its stories `alice_en`, `alice_de`. Last parts that only
  name a store, `google`, `goog`, `android`, `amazon`, `play`, `gp` or
  `app`, are dropped first, and the last part loses a `google`, `goog`,
  `android` or `amazon` it ends in, if 3 letters are left:
  `org.example.alice.google` and `org.example.alicegoog` are `alice`
  too. A character other than a letter or digit is `-`, and an id is
  cut to 28 characters.
- If a folder or a story file in any language in the stories folder has
  that id (`alice`, `alice_fr.twee`), or another package's app wants it
  too, it takes the last two parts joined by `-`, `example-alice`, then
  three, and so on; both packages do, so an id depends on the apps
  there, not on the files' names. A package with no id left is left
  out. The log and `storyengine check` of the package say why. A folder
  or story file added later takes the id from a package that had it, and
  that package's saves stay under it: give the new one another name.
- A second package of the same app is left out: the first by file name,
  in any case, is read, so to replace a game's package, remove the old
  one. So is a package of an app a game folder's package is.
- A package with no manifest, or one that can't be read, takes its
  file's name: `Alice Game.zip` is `alice-game`.
- **Add-ons:** beside it, named after its id, `alice_en.add.twee`, or
  after the package file, `Alice Game_en.add.twee` for `Alice Game.zip`,
  unless that name is a story file's or another package's by its id;
  the first wins if both are there. `StoryData_en.add.twee` is not one:
  in the stories folder that name is a story file's add-on. To keep a
  game's add-ons in a folder, put its package in that folder too: it is
  a game folder, named as you like.
- **Saves:** a game folder's stories moved here get new ids, so their
  saves stay under the old ones, unless each language's add-on names
  its old id: `formerly: mygame_en` in its `StorySettings`. Its extra
  stories' saves move with it.
- `storyengine check stories/game.zip` reads it this way when its folder
  is `STORY_DIR`, or, with `STORY_DIR` not set, is named `stories`;
  else as its folder's game package. Checking it reads every package in
  the folder, and each game folder's, to give each its id.

#### Passages derived from a package

A Twee story read from a package gets the special passages an add-on
would give it, as far as the package's own files say: its Android
strings file, `assets/strings_XX.xml` of its language (English for a
file in none), its code, the APK's `classes*.dex` files, and the story
itself. Each is found by the shape of what holds it, never by a
game's names, and a rule that finds nothing, or more than one answer,
makes nothing:

- **`StoryTitle`:** the story's own, without a build stamp at its end
  (as any story's), in title case: a word of Latin letters in capitals,
  longer than three letters (of any length in a title with no Latin
  letter in lower case), gets only a first capital, and `a`, `an`,
  `the`, `and`, `or`, `of`, `in`, `to`, `on`, `at`, `for`, `by`, `with`,
  `but` and `nor` are lower case inside the title, but not first, last
  or after a colon; a word in mixed case or another script is left as
  it is. Made only if that changes it. An add-on's `StoryTitle` is
  taken as written.
- **`StoryBusy`, `StoryBusyLong`, `StoryWaiting`:** the text of the one
  id `story_NAME_is_busy`, `story_NAME_is_busy_long` or
  `story_NAME_is_waiting_for_you`; or, with one for each speaker, NAME
  each speaker's name id, an `<<if _speaker>>` with a line for each,
  that of the speaker the story tags most for any; or, with two ids the
  code chooses between, getting a `$variable` the story `<<set>>`s to a
  value equal to a number, comparing it with that number and loading
  one id next, the other where it branches to, and where it goes if
  the variable is null, `<<if $variable is N>>` with the line if equal,
  else the other.
- **`StorySpeakers`:** the tags the code compares, each before passing
  on the id of a speaker's name, in the strings file, in the method
  naming the most tags the story has: those it tags, and the one it
  never tags but with a busy or waiting line, the `default speaker:`.
  Where the code names no one, but one method of it compares two or
  more of the story's tags, the most, each of those its text names: in
  the package's English story (else its first with a language; one
  with none follows its own text), the name, a word with a capital the
  text never writes in lower case, nor in lower case without a last
  `s`, starting with the tag, the one written most, unless it is
  written before a name more often than not, a title, and a name is
  written after it; else the name written most after a word starting
  with the tag; a
  tag, a colour's say, with neither written twice is no speaker's. In
  another language, the string of letters written in the lines (or
  passages, if their lines don't pair) of the same name as those the
  English name is in, matching them best; or the word starting it, or
  that it starts, the one written most as a word, if it matches them
  three quarters as well. A name found after its tag's word is matched
  without the lines that word is in.
- **`StoryCheckpoints`:** in the one method of the code that loads a
  `dialog_rewind_option_` id and either passes each with a passage's
  name, or fills one list of passages, labelled `…_2`, `…_3`… by its
  place; an id it loads alone (`…_1` for a list) labels `Start`. Or
  the labels of the one method putting a `dialog_rewind_` id under
  each of one key numbered 0, 1…, in order, each with the passage that
  the one method calling one callee as many times, with no string,
  names before that call, in order: `Start` for none first. Nothing in
  the code ties the two methods but this order.
- **`StoryEndings`:** each passage whose one way on is a passage with no
  links whose every line is an end marker, unnamed.
- **`StoryExtras`:** the one passage the code names that no path from
  `Start` reaches, nor another so named that it doesn't reach back,
  titled by the strings file's `…_upsell_button` and offered by its
  `…_upsell`.
- **`StorySettings`:** `choices: joined` if the code has a regular
  expression of two links joined by `|`, and the `default speaker:`
  above.

They are a layer between the story and its add-on: an add-on's passage
replaces one derived, and an add-on's `StorySettings` line one of the
same setting, so an add-on of `released: 2019` alone keeps the rest; an
add-on's `StorySpeakers` replaces the `default speaker:` derived too.
`released:` is never derived: a package holds no date. `storyengine
check` lists what was derived, and `-v` how, and whether the add-on's
passage, played in its place, is the same: one that is can go. A story
in a folder of its own files gets none.

A waypoints story's `StoryTitle` waypoint, one text entry of a string
that nothing leads to, is its title, in a package or a folder, without
a build stamp, in title case as above.

## Add-on files

To add to a story without changing its file, put a file beside it with
the same name ending `.add.twee`: `mystory.add.twee` for `mystory.twee`,
`mystory.tw` or `mystory.txt`. Its passages are added to the story when
it loads, and replace any of the same name, such as `StoryEndings`,
`StoryBusy`, `StoryCheckpoints`, `StorySpeakers`, `StoryEndMarker`,
`StoryExtras` or `StorySettings` for a story that has none, or a fixed
passage. A
`StoryTitle` in it is the title. It is not a story of its own, and
`storyengine check` checks it with its story.

## Stories in the waypoints/categories JSON format

A story can also be a folder of JSON files: for each language `XX`, a
`waypoints_XX.json` and a `categories_XX.json`, and, if it has one, a
`strings_XX.json`. Other files in the folder are ignored. The engine
turns each language into a story as if written in Twee, so everything
above, from endings to rewinds, works the same.

```
stories/garden/
  waypoints_en.json
  categories_en.json
  strings_en.json
  waypoints_de.json
  categories_de.json
  garden_en.add.twee
```

| File | What it holds |
|---|---|
| `waypoints_XX.json` | the story: each waypoint's entries (below) |
| `categories_XX.json` | the choices' buttons (below) |
| `strings_XX.json` | optional: an app's strings, from which the story's busy and waiting lines and its checkpoints are made (below) |
| `NAME_XX.add.twee` | optional: the language's add-on |

- **Ids and title:** each language is a story, its id the folder's name,
  `_` and the language, in lower case: `garden_en`, `garden_de`. They
  are listed as one story, titled with the folder's name, unless an
  add-on's `StoryTitle`, or the story's own, names it: then by the title
  most of them have, on a tie the English one's.
- **Add-ons:** `NAME_XX.add.twee`, in the folder, as for a Twee story
  (any name, as long as it is the only one ending in that language):
  `StoryTitle`, `StoryEndings`, `StoryCheckpoints`, `StoryBusy`,
  `StoryWaiting`, `StorySpeakers` (below), and `StorySettings`, for
  `released:`. Its links name waypoints. Its passages replace those made
  from the strings file.

`waypoints_XX.json` maps each waypoint's name to its entries, played in
order. The story starts at `Start`.

```json
{
  "Start": [
    {"type": "dialog", "js": "\"alice\""},
    {"type": "text", "js": "\"Hi, it's Alice. Can you hear me?\";"},
    {"type": "delay", "js": "30000"},
    {"type": "text", "js": "\"Still there?\";"},
    {"type": "choice", "js": "\"hear\""}
  ],
  "Yes": [
    {"type": "void", "js": "gameData.story.heard = true;"},
    {"type": "if_block", "js": "engine.visited() > 1"},
    {"type": "text", "js": "\"<i>Again</i>, Bob?\";"},
    {"type": "else_block"},
    {"type": "text", "js": "\"Great!\";"},
    {"type": "endif_block"},
    {"type": "waypoint", "js": "\"End\""}
  ],
  "End": [
    {"type": "text", "js": "\"Bye.\";"},
    {"type": "game_over", "js": ""}
  ]
}
```

`categories_XX.json` holds the choices: each category's actions are its
buttons, `title` the text and `identifier` the waypoint it leads to.

```json
[{"identifier": "hear", "actions": [
  {"identifier": "Yes", "title": "Loud and clear", "short": "Loud and clear", "full": "Loud and clear", "destructive": false},
  {"identifier": "End", "title": "Not really", "short": "Not really", "full": "Not really", "destructive": false}]}]
```

The entries:

| Type | What it does |
|---|---|
| `text` | a line: `js` is a JavaScript string, `"…";`, with its escapes; `<i>…</i>` is shown in italics. Strings and `gameData.story.v` joined with `+` work too |
| `dialog` | who speaks the next `text` entry, by ID, even past a delay or into the next waypoint; the lines after that are the story's own |
| `choice` | the category whose actions are the choices |
| `waypoint` | goes on to that waypoint once the waypoint's path is played, as the engine plays it: if anything shown follows it there (a line, a choice, a delay, another `waypoint`, an ending, music…), it is not taken, the last one with nothing shown after it deciding; what only sets variables after it runs first |
| `delay` | waits that many milliseconds, with the busy line, however short; then a `waypoint` with nothing shown after it is a timed jump, and text goes on after the wait |
| `if_block`, `else_if_block`, `else_block`, `endif_block` | conditions, which nest |
| `void` | `gameData.story.v = true`, `false`, a string or a number; `v++`, `v--`, `+=` and the like |
| `game_over` | an ending, there |
| `text_input` | asks for personal data: never asked; the story goes on to its `waypoint`, as if declined, and a line that would show the answer is left out |
| any other type, like music, layout, web links or network checks | left out, and counted by `storyengine check` |

Conditions take `gameData.story.v` (as `$v`), strings, numbers, `true`,
`false`, `==`, `!=`, `<`, `>`, `<=`, `>=`, `&&`, `||`, `!` and
`engine.visited()`, the waypoint's `visited()`. Values may also be
`engine.either(…)`, the engine's `either(…)`: one of its values, at
random.

**Speakers.** A `dialog` entry names the speaker of the next `text`
entry only, all its lines. Every other line is the story's own voice,
and posts plainly. `system`'s lines are in italics, as a line wholly in
square brackets is. Anyone else's start with their name in bold,
however many lines they have: `**Bob:** line`. The name is the ID
with its first letter in capitals, or as an add-on's `StorySpeakers`
names it, a line each:

```
:: StorySpeakers
bob: Robert
```

Where who speaks depends on the path taken, the line picks its style as
it is played.

**What is skipped.** A statement or condition the engine can't run,
like an array or a function other than `engine.visited()` and
`engine.either()`, is
skipped, and a condition taken as false. `storyengine check
stories/garden` checks each language, and says what it skipped and left
out as counts, like "skipped: 1 array assignments, as arrays aren't
supported", without the story's text.

**The strings file.** `strings_XX.json`, for the language of
`waypoints_XX.json`, is a flat JSON object of ids and their text. The
engine makes four special passages from it, as if the story had them,
so an add-on's passage of the same name still replaces them:

- **`StoryBusy`:** the text of the one id like `story_…_is_busy`,
  for instance `"story_bob_is_busy": "[Bob has gone fishing]"`; an id
  ending `_is_busy_long` doesn't count.
- **`StoryBusyLong`:** the text of the one id like
  `story_…_is_busy_long`, posted at a delay of an hour or more.
- **`StoryWaiting`:** the text of the one id like
  `story_…_is_waiting_for_you`.
- **`StoryCheckpoints`:** `dialog_rewind_option_1`,
  `dialog_rewind_option_2` and so on, from 1 till one is missing, are
  the labels. Their waypoints come from the one array of waypoint
  names, of the same length as the labels, set in a `void`, as in
  `gameData.story.marks = ["Garden", "Shed"];`: label 1 is the first
  waypoint's, and so on. The passage is written as links,
  `[[label|waypoint]]`, as above; that array isn't counted as skipped,
  unless an add-on's `StoryCheckpoints` replaces the one made. A label
  for `Start` replaces "Start of Story", and a waypoint listed twice is
  one checkpoint: its later labels are left out, and `storyengine
  check` says so.

Where two ids match for `StoryBusy` or `StoryWaiting`, as for two
characters, or no array or more than one fits the labels, that passage
isn't made, and `storyengine check` says why. Other ids are ignored. The
text is shown as written: a `[[`, `<<`, `$` or `::` in it is text, and
control characters are left out; a line wholly in square brackets is in
italics, as usual. A label has its `<i>` tags left out, and a `]]` or
`>>` broken by a space, as a choice's text has. A strings file that isn't
a JSON object of strings is skipped, and reported by `storyengine
check`; the story plays without it. One with no waypoints file in its
language is ignored, and `storyengine check` of the folder says so.
`storyengine check` lists what it made, as notes like "strings: made
StoryCheckpoints, 3 checkpoints".

Inside, a pause mid-waypoint becomes a passage of its own, named after
the waypoint and ` ~1`, ` ~2`…; an ending inside a branch, ` ~end`. A
waypoint whose name Twee can't take is named `~` and the name escaped.

## Checking a story

```
storyengine check mystory.twee
```

It reports:

- links to passages that don't exist;
- a passage name defined twice;
- passages nothing leads to, a line for each block of them linked
  among themselves: the passage it starts at, how many others it holds,
  and its other starts, if any, or that it only loops; a block of one
  passage reads `"Name": no path from Start reaches it`, and
  `storyengine check -v` lists each passage on a line of its own;
- an `<<if>>` or `<<silently>>` with no end;
- a second `<<else>>`, or an `<<elseif>>` after `<<else>>`, in one
  `<<if>>`, which are never taken;
- a `<<` with no `>>` on its line: a macro must be on one line;
- a `[[` with no `]]` on its line: a link must be on one line;
- a link after an end marker, which is never taken;
- a passage whose one link leads straight back to it;
- a stray `>>` after a link;
- a link starting `delay` that isn't a delay, and bad conditions;
- variables read but never set, and a `visited("name")` of a passage
  that isn't there;
- typos it reads past: a `[[` in a header or a link's passage, `==` in
  a `<<set>>`, a variable without its `$`, and each word read as text;
- a link with no text, a `<<display>>` of a passage that isn't there or
  that has a pause, and a malformed `<<textinput>>` or one in
  `<<silently>>`;
- with joined choices, what follows a passage's first line with a link;
- a story with no ending;
- for a folder story, what it skipped, and what it made from its
  strings file (above), or derived from its game package, with `-v`
  how, and how it compares with the add-on's.

The bot also checks each story when it starts, and writes how many
problems it has to its log.
