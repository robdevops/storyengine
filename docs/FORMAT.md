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

A story can also be written as a chat, with pictures, groups and waits
on lines of their own, in Twee or in ink: see [The chat
format](#the-chat-format).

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
- **`StoryAfterEnd`:** posted after an ending, as an app's reminders to
  play again: a line that is only a delay link with no passage,
  `[[delay 0.5h]]`, waits that long, counted from the one before, and
  the lines between two such delays are one post, in italics if
  bracketed, notifying:

  ```
  :: StoryAfterEnd
  [[delay 0.5h]]
  [Play again?]
  [[delay 12h]]
  [Bob is still waiting.]
  ```

  They are rendered as the story ends, so they may use its `$variables`,
  `<<if>>` and `_speaker`, like `StoryWaiting`. One due at night (22:00
  to 08:00, the bot's time) waits till morning, and one past the posting
  window is dropped, never moved (docs/DETAILS.md).
  Playing again, or `/story stop`, ends them. A line that looks like a
  delay but isn't one, or has another link, is left out, and `storyengine
  check` reports it.
- **`StoryStatus`:** a header the story's app shows above it, like
  `BEAT <<print $beat * 5 + 50>>`: posted in brackets, in italics,
  with a question, before it, when its text has changed since it was
  last posted, and before the ending. Like `StoryBusy`, it may use
  `$variables` and `<<if>>`; a `<<set>>` in it changes nothing; its
  lines are joined into one, and empty, it isn't posted.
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
  last, during a story too once the chat has reached an ending of it
  (as in the apps; docs/DETAILS.md). A label is shown after "⏪ " on a
  button, so past 30 characters it is cut there; `/story rewind <label>`
  takes it whole.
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

  A line with no tag before its `:` (`: Alice`) names the speaker of
  the untagged lines: where no Telegram reply keyboard is in use, each
  of them is shown as `**Alice:** line` too. The Fungus reader takes
  this name from the dialog of the speaker with the most lines.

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
  underscore (not as two words), or as Korean writes them (with spaces
  between or none), case, bold and italics aside, is a marker in any story, as the apps' own engine has it, and so
  does the web player.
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
  - `player speaker: me` makes the lines of the speaker `me`, by tag
    (`<me>…</me>`, named in `StorySpeakers` or not), `<<d me>>` or
    `default speaker:`, the reader's own: each is posted as a chosen
    reply is, "You: line", with no name and no "typing…"
    (docs/DETAILS.md). `_speaker` is `me` after one. On a reply
    keyboard, lines of it in a row are one key, joined with a period
    where a line ends in no mark of its own.
  - `kept: $count, $won` names variables the story remembers across
    playthroughs, a comma or space between two (Variables, above).
  - `never ask: $age, $email` names variables a `<<textinput>>` never
    asks for, like personal data: such a `<<textinput>>` is left
    out, as if declined.
  - `busy: every delay` posts the busy line at every delay, not only
    from 30 seconds; `busy: own only` posts none at a delay, however
    long, but one its link gives itself (`[[delay 2h^Bob is out|Shed]]`).
  - `pace: 1s + 50ms a character` is how long a line takes to read:
    the line after it waits that, one second and 50 milliseconds for
    each of its characters here, each counting one. `, at most 6s`
    after it caps the wait; `, first 2s` sets the wait before a
    passage's first line after a choice or the reader's own line, and
    before a delay after the reader's own line (else the first time
    given); a line after a delay comes as it ends. Times are written as `1.5s`,
    `40ms` or `1m`, each up to a minute. It is the author's choice and
    overrides the bot's one pace; a pace it can't read keeps the
    default, which `storyengine check` reports. With none, a story plays
    at the default, `2s + 33.3ms a character` (a thirtieth of a
    second), with no most, a Chinese or Japanese character taking
    100ms and a Korean syllable two characters' time, whatever its
    app's own pace (docs/DETAILS.md).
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
  - `category: Garden tales` is the heading `/story` lists the story
    under, as written, never translated: each heading's stories are in
    order of release, the headings by their oldest story, and a story
    with none, or `category: Other`, is under "Other", the last, by
    title. With
    no category in any story, the list has no headings. Give each
    language's file the same one: a story in several is listed under
    the one most of them have, on a tie the English one's, and the
    bot's log and `storyengine check` of its folder say when they
    differ. Headings are compared as written, case and all, so
    `Garden tales` and `Garden Tales` are two (only spaces are made
    single). An extra story (`StoryExtras`) is listed just after its
    story, under its heading. A heading is in bold, unless it has a
    `*`, `_`, `~`, `|` or backquote, which would undo the bold. With
    buttons, a row holds one heading's stories, where they fit in 5
    rows, else the rows are packed as without headings; the post's
    text names each heading's stories.
  - `formerly: mygame_en` names ids the story had before, a comma or
    space between two: when the engine starts, saves kept under one of
    them that no story has now move to this story, as when a game's
    story file is moved or renamed. Its extra stories' saves move with
    it. It works only in a story you write yourself: there is no way to
    add it to a package's stories.

  Other settings in it are ignored.
- **A name defined twice:** the later passage replaces the earlier, as
  in Tweego. The checker says so.

## Text

Each line of a passage is one message. It's sent once the line before
it is read, a pause that grows with that line's length, whatever its
own: by the story's pace (`pace:` in `StorySettings`, below), or the
default of 2 seconds and a thirtieth of a second a character (see
docs/DETAILS.md).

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

Character references are shown as their characters: `&amp;`, `&lt;`,
`&gt;`, `&quot;`, `&apos;`, `&nbsp;` and numbered ones like `&#233;`
or `&#xE9;`, in lines, link texts, replies and typed answers' text; one
the engine doesn't know is shown as written.

`<<countdown 3000>>` posts the seconds left of that many milliseconds,
rounded as an app's countdown shows them, a line each, one a second,
down to `0`: `3`, `2`, `1`, `0`. A delay link after it in the passage
runs meanwhile, as the app's own countdown runs during its wait: it is
shortened by the seconds the countdown takes, and the busy line is
posted as usual. A countdown that isn't a whole number of milliseconds
up to an hour is left out, and check reports it.

`<<beat 6s>>` makes the next line of the passage come no sooner than
that after the line before it, "typing…" showing as usual, in the
wait's last part, as long as the line takes to type: a pause
within the passage, with no busy line and no new passage, unlike a
delay link. Its length is written as a delay's, from a second to an
hour; two before one line, the longer counts, and one with no line
after it in the passage does nothing. In fast mode it lasts at most as
long as a delay does. One that isn't such a length is left out, and
check reports it.

`<<typing 1.5s>>` or `<<typing 1.5s after 3s>>`, alone on its line
or at the start of one, gives the next line its own wait: it comes
exactly the idle length (after `after`) and then the typing length
after the line before it, with nothing shown in the first part and
"typing…" in the second, in place of the story's pace and of any
`<<beat>>`. Each length is written as a delay's, decimals allowed,
from 0 to an hour: `<<typing 0s>>` makes the line come at once, and
`<<typing 0s after 2s>>` waits 2 seconds with no "typing…". The first
line after a delay waits its own lengths once the delay ends, and in
fast mode the whole wait is cut as a line's is, its typing with it.
Two before one line, the last counts, and one with no line after it in
the passage does nothing. One that isn't such a length is left out,
and check reports it.

`<<img gate.png>>` shows a picture of the story's game package on its
line, the rest of the line, perhaps none, its caption, said by the
line's speaker: `<alice><<img gate.png>>Look!</alice>` is posted as
Alice's picture with "**Alice:** Look!". The name is one with no
space, or any in double quotes, `<<img "far field.png">>`, as the
package names its pictures. A story with no package, or whose package
shows no pictures, leaves the macro out, its line plain text, and
`storyengine check` counts them; one that names no picture is left out,
and check reports it. A picture that can't be read is left out, the
caption posted alone. A picture on a line of the reader's own with no
caption is posted with "**You**:", as their lines are, in every story.

`<<audio hello.mp3>>` plays a sound clip of the story's game package on
its line, the rest of the line, perhaps none, its caption: the clip is
posted as a voice message, on its own, before any question, and the
next line waits as long as it plays, up to a minute. A clip that is no
MP3 or Ogg Vorbis file, or is over 2 MB, is not posted, its caption posted alone, and the
log says so. A story with no package, or whose package has no sounds,
posts each such line as its text alone, and `storyengine check` counts
them.

`<<slow>>` and `<<endslow>>`, each alone on its line, make the lines
between them take three times as long to read, so the line after each
waits three times as long; `<<fast>>` and `<<endfast>>` a third as
long. They change only the pace.

## Links: what happens next

| Link | What happens |
|---|---|
| `[[Target]]` or `[[text\|Target]]` | goes straight on to Target |
| `[[delay 2h\|Target]]` | waits 2 hours, for real, then goes on |
| `<<choice [[text\|Target]]>>`, two or more | the reader picks one; a `\|` between or after them is ignored |
| two or more plain links | also a choice, unless `StorySettings` has `choices: joined` |
| `<<textinput $name "[[text\|Target]]">>` | the reader types an answer (below), kept in `$name`, then goes on to Target |
| `<<textinput $name "[[text\|Target]]" "It is $name.">>` | the same, with the reader's reply as given (below) |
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
  the text after the macro (or `.`): "You: My name is Alice.", and the
  story goes on to Target. A third argument, in double quotes, is the
  reply in place of those, its `$name` the answer and any other
  `$variable` its value: `<<textinput $pet "[[OK|Named]]" "It is
  called $pet.">>` says "You: It is called Rex.". One that isn't in double
  quotes, or has one inside, leaves the macro out, and check reports
  it. A passage with one asks it whatever links it has. `never ask` in `StorySettings` leaves one out, as does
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
- **Text that is a number:** compared with a number, text that is wholly
  one counts as that number, as in Twine: with `$age` a typed `10`,
  `$age gt 9` is true. Two texts are compared as text, and so is text
  that is no number; `+` with a text on either side joins them.
- **Unset variables:** a variable that was never set is 0.
- **Kept variables:** `kept: $count` in `StorySettings` (below) makes
  `$count` remembered across playthroughs, like a game's count of
  endings: each passage entered saves it for the chat, and a restart, a
  rewind or a past choice starts with it as last saved, after
  `StoryInit`, while every other variable starts afresh or rewinds as
  usual. One unset again is no longer kept.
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
  If its values can't be read as an expression, as in `either(a b,
  c)`, the text between the commas is taken as written, quotes and
  spaces at either side dropped, as the apps do.
- **Lists:** `[1, "two", $v]` is a list, and `$list[0]` its first item
  (nothing, if it has none there). `<<set $list.push(4)>>` adds an item
  last and `<<set $list.unshift(4)>>` first; a variable not holding a
  list becomes a list of the item. A list is true if it has items, and
  equals another with the same items in the same order. Printed, it
  shows `[1, two]`.
- **`.toLowerCase()` and `.toUpperCase()`:** a value's text in lower or
  upper case: `<<if $name.toLowerCase() is "alice">>`. Another method,
  `.trim()` say, is the value, as text; `storyengine check` notes it.
- **`previous()`:** the name of the passage the story came from to the
  one being played: the one whose link led here, the part of a passage
  split at a pause counting as its passage. It is saved with the chat.
- **Typographic quotes:** a word in curly quotes, `“yes”`, is read
  with its quotes, as the apps' engine reads it: it equals only the
  same word in the same quotes. `storyengine check` notes each.
- **`random(1, 6)`:** a whole number from the first to the second, at
  random.
- **`<<display "Name">>`** (or `<<display Name>>`) shows passage Name
  there, as if its text were written in its place: its lines, macros
  and links, with the same variables. A passage only shown so is not an
  ending, nor reported as unreachable; one that isn't there shows
  nothing, and `storyengine check` reports it. Nested more than 8 deep,
  it shows nothing, so a passage that shows itself stops.
- **A line starting `//`** is a comment, never shown.
- **Other macros** are ignored, unless one is derived from a package
  (below).

## Languages

A story in several languages is a file for each, named after its
language: `mystory_en.twee`, `mystory_de.twee`, or `mystory.de.twee`,
the code after the last `_` or `.`, each with the same `StoryTitle`. The
codes are `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`,
`ru`, `uk`, `ja`, `ko` and `zh` (or `cn`). The list shows them as one
story with a flag for its language, and `/story mystory_de` still starts
one.

An author's files can also go in a folder named after the story, with
their own names, so two stories whose files have the same names don't
clash:

```
stories/mystory/
  Story_en.txt
  Story_de.txt
```

- **Ids:** each file is a story, its id the folder's name, `_` and the
  language its name ends in, as above, in lower case: `mystory_en`,
  `mystory_de`. A file whose name ends in no language is the story
  `mystory`, listed apart, unless it is an older copy of one language's
  file: if 90% or more of its passages, of that language's alone, are
  each a passage of the same name and text there (line endings,
  trailing spaces and a byte order mark aside, in any order), it is
  not listed, `storyengine check` says so ("an
  older copy of the _en story (19 of 20 passages the same); not
  listed"), and its saves, and its extra stories', move to that
  language's. Two files with one id, like `a_en.txt` and
  `b.en.twee`, are one too many: the second by name is left out. A file
  in the stories folder itself keeps its id over a folder's.
- **Title:** the `StoryTitle` most of the files have, or, on a tie, the
  English one's, so they are listed as one story even if a translation
  has its own; with none, the folder's name.
- A `.txt` file with no `::` passage line, like notes or a licence, is
  ignored.
- A folder with a game in it, a package or a Unity build, is that
  game's folder (below), and its Twee files are ignored.
- `storyengine check stories/mystory` checks each file, and says what
  it left out.

### Game packages

A game folder holds the game's Android package: a zip
of split APKs (`base.apk` and `config.*.apk`), an `.xapk`, `.apks` or
`.apkm`, one `.apk`, the unzipped `base.apk`, or a slim copy of any of
them (Slim packages, below). Its story files are read from the top of
`assets/`: of the zip, else of its `base.apk` or
`splits/base-master.apk`, else of its only other `.apk` but a config's.
It can hold the game's iPhone package instead, a 64-bit `.ipa` (iPhone
packages, below).

- **Ids, titles and saves:** each language is a story, its id the
  folder's name, `_` and the language its story file's name ends in, as
  for a folder of Twee files: `stories/mygame/game.zip` is `mygame_en`
  if its `assets/` has `StoryData_en.txt`, or `waypoints_en.json`. Its
  title and an older copy in no language are as for a folder of Twee
  files (above).
- A Twee story gets passages derived from the package (below).
- Only story files are read: Twee files with a `::` line, and the
  waypoints, categories and strings files, JSON or Android XML, and a
  waypoints app's `engine.js` and `styles.json`; an `.nge` story's
  `.nge`, `Localization.xml` and `game.cfg` files, in folders of
  `assets/` (below); compiled ink parts, found by their first bytes,
  and, in a package that has them, the JSON files beside them
  (Compiled ink packages, below); and the APK's code, manifest,
  resource table and layouts (below). Others are left out, without a
  note.
- A game folder holds the game only: a Twee file beside
  the package is left out, with a note; put a story of your own in a
  folder of its own. Of two packages, the first with story files is
  read: `base.apk`, then the others by name, but a game's Android
  package before its iPhone one (the same game's as in the stories
  folder, below). Hidden files, like `._game.zip`, are not packages.
- A package file can also go in the stories folder itself, with no
  folder of its own (below).
- A game for a computer made in Unity with Fungus is a package too: its
  build, in the game folder or a folder of it, or a zip of the build (Stories in Unity builds with Fungus,
  below).
- A nested APK may hold up to 256 MB, a story file 64 MB, and a
  package's story files 256 MB in all.
- `storyengine check stories/mygame`, or `stories/mygame/game.zip`,
  says why a package is not read, or can't be.

#### iPhone packages

An `.ipa` is read as the Android package of the same game would be: the
files at the top of its app's folder, `Payload/NAME.app/`, are taken for
those at the top of `assets/`, so all of this page about packages holds
for it, with these differences:

- **Names:** a file for `jp` is one for `ja`, and a waypoints app's
  `lle.js` is its `engine.js`. Of an app's Twee
  files only those named alike but for the language are read, the name
  most of them have (`StoryData_XX.txt`), not drafts by other names, nor
  waypoints and categories files left beside them with no `lle.js`. A
  watch app or extension inside the app is left out.
- **Strings files** are JSON, not Android XML; they and `styles.json`
  can have a comma after the last entry.
- **App id, version and build** are its `Info.plist`'s
  `CFBundleIdentifier`, `CFBundleShortVersionString` and
  `CFBundleVersion`. The app's own name is `CFBundleDisplayName`, from
  the `InfoPlist.strings` of the story's language where it has one.
- **Its code** is compiled for the phone's processor, and tells less than
  an Android app's: checkpoints, speakers' names, which busy or
  waiting line is shown, macros, picture rows, of an app written in
  Objective-C, speakers' pictures and the status header and, of one
  written in Swift, the map screen. What is derived, and how, is below
  (Passages derived from a package; Speakers' pictures) and in
  DETAILS.md (Maps).
- **Pictures** in the app's folder itself are those its picture rows
  use, the sharpest of each (`NAME@3x.png`, then `@2x`). Xcode keeps
  them as a kind of PNG only Apple's programs read; storyengine makes
  plain ones of them as they are read. A picture with no file of its
  own is read out of the app's asset catalog, `Assets.car`, the
  sharpest made for a phone or any device. One kept raw, in runs, by
  LZVN or LZFSE, in a palette, in Apple's `deepmap` compression or as a
  JPEG, alone or packed with others, can be read; one in another way (a
  HEIF, say) can't, and counts as missing.
- **The web player** draws its look from the app's compiled layouts and
  asset catalog, and in the player's own plain look where they are
  missing or can't be read. (A node-graph story's screens are in its
  data files, and are drawn.)

**A 32-bit app is not read:** an `.ipa` whose executable has no 64-bit
code, as those for old iPhones had, is refused, and so is a slim copy
of one that has its executable. `storyengine check`, `slim` and
`playthrough`, and the log at a start or a reload, say `a 32-bit iPhone
app: storyengine needs a 64-bit one`, as the web player does. One with both 32- and 64-bit code
is read. A refused package counts for nothing beside others: a 64-bit
or Android package of the same game in the folder is read.

The executable of an app from the App Store is encrypted; its story
files are not. From the code of an encrypted one nothing is found. If you have a game's Android package too, use that one.

#### A package in the stories folder itself

A package file put straight in the stories folder, `stories/game.zip`,
is read as a game folder's is, but its id is made from the app's
package id, in the `AndroidManifest.xml` beside its `assets/`, so it
stays the same when the file is renamed:

- **Id:** the package id's last part, in lower case: `org.example.alice`
  is `alice`, its stories `alice_en`, `alice_de`. Last parts that only
  name a store, `google`, `goog`, `android`, `amazon`, `aapl`, `play`,
  `gp` or `app`, are dropped first, and the last part loses a `google`,
  `goog`, `android`, `amazon` or `aapl` it ends in, if 3 letters are left:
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
  one; but a slim copy of the package is read in its place, whatever
  their names, unless it was made from another version of the app (Slim
  packages, below). So is a package of an app a game folder's package
  is.
- An iPhone package whose first id is also an Android package's there,
  or a game folder's package's, is the same game's: it is left out and
  the Android one read, as more is read from that. The log and
  `storyengine check` say so in a line, `game.ipa: left out: it is the
  iPhone app of the same game as game.apk`, and it is no error.
- A package with no manifest, or one that can't be read, takes its
  file's name: `Alice Game.zip` is `alice-game`.
- A zipped Unity build takes its product name, which its data folder or
  macOS app is named after: `Alice at the Gate_Data` is
  `alice-at-the-gate`, its story `alice-at-the-gate_en`. An Android
  build has no product name in its paths, so it takes its file's name.
- **Saves:** a game folder's stories moved here get new ids, so their
  saves stay under the old ones.
- `storyengine check stories/game.zip` reads it this way when its folder
  is `STORY_DIR`, or, with `STORY_DIR` not set, is named `stories`;
  else as its folder's game package. Checking it reads every package in
  the folder, and each game folder's, to give each its id.

#### Passages derived from a package

A Twee story read from a package gets special passages made from it,
as far as the package's own files say: its Android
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
  it is. Made only if that changes it.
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
- **In an iPhone package**, 64-bit code that isn't encrypted is read for
  these. An app written in Swift numbers its strings file's ids, and its
  code is followed from the number to the id. `StorySpeakers` are the
  one table of the code from tags to names' ids; else
  the tags the story itself has, but those that only style text, each
  named by the text as above, if that names two or more differently;
  `StoryExtras` is the one passage that no other leads to and that leads
  to all of those with a later `StoryTitle`, if the strings file has one
  `…_upsell`, a watch's aside; `choices:
  joined` is set if one of the executable's texts is that regular
  expression; `StoryBusy` and the like are made where there is one id
  for each, a `$word` in it being the string the code puts there (if a
  speaker's name, each speaker's own; if not known, no line is made), or
  two the code chooses between by comparing a `$variable` with a word,
  `true` say. `StoryCheckpoints` are from the one function that loads
  each label but the first after its passage; or lists the labels again
  and again, one fewer each time, each list after the passage that must
  have been reached for its last label; or loads
  `dialog_rewind_option_1`, one run of passages, and the pattern of the
  other labels' ids, as many as the passages. Macros and picture
  rows (below) are run by an interpreter of the phone's instructions. In
  Objective-C they are the methods named as the macro is, and those whose
  result names the image shown, with the same limits. In Swift a macro is
  a word of an array the code looks strings up in; its function is the one
  that, where the code goes for that word's number alone, is given the
  whole number read there. The app's own code looks the variables up and
  sets them, so a run can take 131,072 steps; one that would change
  anything else, or calls a library's function the interpreter doesn't
  know, makes no rule.
- **Macros:** a macro the story uses, `<<NAME 3>>`, that the code
  matches with a regular expression `<<NAME (.+?)>>`, passing the whole
  number it reads to one method of its own, runs that method's
  bytecode with the story's variables, on the passage's line: what it
  reads and sets of them, the story reads and sets. The bytecode is
  run by a small interpreter of plain arithmetic, text and map calls,
  at most 10,000 steps; a method it can't run makes no macro, and
  `storyengine check` says why.
- **Picture rows:** a line holding a marker the code tests for, and
  then shows an image whose id one method of its own returns, from the
  story's variables, is that image: the method runs as a macro does,
  when the passage is played, and the image is the one the resources
  table names for the id, in its densest plain folder. The row is
  posted as a picture, with the line's text, the marker left out. A line's
  own `<<img NAME>>` (Text, above) shows a picture too.
- **`StoryEndings`:** each passage whose one way on is a passage with no
  links whose every line is an end marker, unnamed, that a path reaches
  from `Start` or from a passage the code names that no path from
  `Start` reaches.
- **`StoryExtras`:** the one passage the code names that no path from
  `Start` reaches, nor another so named that it doesn't reach back,
  offered by the strings file's `…_upsell`, and titled by its
  `…_upsell_button`, unless the story defines `StoryTitle` again
  among the passages only that passage reaches, in the file's order:
  then by that later title, without a build stamp, in title case.
- **`StorySettings`:** `choices: joined` if the code has a regular
  expression of two links joined by `|`, and the `default speaker:`
  above.

They are read over the story: a passage derived replaces the story's
own of the same name. `released:` and `category:` are never derived: a
package holds no date or heading. `storyengine check` lists what was
derived, and `-v` how. A story in a folder of its own files gets none.

A story's map, where its app has one, comes from the package's code
too (see DETAILS.md, Maps).

A waypoints story's `StoryTitle` waypoint, one text entry of a string
that nothing leads to, is its title, in a package or a folder, without
a build stamp, in title case as above. In a package, the app's own
name is its title in place of that: its manifest's
`<application android:label>`, from its `resources.arsc` in the story's
language where it has one, else with no language, in title case.

A waypoints story in a package whose code shows a header above the
story gets **`StoryStatus`** made of it, as the code shows it: a
number, a story variable clamped to a range, shown times one number
plus another, or a fixed number while a second variable is 1 or where
it is below 0; then a flag that entries of one type turn on and the
others of its case in the code turn off, each after a title from the
strings file, in capitals. The code is found by its shapes: a method
reading whole numbers of the save's `story` object and clamping one; one
formatting the level with `%d`; one setting two views' texts to
strings in capitals and showing a flag of a boolean field; the method
that numbers the entry types, run on their names; and the one that
sets the field in a switch on an entry's type. The views it fills must
be in the app's layouts, and not gone: an app with the code but not
the views shows no header, and gets none. The flag is the variable
`$__flag` (another name if the story has that one), and its entry types
are played as setting it. `storyengine check` notes why none was made.

In an iPhone package the header is found, in an app written in
Objective-C, by running its code with the limits above, not by its
shapes: the screen's `viewDidLoad`; then the method that reads the
save's `story` object, given each value of a variable from -64 to 256;
then the method that takes the story's entries, given one of each type,
numbered as in an Android app. The number's label is the
one showing a level multiplied by a constant, with another added, over a
range from 0 or more, independent of the level before; the second variable is the one that, at
1, has it show one number whatever the first is; and the flag is the
label whose text in capitals some types change and others change back,
though not every type. The two titles are the other labels given texts
in capitals, the number's first. Any other shape makes no header. Three
details are simplified: an app can keep its previous level on screen when
the variable leaves its range, where storyengine shows the range's nearest; a number it varies a little at random as it is shown keeps
still; and the fixed number is shown whenever the second variable is 1,
also where an app does so only once.

#### Fix files: corrections and translations of a package's text

A fix file holds corrections to a package's text in one language, made
by the package's owner, a better translation of a line, say, or a whole
translation into a language the package lacks (below). It holds
the owner's own text, and, like the package, stays out of this repo.
It goes where the package is found, beside it, named after the
package's file and the language's code as the package's story files
have it: `stories/mygame/game.apk.fix.cn.json` for the language of
`waypoints_cn.json`, or `stories/game.apk.fix.cn.json` beside a package
in the stories folder itself. Each language may have one.

```json
{"lang": "cn", "fixes": [
  {"id": "W:Start#0", "en": "…", "text": "Hello again, Bob."},
  {"id": "C:next#1.title", "en": "…", "text": "Leave"},
  {"id": "S:ui_ok", "en": "…", "text": "Fine"},
  {"id": "W:Gate#2", "en": "…", "js": "\"Hi \" + gameData.story.name + \", Alice here.\";", "note": "why"}
]}
```

The packages of waypoints, Twee and compiled-ink stories have these
ids, and so do Unity builds in a zip or an Android package whose game is
made with Fungus or keeps its text as I2 Localization terms. Each id is
made of names the game's own files give. A game that gives its lines
none, as a chat game whose story is its code, can have no fix file, and
`storyengine check` says so; beside any other package, a node-graph
story's say, a fix file is noted as not supported, and left out. A build
in a folder, not a zip, has none.

- **`id`** names a piece of text, the same in every language:
  - `W:WAYPOINT#N`, the Nth `text` entry of that waypoint, from 0,
    counting only its `text` entries. N counts in the English, and the
    fix goes to the language's Nth; where the language's waypoint has
    another number of `text` entries than the English's, its lines may
    not line up, and the fix is skipped;
  - `C:CATEGORY#I.FIELD`, the field, `title`, `short` or `full`, of the
    action at index I, from 0, of that category's `actions` in the
    *English* categories file. The language's action is the one with
    the same `identifier` in its category of that `identifier`, as a
    language's file may order its categories and actions otherwise;
  - `T:PASSAGE#N`, a Twee story's: the Nth line of that passage, from
    0, counting neither empty lines nor `//` comments. N counts in the
    English; where the language's passage has another number of lines,
    the fix is skipped. Of a passage defined twice, the later one's;
  - `T:KNOT#N`, a compiled-ink story's: the Nth piece of text, from 0,
    of the knot (or function) the author named KNOT, in any of its
    parts: the `"^…"` strings of the compiled knot in the order of the
    file, those of its choices and gathers too, but not blank ones. Text
    before a part's first knot has no name, so no fix can name it, nor
    can that of a name two parts have. N counts in the English; where
    the language's knot has another number of pieces, the fix is
    skipped, but in a translation with a `base` that translates the
    whole knot (below);
  - `S:KEY`, the strings file's `KEY`. A `text` fix of a key the
    English has and the language's strings file lacks adds it. In a
    Unity build, the key the game itself has for a text:
    - `S:CATEGORY/KEY`, of a game with I2 Localization: the term;
    - of a Fungus game, `S:SCENE/FLOWCHART.ITEMID`: the line of the Say
      or picture command, or the label of the Menu command, with that
      item id in that flowchart, as Fungus's own localisation names it,
      in the scene of that file name (`Garden` for `Garden.unity`);
      `S:SCENE/MESSAGE`, the label of the thing to click that sends that
      message there; `S:SCENE/CLASS`, the notice shown there before the
      pictures of that command of the game's, by its class; and
      `S:CHARACTER.NAME`, the name of the speaker shown as NAME. A key
      that two texts have is neither's.
- **`en`** is the fingerprint of the English text the fix was made
  against: the first 16 hex digits of the SHA-256 of its UTF-8 (of
  `Hello`, `185f8db32271fe25`). For a
  `W` id that is the text entry's `js`, with a trailing `;` and spaces
  taken off, decoded if it is then a single JSON string literal, and
  else the `js` itself, trimmed; for `T`, the English line, the spaces
  at its ends taken off, and so for a piece of ink; for `C` and `S`,
  the English value. A fix whose English has changed since is skipped.
  `storyengine fixstamp PACKAGE FIXFILE` fills in or refreshes each
  fix's `en` from the package's English, rewriting the file in its own
  order, its letters left unescaped, and prints counts only;
  `storyengine fixstamp -check PACKAGE FIXFILE` only reports.
- **`text`** is the corrected text, a plain string. For a `W` id its
  `js` must be a single string literal, which it replaces (keeping the
  `;`). For a line whose `js` is an expression, give **`js`** in its
  place: the new expression, taken only if its code outside its string
  literals is the same, token for token, as the language's, so that
  only what the literals say changes. The language's `js` must be a
  string. The check is of tokens only: a literal the code tests or
  looks up by (`x == "yes"`, `a["key"]`) can be changed too, so change
  only literals that are text. A double- or single-quoted literal may
  not span two lines; use `\n`.
  For a `T` id, `text` is the whole line, with its code: the same
  macros, links' targets, delays, speaker tags and `|`s in the same
  order, else it is skipped, as is a line of the story's settings
  (`StorySpeakers` and the like), but for its title, and an end marker,
  though not one in a chat story, where it ends nothing.
  What a link says (and its `^` reply, or what a delay says while it
  waits), a
  `<<print>>`'s string literals and a `<<textinput>>`'s texts can
  change, and so can the string a `<<set $v = "tea">>` sets, if the
  story does nothing with `$v` but show it (`$v`, `<<$v>>` or
  `<<print $v>>`), never testing it; a variable or a `<<print>>` can move among the words between
  other code, and `<i>`, `<b>`, `<em>`, `<strong>` and `<u>` anywhere.
  `[[Garden]]` can become `[[Garten|Garden]]`.
  For a compiled-ink story's `T` id, `text` is the whole piece, one
  line: its speaker, `Alice =`, as it is, else it is skipped, as is a
  fix of a direction to the app (`PAUSE 10m`) or of a string the story
  compares or keeps in a variable. The spaces at the piece's ends are
  kept. For an `S` id of a compiled-ink story or a term, the places
  values go (`{0}`, `%d`) and the tags (`<b>`) must be the same, in any
  order, and in ink's the number of lines too; for one of a Fungus game,
  its tags (`{w=1}`, `<i>`) and line breaks, in the same order.
- **`note`** is for the owner, and not read.

The fixes are applied as the package's story files are read, before
the language's story is made from them, by replacing those strings and
nothing else, so its lines, choices, buttons and strings are the fixed
ones. A fix is skipped, and counted, if its English has changed, its id
is not in the package, its `text` is empty or only spaces, it changes
an expression's code or gives `text` for one, its waypoint's lines don't
line up with the English's, or another of the same id, or of the same
text (two English actions of one identifier), was applied before it. The format names nothing of the engine's, so another player
of the same packages, a web player say, could use them too.

**A whole translation.** With `"kind": "translation"` beside
its `lang`, a fix file for a language the package has no story in makes
one: the English story with the file's fixes in it, listed and played
as the package's other languages are. A text the file has no fix for,
or whose fix is skipped, stays in English, and `storyengine check` says
how many do. Its strings are those of the package's strings file in
that language, if it has one, else the English ones; a compiled-ink
story's are the English ones, and its pictures and clips those of the
story it is made from. A speaker's name left in English isn't counted.
Without that `kind` such a file is ignored, so corrections to a language never make
an almost wholly English story of a package without it.

```json
{"lang": "es", "kind": "translation", "fixes": [
  {"id": "T:Start#0", "en": "…", "text": "Hola, Bob."},
  {"id": "T:Start#1", "en": "…", "text": "[[Quédate|Stay]] | [[Vete|Go]]"}
]}
```

**Made from another of the package's languages.** With a `base` too, a
translation is made from the package's story in that language, not from
the English: what the file leaves out is the base's, so Latin American
Spanish (`es-419`) can be made from a package's Spanish by the lines
that differ alone. The ids and `en` are the English ones, as ever, and
a line's code has to match the base's. Both are then listed, each with
its own button. A corrections file, in contrast, changes the language it
is for.

Compiled ink: where a knot's pieces are more, or fewer, in the base
than in the English, ids can't tell which piece of the base is meant.
The file's fixes of such a knot are used only all together: if there is
one that can be applied for every piece of the English knot a
translation needs (each with a letter in it, its speaker's name included, that is
neither a direction to the app nor a string the story compares or
keeps), the story has the English knot, with those fixes in it, in
place of the base's. Their code has then to match the English. A piece
with no letters, an emoji say, needs no fix and is the English one.
If any piece lacks its fix, the knot stays the base's and all its fixes
are skipped, counted as other. So they are if the English knot would
not fit in the base's story, that is, where:

- the base has no such knot, or none with text in it, or its knots of
  one part are those of two English parts;
- the English knot leads to, or counts the visits of, a knot, stitch or
  label the base lacks, or other knots of the base lead to, or count, a
  stitch or label of that knot which the English one lacks, unless both
  knots are taken from the English;
- a variable the English knot uses is not one of the base's, or is of
  another kind, or the base's knot sets one that the English doesn't;
- the two compare or keep different strings;
- the two parts are of different ink versions, or either can't be
  played.

**In place of a language the package has.** A `"kind": "translation"`
file for a language the package has a story in, but English, replaces
it: the story is made from the English (or the `base`) and the file, as
above, with nothing of the package's own text in that language but its
strings file's, under the same id, so saves carry on. A `corrections`
file changes the package's own text instead.

```json
{"lang": "es-419", "kind": "translation", "base": "es", "fixes": [
  {"id": "T:Start#0", "en": "…", "text": "Prende la computadora, Bob."}
]}
```

#### Downloaded fix files

`STORY_TRANSLATIONS` is an address to fetch translation and
corrections files from: an `https` URL, as in
`STORY_TRANSLATIONS=https://example.org/fixes`. Empty, as it is by
default, nothing is fetched and nothing downloaded before is used; an
address that isn't `https` is refused, with a line in the log (or
from `storyengine check`), and nothing is fetched.

At `ADDRESS/index.json` is an index of the files there:

```json
{"format": 1, "files": [
  {"path": "alice-and-bob/corrections.cn.json", "game": "…", "kind": "corrections",
   "lang": "cn", "sha256": "…", "fixes": 12,
   "packages": [
     {"platform": "android", "id": "org.example.alicebob", "version": "1.2",
      "build": "7", "applied": 12, "made_against": true},
     {"platform": "android", "id": "org.example.alicebob", "version": "1.1", "applied": 10}]}
]}
```

- **`path`** is the file's, under the address: plain names of letters,
  digits, `-`, `_` and `.` between `/`, none starting with `.`, ending
  `.json`; any other entry is left out.
- **`kind`** is `corrections`, a fix file (above) for a language the
  game has, or `translation`, a whole language, one the game lacks or
  one to read in place of its own, whose file says so too (its own
  `kind`).
- **`lang`** is the language's code as the game's story files have it.
- **`sha256`** is the SHA-256 of the file's bytes, in hex: a download
  that doesn't match it isn't used or kept.
- **`packages`** are the packages the file is meant for: the platform,
  `android`, `ios`, `macos`, `windows` or `linux` (or `story`, for
  [an author's own story](#translations)), the app id and
  version (`versionName`, and `versionCode` as `build`) from the
  package's manifest, or the `Info.plist` of an iPhone package, or of
  the macOS app a zipped Unity build is in, or, for a zipped Unity build
  for Windows or Linux, its settings (below); how many of its fixes apply to that
  package, and whether the file was made against it. `game` and
  `fixes` are for people.

A Unity build for Windows or Linux has no manifest, so its id is the
one Unity gives a game by default, `com.COMPANY.PRODUCT`, as the game's
macOS app has unless its maker set another: from the company and product
in its player settings, with every character but letters and digits left
out up to Unity 2020.3, and spaces made hyphens from 2021.3 on. Its
version is the settings' own; there is no `build`. The platform is
told by the files beside the data folder: a `.exe` or `UnityPlayer.dll`
for `windows`; a `.x86_64` or `.x86` file or `UnityPlayer.so` for
`linux`. A version that isn't certain is left out, so a file made for
some version is picked; and with an id or platform that isn't, nothing
is looked for. The id is used only here: it changes no story's id, nor
which packages are taken as the same game's.

The index is read strictly: a field it doesn't know, a key written
in another letter case or twice in one object, another format, or an
index over 1 MiB, and it isn't read at all.

For each game package read, in the stories folder or in a game's
folder, its platform, app id and version are read from it. For
each language its story has, but English, if it is of a kind fix files
are for, with no fix file of the owner's beside the package, a
translation is picked if one
lists that very package, its app id, version and, where both are known,
build: whoever keeps the index says by that to read it in place of the
game's own text. With none, the corrections file is picked
of those listing that platform and app id, and for each other language those files
have a translation into, the translation: the one listed for its version (its build
too, if it can be), else the one made against another version, else
the one most of whose fixes apply to another. A file made for another
version does no harm: each fix checks its English, and those that
differ are skipped. The file is downloaded, checked against its hash,
and kept beside the package as `PACKAGE.fix.XX.fetched.json`
(`game.apk.fix.cn.fetched.json`), then used as a fix file is, with
all of a fix file's checks. A fix file put beside the package by hand,
`game.apk.fix.cn.json`, always wins: nothing is fetched for its
language. The index is kept beside the package too, in
`.storyengine-fixes-index.json`, as a copy to use offline. It is
fetched each time the engine starts or reloads its stories, or
`storyengine check` runs, once for all the packages, so a file added or
changed there is had at the next start or `storyengine reload`; a file
is fetched again only when the index gives it another hash. A reload
puts a changed file's text, or that of one put beside the package by
hand, into the story already loaded, so long as the package itself is
the same; a playthrough on it goes on from where it is, in the new text
from its next passage. A language whose file is gone stays until a
restart.

Downloads happen while the packages are read, when the engine starts,
reloads its stories or `storyengine check` runs, so a story is never
read with fixes missing that were there before: each request waits at
most 10 seconds, all of a run's at most 30, and a file may hold at most
16 MiB. Each reload is a run of its own, so it tries again what an
earlier one couldn't fetch. Usually only the index is fetched, the files being kept. When the address can't be reached, or answers with
something that isn't valid, what was kept from before is used, else
nothing, and the engine's log says why; nothing fetched is ever run.
`storyengine check -vv` gives a `downloads:` line for what was fetched,
used from before or skipped, and why.

#### Slim packages

`storyengine slim [-delete] [PACKAGE|FOLDER] [-o OUT]` writes a slim copy of an Android
or iPhone game package, or of a Unity build, zipped or in a folder (below): a package of the same layout, the same APKs by the same
names (a zip of split APKs of a Unity build becomes one APK, below), holding only what storyengine reads of it, so that it takes a
few MB in place of tens. Given a folder, or nothing for the current
one, it slims each package in it, not in its folders, and OUT is a
folder; a folder with no package but a Unity build has the build
slimmed. It keeps:

- the app's `AndroidManifest.xml` and `resources.arsc`, whole;
- the story files in `assets/` the package is read from, as above,
  and its string tables;
- where the story's code is read (a Twee story, or a waypoints story
  with an `engine.js`), all of its `classes*.dex` and its layouts
  (`res/layout*`);
- each picture the story may show: its speakers' pictures, each picture
  the code may choose for a picture row, and each an `<<img>>` names;
- each sound clip an `<<audio NAME>>` plays: the file NAME of the main
  APK, by its path in it, as a picture's;
- for a compiled-ink story (Compiled ink packages, below): every ink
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

An iPhone package's copy has the files storyengine takes them for, in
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

The copy is for storyengine's own engine. The
[web player](../web/README.md) reads more of a package: its `res/`
pictures and split APKs for the app's look, its music and sounds, its
fonts, splash and launcher icon. Given a slim copy, it plays the story
in its own plain look, without the app's look (its pictures, fonts and
icon), music or sounds; give it the full package for those.

The copy is checked before it is written: each story read from it must
be what the full package gives, as `storyengine check -v` reports it and
in every field, with the same bytes for every picture shown and every
sound clip, and its
map drawn the same, as pixels, for the first values tried, with each
file the map draws with for any of them, or kept for values not tried, the same bytes. If anything
differs, nothing is written, and slim says which story differs.

Each copy holds the list of the files slim left out of it, by their
names in the package, before the zip itself, as a self-extracting
zip's program is: no entry of the zip holds it, so no reader of the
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

By default the copy of a package the server reads, in the stories
folder or a game's folder in it, is written beside the package, from
wherever slim is run, where the server reads it in the package's place
(below); of any other package, to the current folder, or to its
`slim/` folder for a package in it; named for the package with
`.slim.zip` in place of its extension (`game.apk` gives
`game.slim.zip`). `-o OUT` names its file, or, for a folder (an
existing one, or a name ending in `/`), the folder to write it in by
that name. A folder that isn't there is made. In the stories folder,
a `slim/` folder would be read as a game folder of its own;
given the stories folder, slim writes each package's copy beside it,
and skips the packages that are slim copies themselves (as it does in
any folder it is given). Its name must be a package's (`.apk`, `.zip`,
`.xapk`, `.apks`, `.apkm`), and it is never written over the package,
nor, unless `-o` names it, over a file there that is not a copy of the
same app, such as another package's copy. Of packages in a folder
whose copies would have one name (`g.apk` and `g.zip`), only the first
is slimmed; slim each other alone, naming its copy with `-o`. A slim
copy is not slimmed: slim its full package.
slim copies each fix file of the package (`PACKAGE.fix.XX.json`) beside
the copy, named for the copy's name (`OUT.fix.XX.json`), so the same
fixes apply to it; one already there with other fixes is left as it is.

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

`-delete` deletes each package whose copy was written, once the copy, in
its place, is the file checked, holds the same stories by their ids,
each read, and leaves out nothing they read (as a copy's list says,
above): `PACKAGE: deleted`. It keeps the package, and says why, if its
copy was not written (refused, not playing the same, a copy of another
app there, another package's copy of that name in a folder slimmed):
`PACKAGE: not deleted, as no copy of it was written`; if the copy does
not read back the same, or one of the package's fix files is not beside
the copy, or, of a package the server reads, the copy is not beside it
(as above): `PACKAGE: not deleted, as …`; and on an error removing it:
`PACKAGE: can't be deleted: …`. Then slim exits 1. Given a folder, it
deletes each package whose copy was written and keeps the others. It
never deletes a slim copy (which is never slimmed), a fix file, the
package's or the copy's, nor a Unity build's folder (`not deleted, as
slim -delete deletes a package file, not a build's folder`); of a
package that is a symbolic link it deletes the link only, and says so:
`PACKAGE: deleted, the link only: FILE, which it linked to, is kept`.
In the stories folder or a game's folder, the server already reads the
copy beside it in place of the full package, so deleting the package
while it runs changes nothing: its next reload reads the same stories, by the same ids, and
saves go on.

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

A zipped Unity build, or one in an Android package (Stories in Unity
builds with Fungus, and with SceneCanvas graphs), is made slim too: the
copy is a zip of the same layout, its data folder by the same name,
holding only the files storyengine opens to read its story and its
pictures, each kept whole, stored or compressed as in the package:

- its bundle, `data.unity3d`, if it has one; else its
  `globalgamemanagers`, its scenes (`levelN`) and each asset file
  (`sharedassetsN.assets`, and the like) they refer to that is read;
- its code: for a build made with Mono, each `.dll` right in
  `Managed/`; for one made with IL2CPP, its metadata
  (`global-metadata.dat`) and its native library (`libil2cpp.so` in
  `lib/ABI/`, or `GameAssembly.so` beside the data folder);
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

## The chat format

A story told as a chat: each line is a message, `Alice: text`, or a
line in square brackets for the rest, a picture, a wait, an ending. The
lines are the same in Twee, so in Twine, and in
[ink](https://www.inklestudios.com/ink/), so in Inky.
[Write a chat story](AUTHORS.md) is a shorter guide for a first one.

In Twee, `format: chat` in `StorySettings` turns it on; with no such
line, nothing below applies to a story.

```
:: StoryTitle
Night walk

:: StorySettings
format: chat

:: Start
[chat Alice]
[day Day 1, evening]
Alice: Are you awake?
[picture gate.png: Look at this!]
[[Some hedgehog, surely]]
[[Go and see|Go]]

:: Some hedgehog, surely
Alice: Its lantern is lit, though.
[Alice is asleep 8h]
[ending A quiet night: Nothing happened.]

:: Go
Me: Go and see. I'll stay on the line.
[delay 25m]
[group Garden keepers: Alice, Bob]
Bob: Who left the gate open?
[ending Three keepers]
```

In ink, the settings are tags that open the file, `title` its
title:

```
# title: Night walk
# format: chat

[chat Alice]
Alice: Are you awake?
* [Some hedgehog, surely] -> quiet
* [Go and see] -> go

== quiet
Alice: Its lantern is lit, though.
[ending A quiet night: Nothing happened.]
-> END

== go
Me: Go and see. I'll stay on the line.
[ending Three keepers]
-> END
```

### Messages and bracket lines

| Line | What it does |
|---|---|
| `Alice: Are you awake?` | A message. A name is a speaker's only if a `chat`, `group` or `joined` line anywhere in the story has it; before any other, the line is text. The space after the colon can be left out, and a line with nothing after it, as where an `<<if>>` in it doesn't hold, is not posted |
| `Me: Fetching my torch.` | The reader's own message |
| `[picture gate.png]`, `[picture gate.png: Look!]` | A picture, and its caption. From whoever spoke last, or, after a name (`Bob: [picture gate.png]`), from them; so for the next three. In Twee, `<<img gate.png>>` does the same |
| `[voice steps.mp3]`, `[voice steps.mp3: I can hear steps]` | A voice message, and its words. The player shows them under it; the bots post them with it, as its caption or as a message right after, whichever the network has |
| `[video fox.mp4]` | A video; it can have a caption, as a picture can |
| `[location North gate]` | A place on the map |
| `[chat Alice]` | What follows is in the private chat with Alice |
| `[group Garden keepers: Alice, Bob]` | What follows is in that group, of those people. Later, `[group Garden keepers]` goes back to it |
| `[Bob joined]`, `[Bob left]` | Someone comes into the group, or goes |
| `[delay 8s]` | A wait. From 30 seconds, in a private chat, it shows `[Alice is busy]` (below) |
| `[Alice is asleep 8h]` | A status of your own, shown while it waits: any words that end in a length. In a private chat, a plain `[delay …]` says "is busy" by itself; in a group, write `[Alice is busy 25m]` |
| `[Alice is offline]`, `[Alice is busy]` | A status with no length: shown, with no wait, in a private chat or a group |
| `[day Day 2, evening]` | A new day, shown, and a checkpoint of that name |
| `[time 21:14]`, `[later 3h]` | Sets the story's own clock, or moves it on, with no wait. Waits move it too. The bots don't show the clock |
| `[question Did you have the key?]` | A question, shown over the choices below it |
| `[ask pet Name the hedgehog]` | Asks for a typed answer, kept in `$pet` (in ink, `pet`) |
| `[music chase.mp3]`, `[music chase.mp3 once]` | From here on, this music plays, over and over; or once, and then the music before it again |
| `[music off]` | No music from here on |
| `[profile Alice alice.png: Keeps the garden.]` | What the profile of a person or a group shows from here on, in a player that has profiles: the picture, the words after the colon, or both. What a line doesn't name stays as it was, so `[profile Alice night.png]` changes only the picture; `[profile Alice:]` takes the words away. A name that is no group's and can't speak in the story has none: the line is then shown as a status |
| `[checkpoint The gate]` | One more place an ending can go back to |
| `[ending Still on: Nobody found out.]` | An ending: its title, and its last words, if any |

- **Lengths** are `5s`, `20m`, `3h`, `1h30m`, `1d`, up to 30 days.
- **A delay's busy line** names who the private chat is with; a group
  shows none, unless you write a status there. It is in the story's language, by the end of its
  file's name (`_de`), or English with none. A status shown since they
  last spoke, like `[Alice is offline]`, stands in its place. In
  `StorySettings`, `busy: own only` shows none, and `busy: every delay`
  one at shorter delays too.
- **The words that start a line** (`picture`, `chat`, `ending`) are
  English in every language, in small letters. A status can be in any:
  `[signal lost 5m]`.
- **Choices** are the format's own: Twee's links, ink's `*` and `+`.
  The one picked is posted as the reader's message; if the next line is
  a `Me:` line with the choice's words in it, that line is posted
  in its place. Square brackets in a typed answer become round ones.
- **A choice can be a picture:** `[[picture gate.png|Gate]]` in Twee,
  `* [picture gate.png] -> gate` in ink, or `picture gate.png: Our gate`
  with a caption. The bots post the pictures, then a button for each:
  `📷 Our gate`, or `📷 1`, `📷 2` with no captions. If the line after
  the choice is `Me: [picture gate.png]`, it isn't posted again.
- **An end with no `[ending]` line** counts as an ending of its own only
  if the story has no `[ending]` line at all.
- **Every day is a checkpoint**, with no line for it, so an ending of a
  three-day story offers each later day. The opening day makes none:
  starting again is always offered. `[checkpoint …]` adds others, for
  example before the last decision. Right before or after a `[day …]`
  line, it only gives that day's checkpoint another name.
- **Reminders** follow an unanswered question, at 1 hour and at 24, in a
  group too. They name the last speaker, using the story's language:
  `[Alice is waiting for you]`. `reminders` (below) gives other times, or
  none.
- In Twee, most of the rest of this file still works: variables,
  `<<if>>`, links that wait, `StoryCheckpoints`, `StoryEndings`,
  `StoryExtras`, `StoryAfterEnd`. What bracket lines do instead is
  ignored: `StorySpeakers`, `default speaker`, `StoryBusy`,
  `StoryBusyLong`, `StoryWaiting`, `StoryStatus`, `<<beat>>`,
  `<<typing>>`, `<<slow>>` and `<<fast>>`.
- **`<<img NAME>>` and `<<audio NAME>>`** work in Twee, as elsewhere in
  this file, but with the story's own files: they are
  `[picture NAME]` and `[voice NAME]`, a name with a space in double
  quotes. The rest of the line is the caption, or the voice message's
  words: `Bob: <<img gate.png>>Look!` is `Bob: [picture gate.png: Look!]`.
  On a line with both, the picture comes first and has the caption. In
  ink, write the bracket lines.

### Settings

Lines of `StorySettings`, or tags that open an ink file. The
others of `StorySettings`, like `kept` and `released`, work in both.
The last three are off unless `on`:

- `reminders: 1h, 24h`: how long after a question is asked each reminder
  of it comes, if it is still unanswered: up to 10 lengths of a minute or
  more, a comma between two. `reminders: off` sends none. These two times
  are what a story with no such line has. The bots can post only within a
  day of the reader's last message, so there the one at a day comes at 23
  hours, and a later one not at all.
- `music: rain.mp3`: music that plays over and over under the whole
  story, until a `[music …]` line changes it. Music is for a player with
  sound; the bots play none.
- `skip delays: on`: no wait is over 5 seconds. The story's own clock
  still moves by the whole length.
- `show countdown: on`, `show time away: on`: for a player that shows how
  long a wait has left, or how long the reader was away. The bots don't.

### Files

A story is one Twee or ink file, which defines all of it, its look too,
and a folder `media` with its pictures, voice messages, music, videos and
fonts. Another language can be a file of its own:

```
stories/night-walk/
  night-walk_en.twee      or night-walk_en.json, exported from Inky
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           shown in the German story in place of gate.png
    steps.mp3
```

A story can also be a file in the stories folder itself, but give one
with media its own folder, as all stories there share one `media`.

- **Pictures**, profile pictures too, are PNG or JPEG files up to 2 MB, **voice messages** MP3
  files up to 2 MB, **music** MP3 files up to 20 MB, and **videos** MP4
  files, up to what the chat service takes. A file missing, too large or of another kind is left out: its
  caption is posted alone, or `[picture]` if it has none, and the log
  says why. Only files in `media` are read.
- **From Twine**, use *Build → Export As Twee* (Twine 2.4 or later). The
  file starts at the passage Twine marks as the start, unless one is
  named `Start`.
- **From Inky**, use *File → Export to JSON*. A `.json` file that
  isn't an exported ink story is ignored. storyengine plays knots,
  stitches, choices, gathers, variables, conditions, sequences, cycles,
  shuffles, `RANDOM` and `SEED_RANDOM`; it doesn't play functions,
  tunnels, threads, lists or external functions, and `storyengine check`
  says so of a story that has them. Random picks follow ink's own rules:
  a shuffle shows each of its parts once before any comes again, and a
  play loaded again goes the same way. Bold and italic tags
  (`<b>`, `<i>`) and character codes like `&amp;` in a line, a choice or a question are
  shown as in Twee. Of a Twee and an ink file with one name, the Twee
  one is read.

### A skin

These settings, in `StorySettings` or as tags that open an ink file, give
the story a look of its own in the
[web player](../web/README.md#chat-stories). The bots ignore them, and
every one is optional:

```
skin: default
skin name: Greenhouse
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| Setting | What it is |
|---|---|
| `skin` | The skin the story starts with: `default`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim` or `xitter`. Any other name is the default one |
| `skin name` | Makes it the story's own, listed by this name beside those nine. The settings below do so too, by the story's title if it has no such name. It is `skin` with their changes |
| `light NAME`, `dark NAME` | One of the colours below, for light or dark mode: `rgb` or `rrggbb`, with no `#`, which begins a tag in ink |
| `bubbles`, `pictures` | The corners of the messages and of profile pictures: `round`, `soft` or `square` |
| `text font`, `title font` | WOFF2, WOFF, TTF or OTF, up to 2 MB |
| `message sound`, `sent sound`, `choice sound` | For a message that comes, one that is sent, and choices that appear: MP3, up to 2 MB |
| `layout` | `log`: one column of text in place of a list of chats, with no header, and the choices under it. The messages of all chats are in it, in order, so it suits a story with one chat |

The colours: `background`, `panel`, `text`, `muted` (small text), `line`,
`button`, `bubble` and `bubble text` (others' messages), `mine` and
`mine text` (the reader's), `accent` and `accent text` (buttons, marks to
notice), `active` (links, who is online), `wait` and `wait text` (a
wait's card).

Fonts and sounds are read from `media` only. A setting that can't be is
left out, with a note on opening the story, and `storyengine check` says
so. The reader can pick another skin at any time, and keeps it. People's
pictures are in [`[profile …]` lines](#messages-and-bracket-lines).

### A style sheet

A file named `skin.css`, up to 256 KB, in `media` or beside the story,
gives the story a skin of its own with that style sheet, so that it can
look nothing like a messenger. No setting names it: it is used if it is
there, the one in `media` if both are, by every story in the folder.
[An example](../testdata/field-notes) is a page of a notebook. It
goes on top of `skin`; a skin the reader picks instead is shown without
it. The pictures and fonts it uses are in `media`. A Twee passage tagged
`stylesheet`, where Twine keeps its own, is ignored.

These classes are the parts it can style, and will stay. Tags and
attributes work too, but only the ones here are sure to stay:

| Class | What it is |
|---|---|
| `.story` | The whole screen |
| `.chats`, `.chat-row` | The list of chats, and one of them |
| `.title`, `.search`, `.buttons` | Over the list: the story's title, the field to search in, and the buttons for the chats, the search and the settings |
| `.filters` | The buttons for all chats, the unread ones and the groups, with four chats or more |
| `.people` | A row of faces, each opening its chat, with five chats or more |
| `.chat`, `.header` | The open chat, and its top line with the name |
| `.scroll`, `.messages` | What scrolls in the chat, and the column of messages in it |
| `.turn`, `.turn-body` | Messages in a row by one person, with the picture; and without it |
| `.message` | A message, or a line of the story's: `data-from` is `me`, `other` or `notice`, `data-name` who sent it, and `data-kind` one of `say`, `picture`, `video`, `voice`, `location`, `typing`, `status`, `day`, `gap` |
| `.name`, `.time`, `.photo` | The sender's name, the time, and a picture or video, in a message. The name is there in every chat, also over the reader's own messages, but is shown only for the others in a group |
| `.stamp`, `.sent` | A time between messages five minutes or more apart, and a word under the reader's last message |
| `.intro` | A card that opens a chat: the face, the name and the bio |
| `.face` | A profile picture, anywhere |
| `.typing` | The dots of someone typing |
| `.choices`, `.question` | What is under the messages, and the question over the choices |
| `.choice` | A choice |
| `.answer` | The field for a typed answer. Where a story has `[ask …]`, keep it in sight |
| `.wait` | The card of a wait |
| `.ending` | The buttons after an ending |
| `.profile`, `.profile-photo`, `.bio` | A profile's page, its picture and its words |

Not every skin shows `.search`, `.filters`, `.people`, `.name`, `.stamp`,
`.sent` and `.intro`: `display: block` or `flex` brings one out, `none`
puts it away. The skins themselves are style sheets of this kind, one
block each in [the player](../web/player.html), and examples to start
from; they use the page's own names for the parts.

The colours are there as `var(--background)`, `var(--bubble-text)` and so
on, with a `-` for each space. Over a skin other than `default`, some
rules need `!important`. A rule can be for the classes above, in `@media` or
`@supports` or in neither, and `@keyframes` and `@font-face` work; a rule
inside another rule doesn't. A file is named as in
`url(stars.png)`: a picture, or a font for `@font-face`.

Everything else is left out, with a note on opening the story: `@import`,
web addresses, `data:`, `image-set()`, and classes and ids that aren't
above. Anyone can write a story file, so its style sheet can't contact
another computer, which would learn of the reader, nor change or cover
what isn't the story's: the settings always stay in reach, in the top
right corner.

### Characters to take care with

Square brackets, colons and letters with accents are safe in both
editors. In Twine, a line can't start with `::`, and what looks like a
macro (`<<`) or a link (`[[`) is one. In ink, some characters have a
meaning of their own; write a `\` before each to show it:

| In a line | ink reads it as | Write |
|---|---|---|
| `#` | the start of a tag, not shown | `\#` |
| `//` | a comment: it cuts a web address short | `\/\/` |
| `\|` | an error, but in `{ }` | `\\|` |
| `{`, `}` | code | `\{`, `\}` |
| `->` | a jump to a knot | `\->` |
| `*`, `+`, `-`, `~` as the first character | a choice, a gather, code | `\*`, `\+`, `\-`, `\~` |

A line can't start with `==`, `TODO:`, `INCLUDE` or `VAR`, even with a
`\`; with a speaker's name before them, it can.

- **A choice's square brackets** are ink's: `* [Go and see]` shows the
  words on the button. `* Go and see` does as well, and is not posted
  twice.
- **An answer's variable** has to be declared: `VAR pet = ""` for
  `[ask pet Name the hedgehog]`.

An `[ask …]` whose variable starts as a number, `<<set $age = 0>>` in
`StoryInit` or ink's `VAR age = 0`, keeps an answer that is a number as
one, so `$age + 1` adds. In Twee any other answer is kept as text; in
ink it leaves the variable as it was. A `<<textinput>>`'s answer is
always text, as in Twine.

### Translations

Either of these, in Twee and in ink. The story is listed once, with a
button for each language.

**A story file for each language**, `night-walk_en.twee` and
`night-walk_de.twee`, each with the same title (see
[Languages](#languages)).

**A translation file** beside the story's file, named after the whole of
its name: `night-walk_en.twee.fix.fr.json`.

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

It works as [a package's](#fix-files-corrections-and-translations-of-a-packages-text)
does, with the same ids, `en` and `base`. What differs:

- `T:Start#2` is the third line of the passage `Start`: lines count
  from 0, empty ones left out. In ink it is the third piece of text of
  that knot, its choices' and tags' counted too, and `T:#N` is one of
  the text before the first knot.
- `en` is the fingerprint of the line in the story's file, whatever
  language that is in. `storyengine fixstamp night-walk_en.twee
  night-walk_en.twee.fix.fr.json` fills them in. A line with no
  translation, or changed since, stays as it is in the story's file, and
  `storyengine check` says how many do.
- A bracket line keeps its first word, its file, its variable, its
  length: only a caption, a title, a name of a group, a status or a
  profile's words can change.
- The story's file must name its language (`_en`), and a story file in a
  language is used over a translation into it. Only `"kind":
  "translation"` works: to correct a line, change the story itself.
- **Readers can share translations.** With `STORY_TRANSLATIONS` set, the
  engine also [downloads](#downloaded-fix-files) those its index lists for
  the story file, by the whole of its name, as `story`:

  ```json
  {"path": "night-walk/translation.fr.json", "kind": "translation",
   "lang": "fr", "sha256": "…", "packages": [
     {"platform": "story", "id": "night-walk_en.twee"}]}
  ```

  It is kept as `night-walk_en.twee.fix.fr.fetched.json`. A story file in
  that language, or a translation file put there by hand, is used over
  it, and one with no line that fits the story is left out. The story's
  own file is never sent, nor its name.

### What readers see

In a chat, on Signal, Telegram, Discord or Slack:

| In the story | Posted |
|---|---|
| A message in a private chat | `**Alice:** Are you awake?` |
| A message in a group | `[Garden keepers] **Bob:** Who left the gate open?`, with no group name if the story has only that chat |
| A picture, a video | The picture or video, with its caption |
| A voice message | A voice message; on Slack, an audio file |
| A place | `**Alice:** 📍 North gate` |
| A status, who joined or left, a day | A line of its own in italics, `[Alice is asleep]`, with no length |
| Choices | Buttons; on Signal, letters |
| `[ask …]` | The question; the reader's next message is the answer |

While a play goes on, choices already made stay closed. An ending offers
the checkpoints the play has passed, and to start again.

The [web player](../web/README.md#chat-stories) shows a list of chats and
the messages in bubbles, with the story's clock beside them, and what the
bots leave out: profiles, music, skins, and, if the story turns them on, how long a
wait has left and how long the reader was away. `StoryExtras` and `StoryAfterEnd` are for the bots only.

### Checking a chat story

`storyengine check -v` also reports, with the line or the knot:

- a word that is perhaps a misspelt keyword (`[pictrue gate.png]`), and a
  keyword with something missing after it;
- a speaker's name with nothing after its colon;
- a length that isn't one, as in `[delay 20 min]`, or in `reminders`;
- a name before a colon that no `chat`, `group` or `joined` line has, if
  it is used more than once, is like one that a line has, or has a
  picture or the like after it: any other is taken for plain text;
- a picture, voice message, video, music, font or sound that is missing, too large or not of
  its kind;
- a wrong value in a skin setting, and a Twee passage tagged `stylesheet`;
- in ink, an `[ask]` whose variable isn't declared;
- a story with no `[ending]` line, or where nobody can speak;
- a translation file it ignored, and why, and how many lines of a
  translation are left in the first language.

## Stories in the waypoints/categories JSON format

A game package (Game packages, above) can hold its story as JSON files
at the top of its `assets/`: for each language `XX`, a
`waypoints_XX.json` and a `categories_XX.json`, and, if it has one, a
`strings_XX.json`; and, for all languages, the app's `engine.js` and
`styles.json`, if it has them. The engine turns each language into a
story as if written in Twee, so everything above, from endings to
rewinds, works the same. The files are read from the package, or a
slim copy of it, as it is.

```
stories/garden/
  garden.apk            (assets/waypoints_en.json, categories_en.json,
                         strings_en.json, waypoints_de.json, …)
```

| File | What it holds |
|---|---|
| `waypoints_XX.json` | the story: each waypoint's entries (below) |
| `categories_XX.json` | the choices' buttons (below) |
| `strings_XX.json` | optional: an app's strings, from which the story's busy and waiting lines and its checkpoints are made (below) |
| `engine.js` | optional: the app's engine, which says which typed answers are personal data (below) (the web player also runs its pace, web/README.md) |
| `styles.json` | optional: the app's styles, whose keys are its speakers (below) |

- **Ids and title:** each language is a story, its id the game folder's
  name (for a package in the stories folder itself, its app's, below),
  `_` and the language, in lower case: `garden_en`, `garden_de`. They
  are listed as one story, titled with the folder's name, unless the
  story's own `StoryTitle` names it: then by the title
  most of them have, on a tie the English one's.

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
  {"identifier": "End", "title": "No, sorry", "short": "No, sorry", "full": "No, sorry", "destructive": false}]}]
```

The entries:

| Type | What it does |
|---|---|
| `text` | a line: `js` is a JavaScript string, `"…";`, with its escapes; text in italic tags is shown in italics, in bold tags in bold, and other tags are left out (a `<<` or `>>` is text). Strings and `gameData.story.v` joined with `+` work too |
| `dialog` | who speaks the next `text` entry, by ID, even past a delay or into the next waypoint; the lines after that are the story's own |
| `choice` | the category whose actions are the choices |
| `waypoint` | goes on to that waypoint once the waypoint's path is played, as the engine plays it: if anything shown follows it there (a line, a choice, a delay, another `waypoint`, an ending, music…), it is not taken, the last one with nothing shown after it deciding; what only sets variables after it runs first |
| `delay` | waits that many milliseconds, with the busy line, however short; then a `waypoint` with nothing shown after it is a timed jump, and text goes on after the wait |
| `if_block`, `else_if_block`, `else_block`, `endif_block` | conditions, which nest |
| `void` | `gameData.story.v = true`, `false`, `null` (not set), a string or a number; `v++`, `v--`, `+=` and the like |
| `game_over` | an ending, there |
| `text_input` | asks for a typed answer, kept in its `target`, `gameData.story.v`, then goes on to its `waypoint`: what its `js_unset` shows asks, its last line with the question, the lines before it posted first, and what its `js_set` shows is the reply (`<<textinput>>` above). One that stores personal data is never asked: the story goes on as if declined, and a line that would show the answer is left out. Personal data is a variable `engine.js` reads, as the engine reads what it sends on; with no `engine.js`, every answer is taken as personal. This is a rule of thumb, not the app's own: a name its engine only shows would be declined too, and an address sent without the engine reading it would be asked |
| `countdown` | a countdown of `js` milliseconds (`<<countdown>>` above) |
| `urllink` | a web link, `js` its label, `\|`, then its address: posted as `label: address`, with `http://` before an address with no scheme, as the app opens it |
| `interface`, `endinterface` | the app's system interface, on and off: the choices between them are in capitals, as the app shows them; a waypoint reached both ways tests which, with `$__system` |
| `music`, `music_start`, `music_end` | music: left out, as chat plays none, and counted by `storyengine check` |
| `placement`, `netcheck` | the app's own services, not story: left out, and counted |
| any other type, like layout | left out, and counted by `storyengine check` |

Conditions take `gameData.story.v` (as `$v`), strings, numbers, `true`,
`false`, `null`, `==`, `!=`, `<`, `>`, `<=`, `>=`, `&&`, `||`, `!` and
`engine.visited()`, the waypoint's `visited()`, and
`engine.visited("Garden")`, that waypoint's (`0` for a name that isn't
one, which check reports). A comparison standing as a statement, in a
`void`, changes nothing, as in the app, and is noted. Values may also be
`engine.either(…)`, the engine's `either(…)`: one of its values, at
random, and `gameData.story.v.toLowerCase()` or `.toUpperCase()`, the
variable's text in lower or upper case. A single `&` between two tests,
each a comparison or a `!`, is `&&`, as JavaScript's result is true
where both are. `typeof gameData.story.v == 'undefined'` (or `===`,
`!=`, `!==`, with either quote) tests whether `v` is set, read as
`$v is 0`, where the story never gives `v` a value that would read so:
only strings that are neither blank nor `"0"` (which equals `0` here),
numbers that aren't 0 and `true`, never `false`, `null`, `""`, a value
it works out, `v++`, a typed answer (which may be `0`), a write it
can't read (as one in an `if`), one by an entry other than a `void`, or
one by `engine.js`; `storyengine check` notes how many variables are
read so. A
`text` entry that is only `;`, an empty statement, shows nothing, as in
the app.

**Speakers.** A `dialog` entry names the speaker of the next `text`
entry only, all its lines. Every other line is the story's own voice,
and posts plainly. `system`'s lines are in italics, as a line wholly in
square brackets is. Anyone else's start with their name in bold,
however many lines they have: `**Bob:** line`. The name is the ID
with its first letter in capitals.

Where who speaks depends on the path taken, the line picks its style as
it is played.

With a `styles.json`, a JSON object whose keys are the speakers' IDs
with a style, a `dialog` ID is matched as the app matches it: `system`
in any case is the system's voice, in italics; a key, as written, is
that speaker; and any other ID, which the app shows in no speaker's
style, is the story's own voice.

**Speakers' pictures.** A waypoints story in a package whose app shows
a picture beside each line, by its speaker, is shown in chat in another
way. The app's code is found by its shapes: a method putting numbers in
a map by string keys, at least half of them `styles.json` keys, each a
picture of the package (`resources.arsc`) or a number for none; and a
key `ID_typing` of a style's that the code gets from the map by name,
for a line in no style, which makes `ID` the default speaker. The style
the app looks up by name where it titles its notifications is the
story's service.

An iPhone app's `styles.json` names the pictures itself. The key it
does so under is found in the code: a method puts up the image named
by what it looks up under that key, or by what a method of the app's,
which storyengine runs, makes of that and the language. A style naming
`""` has no picture. The style of a line in none is the one with a key
on that the code tests before it sets what that first method gets
(`ID` again, for a style `ID_typing`). The code says nothing of a
service: it is the one speaker, if any, with the built-in mark of a
service's picture (below, and GAMES.md).

Then, in chat:

- A line in no style is the default speaker's, posted plainly: the only
  lines not in italics.
- A line of a style with no picture, as `system`'s, is in square
  brackets and italics, `_[Line lost.]_`, as the earlier games' system
  lines are.
- Any other speaker's line is in italics after their mark: the default
  speaker's name in bold, `**Alice:**`, from the strings file's value
  keyed by their ID, else the ID with its first letter in capitals;
  another's initials in bold, `**BO:**`, their picture's file name upper-cased
  where it has two or three letters (after any `_talking` or
  `_typing`), else a built-in emoji where storyengine knows the picture
  (by the SHA-256 of its file, or of the pixels of one out of an asset
  catalog), else the ID.
- These lines are heard as on a phone's speaker, a **call**: a call
  starts with such a line after a wait (a `delay` entry), the start or
  a rewind, and lasts till the next wait. As it starts, the default
  speaker's own picture is posted, captioned "incoming call", and each
  line of it after 🔊: `🔊 **BO:** _Bob answers._`. The service's lines
  and the system's are never on a call. Nobody types on a call: no
  "typing…" shows before its first line or any line while it lasts,
  though each waits as long as ever.
- Outside a call, a speaker's picture is posted, captioned with their
  mark's name or initials, the first time they speak in a playthrough;
  never on a call. A restart, a rewind or a past choice taken again
  starts a playthrough afresh.

`storyengine check -v` says when it is derived. A story with no such
code is shown as above.

**What is skipped.** A statement or condition the engine can't run,
like an array or a function other than `engine.visited()` and
`engine.either()`, is
skipped, and a condition taken as false. `storyengine check
stories/garden` checks each language, and says what it skipped and left
out as counts, like "skipped: 1 array assignments, as arrays aren't
supported", without the story's text.

**The strings file.** `strings_XX.json`, for the language of
`waypoints_XX.json`, is a flat JSON object of ids and their text. The
engine makes four special passages from it, as if the story had them:

- **`StoryBusy`:** the text of the one id like `story_…_is_busy`,
  for instance `"story_bob_is_busy": "[Bob has gone fishing]"`; an id
  ending `_is_busy_long` doesn't count.
- **`StoryBusyLong`:** the text of the one id like
  `story_…_is_busy_long`, posted at a delay of an hour or more.
- **`StoryWaiting`:** the text of the one id like
  `story_…_is_waiting_for_you`.
- **`StoryCheckpoints`:** where the one array of waypoint names set in
  a `void` (below) whose every waypoint's name is an id of the file has
  one, as `"Garden": "Morning"`, those are the labels, as the app looks
  them up, and `storyengine check` says so. Else
  `dialog_rewind_option_1`, `dialog_rewind_option_2` and so on, from 1
  till one is missing, are the labels. Their waypoints come from the one array of waypoint
  names, of the same length as the labels, set in a `void`, as in
  `gameData.story.marks = ["Garden", "Shed"];`: label 1 is the first
  waypoint's, and so on. The passage is written as links,
  `[[label|waypoint]]`, as above; that array isn't counted as skipped. A label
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

## Stories in the `.nge` node-graph XML format

Some game packages keep their story as a graph of nodes in XML, in
`.nge` files in folders of `assets/`, a file for each language, with
the interface's strings and the engine's settings beside them. The
format is one app engine's own and has no public name; "node graph"
alone is a general term for any story stored as nodes and the
connections between them, and other games use other node graphs. A
package's files:

```
assets/x/plot/story.nge             the root language's story
assets/x/plot/de/story.nge          German
assets/x/plot/fr/story.nge          French
assets/x/words/Localization.xml     the default strings
assets/x/words/de/Localization.xml
assets/x/game.cfg                   the engine's settings
```

The engine reads such a package as it reads one of Twee files, turning
each language into a story as if written in Twee, so endings, rewinds
and checkpoints work the same.

- **Files:** the `.nge` files, up to four folders deep, of the name most
  of them have; another, like a test graph, is left out with a note. The
  one in the folder nearest the top is the root language's, the others
  are in its folders, one for each language.
- **Languages:** `game.cfg`'s lines
  `localization.language.CODE.path=x/words/FOLDER` name each
  language's strings folder, the last line for a language winning; the
  root strings folder is the `default` language's, else the one most
  folders are in. A story folder is in the language whose strings folder
  has its name, the first line naming it deciding, and the root file in
  the first language whose strings folder is the root one, with no
  folder of its own (the `default` aside). Without a `game.cfg`, a
  folder's name is its language, `jp` being `ja` and `cn` `zh`, and the
  root file is English, unless a folder is; then it has no language.
- **Ids and title:** as for a game's other files: the folder's name, or
  the package's id, `_` and the language, `bob_de`. The title is the
  app's name, from its manifest, as for a waypoints story.

The file is `<narrative>` with `<settings>`, `<nodes>` and
`<connections>`. Each node is an element named after its kind, with an
`id`, and its own children: `<text value="…" color="N">` lines, a
question's `<answer1 value="…">` and `<answer2 …>`, a variable's
`<variable name="…" value="N">` and `<operator value="…">`. A
`<connection inputID="A" inputSocket="S" outputID="B">` leads from node
A's output socket S to node B: the format names the node a connection
leaves its "input". The XML is read leniently, a bare `&` being text,
as the apps' own reader takes it.

| Node | What it does |
|---|---|
| `startNode` | where the story starts, `Start` |
| `narrativeNode` (also spelt with one r) | its texts, a line each; an empty one shows nothing |
| `questionNode` | its text, a line, then a choice of its answers: the first goes on by socket 0, the second by socket 1 |
| `waitNode` | a delay of its `delay`, in seconds, rounded up, at least a second; a text of its own is its busy line; with several ways on, one at random after it |
| `variableNode` | `=` sets the variable to the value, `<` takes the value away, and any other operator adds it, as the apps' engine does |
| `conditionNode` | compares the variable with the value, by `=`, `!=`, `<`, `<=`, `>` or `>=`: true goes on by socket 1, false by socket 0; an unknown operator is false, and check reports it |
| `checkpointNode` | goes on; a checkpoint (below) |
| `endNode` | an ending |
| `defaultTextNode` | lines shown for other nodes (below) |
| `defaultNotificationNode` | the app's reminders (below) |
| any other node | goes on |

A node with several ways on, other than a question or a condition,
takes one at random, as the apps' engine does, and one with none ends
the story there. Variables are whole numbers, 0 until set. A line in
a colour of the `<mapColors>` other than its kind's own, from
`<nodeTextColors>`, is in a tag of its colour, `<c3>…</c3>`, so shown
in bold, unless `StorySpeakers` names `c3`. A text's `delay` counts
half-seconds, 1 s if it has none: one of five seconds or more is a
`<<beat>>` before its line (an empty text's before the next line of
the passage), the designer's pause; a shorter one is about the
engine's own pause to read a line, and left to it. These stories
play at the bot's one pace, as every story does. A text's
`alignment` is left out, and a node's `title`
and the texts of variable and condition nodes, the editor's notes, are
never shown: check counts the notes.

A variable, condition or wait node, or one with no lines, is played in
the passage that leads to it, up to 256 such nodes in a passage: past
that, one is reached by a link to a passage of its own, so nodes that
many branches share are not copied for each. Another node is a passage
named `n` and its id, `n42`.

**Default nodes.** Output socket S of a `defaultTextNode` leads to the
lines shown for nodes of the kind the apps' engine numbers S + 1: 1 the
start, 2 an ending, 3 a narrative, 4 a checkpoint, 5 a question, 6 a
wait, and so on. Its nodes are no passages of their own, nor reported
as unreachable. The start's lines are posted as the story starts, an
ending's at each ending, and a checkpoint's at each checkpoint, their
conditions and variables as in the story; the wait's lines are
`StoryBusy`, and, as the app shows them at every wait, the busy line is
posted at every delay (`busy: every delay`). A `defaultNotificationNode`'s
socket for a question leads to the reminders of a question left
unanswered: the first is `StoryWaiting`. Its socket for an ending leads
to the reminders the app schedules as an ending is reached: they are
`StoryAfterEnd`, each text with words a post, after its own `delay` and
those of the texts before it, added up, following each node's first way
on; one due with the one before, no delay between, joins its post. Its others are left out, as chat posts none, and check counts them.

**Checkpoints.** The checkpoint nodes, in the order a walk from the
start first reaches them, are `StoryCheckpoints`, labelled from the
strings tables (`Localization.xml`, a spreadsheet's XML, each row's
first cell a key and its second the text): by the keys of the one
prefix that, followed by a node's id, names more checkpoints than any
other, and half of them or more, as in `mark_42`. The language's table
is read first, then the default one. `Start` is labelled by the key of
its own id, or else of the first node of the start's default lines,
if there is one. A checkpoint with no label is left out, and check
says so.

## Stories in Unity builds with Fungus

Some games are made in Unity with Fungus, a kit of flowcharts whose
blocks of commands say lines, offer choices and set variables. The
engine reads such a game as a story as if written in Twee, so endings,
rewinds and checkpoints work the same.

A Unity build made with Mono whose story is not Fungus data but its
own C# code, chapters that type the player's replies into a chat and
wait for the player's answer, is recognised by the shape of that code
in `Managed/Assembly-CSharp.dll`: a base class with an `int` field for
the answer and an iterator that sets it to 0 and waits until it is
set, and classes deriving from it whose iterators call a method taking
a string and a bool that returns an `IEnumerator`. The build is found
as below, and played as its code plays (Chat games whose story is
their code, below).

- **Passages:** each block is a passage, `s1 Garden gate` for block
  `Garden gate` of the scene with build index 1. `s1` is the scene's
  start: it sets the scene's variables to their saved values, marks its
  blocks unplayed, and plays the blocks that start with their
  flowchart or the game (`FlowchartEnabled` and `GameStarted`). A block
  a Fungus message starts (`MessageReceived`) plays where the message
  is sent. A block started by any other kind of handler plays only
  where it is called, and check names the kind. Each scene's start is
  a checkpoint, `Part 1`, and `Start` plays the first scene that has a
  flowchart, unless the title's New Game says otherwise (below).
- **The build:** its data folder, in a game folder or a zip of the
  build, in a game folder or dropped into the stories folder itself.
  The data folder is found by what it holds, `data.unity3d`, or
  `globalgamemanagers` and `Managed/`, up to five folders down, the
  shallowest first. So any platform's layout is read:
  `Alice at the Gate_Data/` for Linux and Windows,
  `Alice at the Gate.app/Contents/Resources/Data/` for macOS, and
  `assets/bin/Data/` in an Android package made with Mono. Its scenes, in
  `data.unity3d` or loose, and its code, `Managed/*.dll`, are read in
  memory; a zip's stored files where they are, others within the
  package limits (Game packages, above); macOS's `__MACOSX` copies are
  no build's. Sound is never read. Each script's saved fields are
  worked out from its class, as the build's version of Unity saves
  them: a generic class other than `List` from Unity 2020.1 on, a
  curve's weights from 2018.1 on. A script whose data doesn't fit is
  left out, and check counts it. At most 64 assemblies of its code
  are read: the game's own first, then Unity's core and UI, then
  Unity's other modules, then .NET's. A damaged assembly is left out,
  and check counts it.
- **A build made with IL2CPP:** one with no `.dll` in `Managed/` but
  IL2CPP metadata, `Managed/Metadata/global-metadata.dat` in an Android
  package's data folder, `il2cpp_data/Metadata/global-metadata.dat` in a
  computer's, has its classes laid out from that metadata and its native
  library: `lib/arm64-v8a/libil2cpp.so`, else `lib/x86_64/`, of the APK
  that holds `assets/bin/Data`, or of its ABI's split beside `base.apk`
  (`config.arm64_v8a.apk`, `split_config.arm64_v8a.apk`), and for Linux
  `GameAssembly.so` beside the data folder. A 32-bit Android build, and a
  Windows or macOS one, can't be read, and check says so. Such a build is
  read only for SceneCanvas graphs and chat node components (Stories in
  Unity builds with SceneCanvas graphs, and with chat node components,
  below): Fungus and chat games whose story is their code need .NET code.
- **Id and title:** in a game folder, the folder's name in English,
  `garden_en`; dropped into the stories folder, its product name's
  (A package in the stories folder itself, above). Its title is, in an
  Android package, the app's name, as its manifest gives it, in the
  story's language where it has one, as for an app's Twee or ink story;
  else the product name, the data folder's or macOS app's name, in title
  case; else the name of the folder or package it was found by.
- **Languages:** a build made with IL2CPP whose SceneCanvas or chat node
  lines are I2 Localization terms is a story in each of the I2 sources' languages
  storyengine has, `garden_en`, `garden_de`…, English first, then in the
  sources' order, each titled in its language as above, but listed, as
  an app's stories are, under the title most of them have. A language's
  I2 code is cut at its first `-` or `_`, so `pt-BR` is `garden_pt`; a
  second of the same language, one storyengine has none for, and a
  disabled or unloaded one are left out, and check notes each. With no I2 source it is one story,
  `garden_en`, each line its term. Any other build, one made with Mono
  included, is one story, in English. A build's graphs and terms are
  read once for all its stories, and the codes of its languages are kept
  in the story cache (`story-cache/unity-langs/`, a line per build, with
  the unity reader's revision and the zip's size, last change and
  sha256), so a restart needn't read it to know its stories.
- **Speakers:** whose a line is follows from the class of the command
  that says it, stock `Say` or a class of the game's own deriving from
  it, and from the story's shape. A stock `Say` of a Fungus character
  in its scene counts as a class of its own, that character's, named
  by the name the character shows, else by its game object's name. The reader's own lines (`player
  speaker: me`) are those of the class that starts more than half of the
  blocks a choice leads to that start with a line, else stock `Say`'s,
  if another class has lines too; of the rest, the class with the most
  lines is plain, so a story of one class alone is all plain. Any other
  has a tag of its own, named by the dialog box its lines are shown in,
  where the class's code says which: one whose own `OnEnter` stores a
  dialog box into `setSayDialog` from a static property or field of a
  script that sits on the box. A box that shows no name beside its
  lines, no text but the one they are written in, is a voice with no
  name, as thoughts are. Its lines are posted in italics. One
  that shows a name, a short text of its own, is named by it; any other
  class is named after itself. A character's lines are named by the
  character.
  A `SetText` of the text in the dialog box that shows the name renames
  the speaker for the lines said after it, until the scene is left or
  another `SetText`. A line play can reach both before and after one
  keeps the speaker's own name.
  An exchange in which both the reader's lines and another's go on by
  themselves, with no click between, is one overheard: its lines are
  nobody's, marked `<<unnamed>>` and posted with no name, unless a
  character says them. A line that extends the one before it goes on
  from its own speaker's last, past empty lines of another's box.
- **Endings:** loading a scene with no flowchart, as the title is,
  ends the story: at `ending N` for the achievement `N` the game last
  unlocked, else at `ending`. Once a block marks an ending, unlocking
  an achievement, and then sets a hotspot active, by its own object or
  one above it, as an end card's button is, the scene's hotspots are
  offered only if set active after that point: the card covers the
  rest. An achievement won by a block that sets no hotspot active after
  it hides none. Where New Game is read from the title's code (below)
  and the game marks its endings by achievement, the title loaded with
  no achievement unlocked is no ending if play can't reach it before
  an ending is marked: from `Start` or a checkpoint, every way to it is
  through a hotspot offered only under a game object, or as one, that
  starts inactive and that only a block sets active once it marks an
  ending, or just before, with only SetActives, SetVariables and Ifs
  whose every branch, an Else among them, marks one between, and with
  no SetActive of a variable's in its scene. Then
  `ending` plays New Game again, by links, and `StoryEndings` leaves it
  out; else it stays an ending, as above.
- **Pace:** such a game waits for a tap after each line, its own
  writing speed being how fast a line is typed out, not a wait to read
  it: the story plays at the bot's one pace, as every story does.
- **Kept:** the saved values a reset of the game's saves keeps, and
  those saved after one, are `kept:` (Variables, above).

| Fungus | In the story |
|---|---|
| `Say` | its lines, one a post: `{wc}`, `{wi}`, `{wp}`, `{c}` and `{x}` start a new one; `{w=2}` is `<<beat 2s>>` before the next, `{i}` to `{/i}` italics, `{b}` to `{/b}` bold, `{$rings}` the variable; other tags are left out; one that extends the line before it joins it |
| `Menu` | `<<choice [[Open the gate\|s1 Gate]]>>`, offered once the game is idle, hidden once its block has played if Fungus hides it; a block that starts with the reader's own line has it as the choice's reply, said once |
| `Call` | `<<display "s1 Bell">>`; one that stops its block plays nothing after it, nor does a block's call of itself, in any mode, which Fungus plays as a jump back to its first command; in a block another waits for, that call is left out and the block is played once, so its caller goes on; one that starts its block again, or would show blocks too deep, goes on by a link where no choice is offered |
| `If`, `ElseIf`, `Else`, `End` | `<<if>>`, `<<elseif>>`, `<<else>>`, `<<endif>>`; a condition in the form Fungus 3.13 and later saves (an `anyVar` or a list of `conditions` in place of the variable) isn't read: it is taken as false, and a note counts it |
| `SetVariable`, `RandomInteger` | `<<set>>`; a bool is 1 or 0, and a random number never reaches its maximum, as in Unity; a `SetVariable` in the newer form isn't run, and a note counts it |
| `SaveVariable`, `LoadVariable` | `$pp_KEY`, the value saved under `KEY` |
| `Wait` | `<<beat>>`, if a second or more |
| a message a block starts on | plays the blocks that start on it |
| a hotspot (something clicked that sends a message) | labelled by the caption its button shows (a text on its own game object, or the one text below it, if short enough for a label), else by its message; its label is a choice offered when no other is, the scene's actions, while it and every game object above it are active, as in Unity: a `SetActive` of its own object or of one above it, or a game's own command whose code sets it active or inactive, takes it away or gives it back; each starts as it is in the scene, so one under an object that starts inactive waits for one of them to turn it on, and is never offered if nothing does, which a note counts; an object that starts inactive and that only a `SetActive` of a variable's object or state may turn on is taken as active, and a note counts those |
| other commands, like moving, fading and sounds | left out, and counted |
| a command turned off | skipped, as Fungus skips it |

A game's own commands are played as their code shows them, each found
by its shape, never by its name:

- **Thoughts:** lines from a dialog with no speaker name are marked
  with `<<thought>>` and shown in italics within square brackets. They keep their story timing
  without showing a typing indicator.
- **A picture and a line:** a command whose saved fields are a sprite,
  a string and perhaps a bool. Its line is posted with its picture,
  `<<img>>`; one with the bool is the other's, and
  one without it the reader's own. The converter looks for a command
  that passes a picture and text to a UI controller. If the controller
  presents that picture in a panel and the scene's click handlers both
  dismiss the panel, with one also reading its sprite, the converter uses
  `<<offerimg NAME>>` to ask whether to accept it. If the command
  continues the block while the notification is open, the converter
  pairs two events using `<<picturerequest ID>>`, including for a
  text-only offer (`<<offertext>>`). The first posts the request and
  its buttons using the caption from the buttons' shared panel when
  available. The second waits for a decision
  on that post after the block's dialogue. Rendering pauses at
  `<<picturedecision _name>>` and resumes in the same block with the
  temporary variable set to 1 for Accept or 0 for Decline. Saves and
  message chains triggered by opening the offer run only on Accept.
  Decline skips the offered content and opening effects. What an
  accepted offer holds is posted with no speaker's name, as it comes
  from the notification, not from the plain speaker. The picture is the
  sprite's part of its texture: Unity's crunched DXT1 and DXT5 textures,
  plain DXT1 and DXT5, ETC1 and ETC2 with and without alpha, and 8-,
  16-, 24- and 32-bit pixels are read, in
  the texture or streamed from a `.resS` file. Textures and sprites are
  read as their build's version of Unity lays them out, from
  Unity 5.5 for textures and 5.6 for sprites; the layouts were checked on
  Unity 2017.4 and 2019.1 builds, and later versions' are read from what
  is known of them. A picture is drawn at most 1920 pixels on its longer
  side; a smaller one keeps its size. It is sent as a JPEG, at quality
  85, to be quick to send and small on the players' phones. A sprite
  cut from its texture is often see-through on its outer edge. If those
  pixels are its only ones that aren't opaque, that edge is cut off, one
  pixel on each side, and the rest sent as a JPEG. A picture with any
  other pixel that isn't opaque is sent as a PNG instead. So is one under
  three pixels on a side that isn't opaque. A picture over the bot's 2 MB
  limit is drawn smaller, its shape kept, till it fits. A picture that
  can't be read is logged, and its line posted without it; check counts
  the UI images whose sprites can't be read.
- **Reading pictures:** the first picture reads the build's index: which
  file holds each sprite's texture, and where its pixels are. The index
  is a few KB. It is kept until the build is replaced, or 30 minutes
  after its last use. For a build in a folder, replacing any file of
  its data folder counts. Each picture is then read from the one file
  that holds its pixels, and the build is not kept open. `slim` reads
  each picture from the build itself, so that it keeps only the files
  the pictures use. Pictures are read
  one at a time, a few lines ahead of their lines, while other chats go
  on. A line waits for its picture up to 15 seconds, then is posted
  without it.
- **Scene illustrations:** the Unity reader uses the original sprites
  for an unambiguous opening view and large UI images revealed through
  activation, a fade-in or a switch to another view. A fade immediately
  following a thought can use the thought as its caption.
- **View navigation:** a hotspot that hands off to another block which
  fades between canvases and deactivates the hotspot's view can advance
  automatically when it is the only available action. With other
  actions available, the hotspot stays in the choice list.
- **A scene load:** code that loads the scene a string field names.
- **Game objects set active:** a command whose code calls
  `SetActive` with `true` or `false` on a game object one of its own
  fields holds, or that a component it holds is on, before it lets its
  block go on: in `OnEnter`, or in a closure or lambda that runs when
  something it starts ends, a tween, say, and from which alone the
  block goes on. It is played as a `SetActive` of each, in the order
  its code has them. Not counted: one skipped by an `if`, other than a
  null test, even if both arms set the same; one in a loop or a
  coroutine; one on a field the command's code sets itself; and one in
  a delegate when the block may go on before it runs: when `OnEnter`,
  or code that called the method making the delegate, calls `Continue`
  anywhere but on a path that ends at once and that only a null test
  leads to, as a `if (!wait) Continue();` does.
- **A wipe of the saves:** code that deletes every saved value; the
  keys it reads before and saves again after are `kept:`.
- **A numbered message:** code that sends a message made of a prefix
  and a saved number, `card` and `$pp_cards`. Sent by a command, it is
  sent where the command is; sent by the game's own code with 1 or
  more added, it goes on from each picture with a bool once its block
  ends, unless the bool is set: the chain of messages the game sends
  as each picture is taken. Any other number that code saves, a
  constant or a saved number plus a constant, is saved too, where the
  picture is: `$pp_taken` gets `$pp_hour` in the example game.
- **An achievement:** a command whose code unlocks an achievement, its
  id the command's whole number or enum field.
- **A block started by code:** an `InvokeMethod` of a method of the
  game's that calls a flowchart's `ExecuteBlock` once, on a flowchart
  it is given, with a constant or a string it is given, plays as a
  `Call` of that block. If the method first stops every block of that
  flowchart (`StopAllBlocks`) and it is the command's own, nothing
  after the command is played; else the block is played in turn and
  the rest goes on after it. Any other `InvokeMethod` is left out.
- **LoadVariable:** a key never saved leaves its variable as it is
  only if its code asks whether the key is saved, as stock Fungus's
  does; else it loads 0.
- **New Game:** where the build's first scene is a title with no
  flowchart, the calls its buttons' clicks set off, of methods of its
  scripts, are read, with the methods of the same class they call and
  the lambdas and closures they leave to run, as a tween's end does, a
  few calls deep. If exactly one of them loads a scene with a flowchart,
  by `LoadScene` or `LoadSceneAsync`, by name, path or build index,
  from one method, each way through which loads one scene of its own,
  chosen by at most one test of a saved number against a constant
  (`==`, `!=`, `<`, `<=`, `>`, `>=`, or `brtrue` and `brfalse` as a
  test against 0), the number read with no default or one of 0,
  `Start` plays it:
  `<<if $pp_visits is 2>>[[s2]]<<else>><<display "s1">><<endif>>`.
  The keys it deletes first, by name or as a loop over an array of
  them, that the story saves too are set to 0 before. A title where
  none of the clicks loads such a scene, or two do, another kind of
  test, a number read with a default other than 0, one load both ways
  through reach (as a `?:` of scenes is), a scene it can't tell or with
  no flowchart, a key it deletes or saves without naming it, a wipe of
  every saved value, a test of a key the story's commands don't save
  or load, or a save of a key they do, leaves `Start` as above.

`storyengine check` counts what was left out, by class, and the Ifs,
calls and waits it played another way; `storyengine check -v` counts
what was derived from the code, by kind, and says how New Game starts
the story, or why it is not read, and whether the title shown with no
ending marked is played as New Game or stays an ending. Neither shows any of the game's
text.

## Stories in Unity builds with SceneCanvas graphs

Some chat games are made in Unity with a node-graph kit whose story is
a `SceneCanvas` object for each day: a graph of nodes, each a script
class, in the order the canvas lists them (its `windows`), each line
an I2 Localization term translated into the game's languages. The
engine reads such a game as a story as if written in Twee, one story
for each language, so endings, rewinds and checkpoints work the same.
How the build and its terms are found is the Unity read's (Game
packages, above); this section is how the graphs become a story.

- **Passages:** a day's start is `Start` for the first day and `d2`,
  `d3`… for the others; a node that shows a line is `d` and its day,
  `n` and its index in the canvas, `d2n417`. A death's retry of a node
  is the node's name and `r`, and a choice's wait before a node its
  name and `w`. The canvases' titles and other names are never read.
- **Who speaks:** the chat's contacts are `c1`, `c2`… in the order the
  game keeps them, named in `StorySpeakers` by the game's own names,
  read when the story is read. With one contact speaking, it is the
  `default speaker`; with more, each line is in its speaker's tag.
- **Flags:** the game's optional items are `$o1`, `$o2`… in the order
  of its list of them, false until obtained.

| Node | What it does |
|---|---|
| `StartNode` | a day's start: its first line comes at once, with no wait or "typing…" |
| `TextNode` | its line, then on |
| `DecisionNode` | its line, then a choice of its two options, both kept when they lead to the same node; one with no text is "…" |
| `DeathNode` | its line, then the retry of the node it leads to, the flags kept, as the game's retry is |
| `NextChapterNode` | its line, then the next day's start, the day the canvas leads to |
| `EndNode` | its line, in brackets, said by no one: an ending |
| `ObtainOptiStoryNode` | `<<set $o3 to true>>`, then on |
| `OptionalStoryNode` | `<<if $o3>>` its other way on `<<else>>` its way on `<<endif>>`; with no item, its way on |
| `StatisticAddNode`, `StatisticCalculationNode` | on: statistics are left out, and counted |
| `AddContactNode`, `SwitchContactNode` | on: the contact panels are left out, and counted |
| a content node | read only as the line of the node that holds it |
| any other node | on, and counted |

A node that shows no line is played in the passage that leads to it,
up to 64 in a row and 256 in a passage, past which it is a passage of
its own; logic nodes that lead round to themselves are cut, and
counted. The lines of deaths, of a day's end and of the endings, which
the game shows only as phone notifications, are posted as the others
are, as a notification would arrive in the chat.

**Timing.** Each line comes as the game times it, with a `<<typing>>`
(Text, above), and the story's pace is zero. A node's wait is its
hours, minutes and seconds, a part that isn't a number or is below 0
being 0, at most 30 days. Its typing time is the game's: 0.45 s and
0.065 s for each UTF-16 unit of the line in the story's language, plus
the node's own extra, at least 0.25 s and at most 4 s more than the
extra, worked out in single precision as the game does. A line the
contact types comes its wait and typing after the line before it,
"typing…" shown from 0.2 s into its typing; a death's, a day's end's
and an ending's come their wait and typing after it with no "typing…",
as the game shows none for them. A wait the game shows as the contact
busy, of 10 seconds or more or of any minutes or hours, is a delay
before the line, `[[delay 40s|d1n5]]`, and its line comes its typing
after it ends: real time, as every delay is, with the busy line at a
delay of 30 seconds or more, as for every story. A choice that leads to
a line after such a wait leads to its `w` passage, the delay alone. A
retry comes its typing after the death's line, with no wait. A line
whose term the language lacks is left out, with its wait, and counted.

**Days and endings.** Each day's start is a checkpoint, `Day 1`,
`Day 2` and on, so once an ending is reached the story can be rewound to a
day, its flags as they were on reaching it: those of later days are
dropped too, where the game's own day replay keeps every day's but
its own. A canvas's next day is followed only from its
`NextChapterNode`, so a last day's link back to the first, with none,
is never followed. The endings have no names.

**The game's words.** The reader can give the story the game's own
words, from its terms in the story's language, for three of the
engine's small texts: the busy line, `StoryBusy`, and the reminder of a
question unanswered, `StoryWaiting`, each in brackets, shown as
written but for tags; and the word before a day's number in its
checkpoint's label, `Round 2` for a word "Round". Without them the
engine's own are used: `[user is away]`, its reminder and `Day 2`.

A Unity build's reader takes them, in every language, from the I2
terms the game shows them with, chosen by key and never by their text:
the busy line from the contact's away text (the one `Others` term
whose key ends in ` AwayText`), else the game's away status; the
reminder from its reminder notification; the day word from the header
of its day statistics. A term the language lacks falls back as the
source says, as a line's does. A word is taken only if it is one line,
not blank, at most 80 characters (40 for the day word), with no `[[`,
`<<` or `>>`, the day word one word with no digit, and the others
wholly in brackets once put in them; else the engine's own stays, and
the story's notes say which and why, with code names only.

`storyengine check` counts what was left out, by kind, and the links
it could not follow. It shows none of the game's text.

## Stories in Unity builds with chat node components

Some chat games are made in Unity with a story kit whose nodes are
components of a scene's game objects: one scene an episode, one
`ProgressNode` object a chat, that chat's nodes below it, and links from
node to node. Several chats go on at once, each with a queue of its own,
so the story is not turned into passages: it is interpreted as it plays,
as compiled ink is. The [web player](../web/README.md#unity-chat-games)
plays it by the same rules, with the game's own screens. A build is
known by a `ChapterManager` in one of its scenes; its `chapters` name,
in order, the `GameHolder` of each episode, and that the episode's
scene. The classes' field layouts come from the package's own IL2CPP
metadata, and each line is an I2 term. An episode's start is a
checkpoint, `Episode 1`, `Episode 2`…, and the last one's end is the
story's one ending.

| Node | What it does |
|---|---|
| `ChatNode` | a character's message |
| `ReplyNode`, `EmptyDecisionNode` | answers to choose from, in the order the game places them, one with a condition only if it is met |
| `TimeNode` | a wait: one of a minute or more is a delay |
| `ConditionNode` | remembers something, counts, or goes one of two ways |
| `EventNode` | media sent, someone joining or leaving, a group's name, a character's new name, a profile's news, each a line of its own; online and offline changes are left out |
| `ProgressNode` | starts a chat |
| `LoopNode` | answers offered again till each is used |
| `PearlChainNode` | chats opened together, of which taking one up closes the others |
| `TeleportNode` | on |
| `CallbackNode` | a call, or a puzzle (below) |
| `BlockadeNode` | a level to pass: skipped, with the line "Mini-game skipped." |
| `ChapterNode` | the episode's end |

**Chats.** A line is `**Name:** text`, in a group `[group chat]` before
it, and in a chat the reader only looks in on `[private chat]`. When
answers wait in more than one chat, each choice starts with its chat.
When all chats wait for nothing but a puzzle that can't be played here,
that puzzle is passed.

**Calls and media.** Pictures are posted from the package. A picture the
package lacks is a line that says so, but for videos, which are
[downloaded](#downloaded-videos).

**Profiles.** The play keeps whom the reader has met, by a message or an
event, and what each gave: media sent in a chat or put on their profile.
`/story profile` shows a contact's name, picture and status, first the
character's own (`defaultProfilePic`, `defaultStatus`), then the latest
the story gave, and their things; `/story evidence` lists everyone's.
What an event's call puts on a profile without a word
(`SetPackageViaContainer`) is there with no line in the chat, once the
profile is public (`publicProfile`, `SetCharacterProfilePublic`), and
goes with `RemovePackageViaContainer`. A rewind takes them back to what
they were there.

**Map.** A place is opened by an event's or a call's `AddMapSpot`,
`OnlyAddMapUpdate` or `AddAndShowMapUpdateOverlay`, which names it. The
main scene's `MapState` names the map's scene (`mapSceneToLoad`), whose
`MapManager` has the places (`mapSpots`), each with its `reference`,
`spotName`, `detailTextContent`, `spotPos` and `mapPictures`; one that
the story never opens is left out. The map is drawn from that scene
alone, seen from above by `mapCamera`: its canvases that stand in the
world, in their order, with their `Image`s (stretched, sliced or tiled)
and `SVGImageCustom`s (a sprite's own mesh and colours); then a copy of
the mark (`spotButtonPool`'s `prefab`) for each open place, as it is once
looked at. What a place's `additionalReferenceEvents` turn on or off, or
fade, is so once it is open. The picture takes in every place, open or
not, so that it never tells of more to come by growing. storyengine
then puts a letter of its own on the top of each mark, by the order the
places were opened in, on a disc small enough that no two places' touch.
A map whose
scene, camera or mark can't be read is left out, with a note in
`storyengine check -v`.

**Videos.** A video in a message, a call or a profile is posted as one,
from one of two places the build names for it: the package's
`StreamingAssets`, or a folder `media` in the game's folder, beside the
package, laid out as the app's own `media` folder is on a phone:

```
stories/mygame/
  mygame.zip
  media/
    en/Chapter_2/garden_en.mp4
    de/Chapter_2/garden_de.mp4
    universal/Chapter_2/sunset.mp4
```

Names are matched whatever their case, and no name or link leads out of
the folder. The folder can be added or filled at any time, with no need
to read the story again. A story in a language that has no video of its
own plays the one in the build's default language.

- The next line waits for the video's length, as its file gives it, for
  a minute at most (a few seconds in fast mode).
- A posted video has no still picture, and its subtitles are left out,
  unless they are in the reader's language and the video isn't: those
  are posted along with it.
- Where the video isn't there, isn't an MP4, or is larger than the bot
  takes, or the bot takes none, the line says there is a video, with its
  still picture, and its subtitles in the package are posted at their
  pace.
- A bot on several networks takes a video as large as the largest of
  them does. A chat on a network that takes less gets the line's text
  alone, without the subtitles.
- Videos are read one at a time, each shortly before it is posted and
  once the bot has fetched the one before, and none are kept. In place of
  one the bot has yet to fetch when storyengine restarts, its line is
  posted with its still picture and its subtitles, in one post.
- A `.zip` of such files put in the `media` folder is read too, as it is.

**Voice messages** and calls that are only sound are posted as the
app's own sound.

- Unity keeps each as Vorbis in a container of its own (FSB5). As one is
  posted, storyengine puts the same sound in an Ogg container: nothing is
  encoded again, and no file is written.
- signalbot must be new enough to take Ogg audio. It sends the clip as a
  voice message on Telegram, Signal and Discord, and as a file on Slack.
  Whether it plays there is up to each network's apps: some expect
  another sound format in Ogg.
- Its subtitles are posted after it at their pace, without waiting for it
  to end, so the story can be followed where it doesn't play. One shows a
  speaker's name only where the texts have it: the builds often keep a
  label for their makers there.
- With an older signalbot, or for a clip over 2 MB or one that can't be
  read, the line says there is a voice message, and its subtitles follow.
  The log says why. Clips are read for mono sound at 44.1 kHz of the
  qualities seen so far; `storyengine check` counts any others.
- A slim copy made before storyengine sent these has no sound in it: make
  it again from the full package.

**Puzzles.**

| Puzzle | Played as |
|---|---|
| the player's name | their first name in the chat, else typed |
| a number to call, a contact to add, a word to find | typed; case and spaces don't matter. After a wrong one it can be skipped: at once where the story has no answer of its own to it, else after three |
| several things to look at | a choice of each by its name ("Lamp"), or "Look at item 1" where it has none, and "Go on" once the game allows it |
| several cameras to look through | a choice of "View 1", 2…, each posting its video as often as it is picked, and "Go on"; the one the story waits for, or "Go on", ends it. On Telegram, one post whose video changes in place ([below](#cameras-in-one-post)) |
| anything drawn, dragged, searched for in a picture or timed | passed, with the line "Puzzle skipped." |

**Side scenes.** Some chapters have scenes with their own screens: a folder
of recordings, a live stream, sound from afar. Such a scene isn't played in a chat, but what it shows when the story comes to
it is posted there: its recordings, the sounds it plays once, and its
videos. Nobody in the chat sent these, so they are posted as storyengine's
own lines, in square brackets and italics, in the game's ten languages. A
recording with words is one post: its sound, with a caption that says it is
being played ("Playing tape 1 of 3") and has its words, quoted. For a
sound without words, which would look like someone's voice message, a
short description takes its place, like "A door opens"
(`internal/nodechat/sounds.go`); "A sound" where it has none. All of them
are found by following the events that the story raises through the
scene's own objects; sounds that go round and round are left out. "Go on" at the cameras still posts what the story
had to show at them. More is read from such scenes:

- *Things to send on.* Where a scene waits for the reader to choose from
  the things it lists, the chat offers them as a choice, each named by
  the scene's own text for it. A wrong one is answered as the story has
  it and the choice comes again; after three it can be skipped.
- *Pictures shown in turn.* Where the story switches a scene's pictures on
  one by one, each is posted as a picture message at its step, once. A
  line of theirs that follows a picture by itself is its caption;
  any other line keeps its own message, as does one too long for a
  caption. Of a picture and one laid over it past its edges, the one on
  top is posted. A text laid over a picture is left out.
- *Things to look at in a picture.* A thing the story calls by a
  character's name has the name the story gives them; the names of the
  others are storyengine's own, for the few words it knows
  (`internal/nodechat/spotwords.go`). A picture the scene shows turned is
  posted turned too.
- *Names on the picture.* Each thing to look at has a small circle on the
  posted picture where the scene has the thing, and beside it its name as
  its choice has it, or its number if it has none. The circles and labels
  are storyengine's own, plain and sized to the picture. A picture is
  posted without them if the scene doesn't say where one of its things is,
  if the names don't fit on it, or if no font has all their letters.
  storyengine's own font has Latin and Cyrillic letters; for others, such
  as Korean or Japanese, a font is read from the build as it is played.
- *Photos on pages.* Where a scene ends once the reader comes to the last
  of its pages, the photos on them are posted at once, each once, as the
  fewest galleries the chat takes. The words on the pages, in order, are
  the first one's text.
- *A page behind a link.* A page that only shows things is one line in the
  chat with the words on it, and no picture.

<a id="cameras-in-one-post"></a>**Cameras in one post.** Where a post's
video can be swapped (Telegram, with a signalbot that offers it), the
cameras are one post: the video of the one shown, the cameras' numbers
under it with that one highlighted, then "◀ Back", "Next ▶" and "Go on".
A press, a typed number, "next" or "back" changes the video in that post.
The camera the story waits for posts what the story shows there once, as
anywhere else, and the cameras then come again in a new post below it. A
video that isn't there, or is too large, is said to be so, and the buttons
still work. /story posts them again, at the camera last shown.

A question the game asks about its own shop or hearts is answered as for
a player who has bought nothing; an answer the game gives by itself when
none comes in time is not given, as the chat waits.

**Timing.** A message comes its reading and typing time after the one
before it, by the game's own speeds and its character's, at the middle
of a range the game picks at random from.

`storyengine check` counts each kind of node, chat and puzzle, what was
left out, the videos in the package, in the `media` folder and in
neither, and the voice messages, with how many of those can't be read.
It shows none of the game's text.

### Downloaded videos

The videos an app downloads for later chapters are downloaded by the
engine too, unless they are there already or `STORY_MEDIA` is `off`. The
servers, paths and sizes are read from the game's own files. Nothing
about the bot or its users is sent.

- **When:** a chapter's own zip, once a play reaches the chapter. The
  story waits: a line says so, with the size of the download. Once it is
  done the chat is told, and the story continues. The reader can skip the
  videos at any time.
- **If it fails**, or less than 500 MB is free on the disk of
  `STORY_STATE_DIR`, the story asks whether to retry or skip the
  videos, and the log says why. Skipping holds for the rest of that play;
  videos that are there later are posted all the same.
- **Where:** in `media` in `STORY_STATE_DIR`, a folder for each package.
  The zips are not unpacked. One is downloaded at a time, for all chats,
  and one cut off goes on from where it was, after a restart too.
- **How long:** a zip is removed once none of its videos was posted for 30
  days and no play is at its chapter, or at another with one of its
  videos. This is checked daily, and also for packages since removed,
  renamed or moved. It is downloaded again if it is needed. Files you
  put there yourself, or in the `media` folder beside the package, are
  never removed.
- Only with a bot that takes videos, for games made with IL2CPP, and
  never in fast mode, `check` or `playthrough`.

## Compiled ink packages

Some chat games are written in [ink](https://www.inklestudios.com/ink/)
and ship its compiled JSON in their Android package. The engine plays
such a story as it is interpreted, line by line, with no Twee made from
it: an ink runtime of its own reads the compiled parts, and a chat host
turns what they print into posts. Endings, checkpoints, rewinds, past
choices, fast mode and `kept:` work as for any story. Nothing about one
game is in the code: who speaks, which lines are directions to the app
rather than text, the story's day counter and the map are each found by
their shape in the package's own files, and a rule that finds nothing,
or more than one answer, makes nothing.

- **What is read:** the package is found as any game package is (Game
  packages, above). Each `.json` file up to four folders down in
  `assets/` that no other reader reads is sniffed: only its first 64
  bytes are read. One that starts, after a byte order mark and spaces,
  with `{` and the key `"inkVersion"` is an ink part. Only a package
  with a part reads its other such files, whole: a flat object of at
  least 50 strings, in a language by its name, is a strings table, and
  the rest can hold a map (below). So a package with no ink reads no
  more than the sniffs. A file's language is the code after the last
  `-`, `_` or `.` of its name: `talk-en.json`, `strings_fr.json`.
- **Stories:** a story for each language that has both parts and a
  strings table, its id the folder's or package's, `_` and the
  language, its title the app's name in that language where the
  manifest has one. Parts in no language, or in a language with no
  table, are left out, and check says so.
- **What plays:** the part of ink such stories use: text, choices,
  diverts, conditions, variables, visit counts, random numbers and
  shuffles. A part that can't be read, or that uses functions, tunnels,
  threads, turn counts, lists, tags or rounding, leaves its story out,
  and check says why, naming each kind it met. A play is saved as its
  choices and replayed from them, so the story must play the same each
  time: its random numbers follow one fixed seed, and two plays with the
  same choices get the same ones.
- **Parts:** a story's parts play one after another: first those with
  no choice, by name (introductions), then the others, by name. A part
  that reaches `done` goes on into the next, its globals carried over
  by name; the last part's `done` is an ending, as `end` is anywhere.
  Every `end` has an ending id made from the text around it, so the
  endings found keep counting when the package is updated.
- **A missing link:** a choice whose branch just stops, with nowhere to
  go on to, would end the play on an error. If the same choice goes on
  in the package's other languages, it is given their link. The knot
  must have the same choices there, leading to the same places, the
  other languages must agree on the link, and the knot it leads to must
  be in this language too. Nothing else is changed, saves carry on, and
  check says how many choices were mended and how many are left.

### Who speaks

The story's lines are read once, as written, for a speaker
convention: a line that starts with a capitalised word and `=`, as in
`Alice = Hi Bob!`. If at least half of its lines start so, with two or
three words each starting at least 1% of them, the most frequent is
the texter, the one the chat is with, and **every other line is the
reader's own**: one with another word or with none, the word and `=`
cut off. The texter's lines are posted with the texter's name as the
story writes it (`**Alice:** Hi Bob!`), and the reader's as their own
replies are, "**You**: On my way.", with no "typing…". Two words starting
the same number of lines, or no convention, make every line narration,
and check says so.

### Directions to the app

A line that is a word of three or more capitals and an argument, as
`PAUSE 10m DOZING`, can be a direction to the app rather than text. A
word is one only if it starts at least 5 lines and at least 95% of
them fit one of the shapes below, tried in order. Where a word stands
is learned too: on its own, after a speaker's `=`, or as a choice's
text; a use of it anywhere that holds under 5% of its uses, or one
that doesn't fit its shape, is posted as text and counted.

| Shape of the argument | What it is | What the chat gets |
|---|---|---|
| a length, `10m`, `30s`, `2h`, perhaps with a word in capitals after it, `10m DOZING` | a wait, with a status if it has the word | below |
| a time, `7:05` | the story clock set | nothing |
| one name, 90% of uses naming a picture of the package | a picture | the picture |
| one name, 90% of uses naming an `.mp3` of the package | a voice message | the clip |
| a whole number, 95% of uses after the texter's `=` | the texter typing | nothing: the bot's own typing and pace stand in |
| numbers or words in capitals | a music cue | nothing, counted |

The words themselves are the story's own, `PAUSE` or `HOLD` alike: a
story whose words differ but whose shapes are the same plays the same.
Lines are cleaned first: spaces and line breaks trimmed, tabs made
spaces, NULs dropped; an empty line is skipped.

### Waits, status and busy lines

- **A wait** takes its own length in the chat, scaled by
  `STORY_SPEED` and fast mode as any delay is.
- **A wait with a status**, as `PAUSE 10m DOZING`, is a delay that
  ends the turn. If the status is new, the delay posts a busy line
  last, in italics within square brackets, "_[Alice is dozing]_";
  the same status again posts nothing. The texter's next line ends the
  status, as coming back online, and posts nothing.
- **The busy text** comes from the story's strings table: the group of
  keys that has, after one prefix, a key for each status word in lower
  case (`presence-dozing`, `presence-errand`). If exactly one other key
  of the group has a text that ends in a space or `:`
  (`presence-shift`, "Alice is "), the line is that text and then the
  status's own in lower case ("Dozing" makes "Alice is dozing"); else
  it is the status's text alone. With no table, no such group or more
  than one, or a text with a line break in it, the wait posts no line,
  and check counts those.
- **A wait with no status** is a pause before the next line the chat
  posts, as `<<beat>>` is, up to an hour; a longer one, or one with no
  line after it before a question or an ending, is a delay, with no
  busy line (`busy: own only`, Passages, above). A wait of 0 does
  nothing, and waits before a choice's reply move only the story clock.
- Every line of the bot's own about the story, its busy line, "_[The
  story is loading.]_" while a story is still being prepared, the first
  time it is played since a start, "_[The story was updated, so it goes
  on from Day 3.]_", "_[That checkpoint is gone; restarted from the
  start.]_" and
  "_[command unlocked: /story map]_",
  is posted the same way, in italics within square brackets. Busy lines
  a Twee story writes (`StoryBusy`) are posted as written.

### The story clock and days

A story can count days by its own clock, the time of day its waits and
clock lines make, as the app did. The engine keeps that clock apart from
the chat's real time:

- **The clock** starts at midnight of day 0, or, where the app's code
  gives a start (below), at that time of day, and runs on through the
  parts that have waits or clock lines; a part with neither leaves it
  alone, and its lines count toward no day. A clock line `h:m` sets it to that time
  of its day, or of the next day if that is earlier. A wait moves it
  on by its length; a wait over five minutes moves it k times as far.
- **Reading time:** the text the chat posts moves the clock on too, a
  minute for every 500 characters, as the app did. Each posting line
  but a typing line adds its length to a count, after the new-day rule
  below has looked at it, so the line itself is on the clock as it was;
  each time the count is over 500, 500 come off it and the clock gains
  a minute, so the rest carries on to the next line (500 characters
  move nothing, 501 a minute). A line counts after its speaker prefix
  (the prefix ends one space after its `=`), a picture or voice line
  with its head and name; the first line after a choice counts whole.
  Characters are counted as the app's strings count them, in UTF-16
  units: an emoji outside the Basic Multilingual Plane counts two. The
  app trims only spaces and line breaks from a line's ends and turns
  tabs into spaces, so a tab or another space character there counts.
  Waits, clock lines and cues count nothing, and neither do parts with
  no clock.
- **k** is 3 for a story with clock lines: a fixed number, measured
  from a game's own clock lines (`GAMES.md`). A story with waits but no
  clock lines keeps its waits at their face value, k of 1. The five
  minutes and the reading time are fixed numbers too: the app's rules,
  which no story's content gives away.
- **A new day** starts at the first line the chat posts on a date of
  the clock later than any seen before: message, picture, voice or
  typing line alike.
- **The day counter:** a global the story reads, never sets, declares
  0, and compares or counts with, in a story with a clock, is its day
  counter, if exactly one is so. The engine adds 1 to it as each day
  starts, just after that day's first line, so that line sees the old
  value and the next the new one. A story with none, or more than one,
  has no counter, and check says why.
- **Floors:** a global declared 0 or more, that the story sets,
  compares only with numbers of 0 or more, prints, and takes numbers
  off, is an amount that never goes below 0: the engine sets it back to
  0 when it does, after each line. Other globals are left as they are.

### Day N checkpoints

In a story with days, the start is the checkpoint "Day 1", and each day
after it one of its own, "Day 2", "Day 3", reached where that day's
first line is posted. A turn that reaches a new day partway is cut
there, so the checkpoint starts its day. Where every choice of a
question starts the new day with its reply, as when no wait or clock
line comes between a choice and its reply, the checkpoint is the
question itself, so rewinding to it asks again; else it is just after
the choice. A rewind to a day plays its counter's step again, so the
story sees the right day.

Checkpoints are reached and kept from the start, but, as for every
story, `/story rewind` and the ending's ⏪ buttons offer them only once
the story has reached an ending (Rewinding, docs/DETAILS.md).

### Dates and the app's own screens

What the app shows between the story's parts and days is posted as the
app's own lines, in italics and with no name, each after a pause of 7
seconds, at the story's speed:

- **Dates:** each part, and each new day, opens with its date and time
  in square brackets, "_[June 14, 2031, 8:40 AM]_", and a later day
  without the year, "_[June 15, 12:20 AM]_". On a "Day N" checkpoint it
  comes first, before the question where the checkpoint is one. The
  time is the story clock's. The months are the strings table's keys
  `…month…01` to `…12`, and the order of day, month and year is the
  language's.
- **Where the dates are from:** only the app's code has them. It is a
  .NET for Android app, whose assemblies are in a store,
  `lib/ABI/libassemblies.ABI.blob.so`, in the main APK or a split for a
  processor. In those that name ink's runtime, a date is six numbers in
  a row, a real year, month, day, hour, minute and second, given to a
  constructor. If there is one for each part, they are the parts'
  starts, in order. Otherwise, or with no month names, a new day after
  the first is posted as "_[Day 2, 00:20]_".
- **Screens,** if the package has a title screen in the story's
  language, one texture `…title…_LANG`: before the first part, the
  notice, the texture `…disclaimer…_LANG`; before the second, the first
  line of the table's `credits`; before the last, the table's
  `intro-distribution` with the name of the one logo, `Logo_NAME`, that
  `credits` doesn't name, the rest of `credits`, and the title with its
  picture, drawn over the one square texture beside it that is a full
  screen's. A screen whose files are missing, or ambiguous, is left out.
  The words of a screen that is a picture are posted as that picture.

### Pictures and voice messages

- **Pictures** are the package's XNB textures, found by the name a
  picture line gives, case aside and a trailing `@…` cut off: the one
  texture of that name, from the folder that holds the most of the
  story's pictures; else, for `a-b`, the textures `a` and `b` in two
  folders, drawn as one, the top layer over the bottom one scaled to
  cover it; else the one `name_X` texture, a letter after the `_`,
  where no plain `name` exists. Several such textures and no plain one,
  or none at all, leave the line out, and check counts it. A texture is
  cropped to its pixels that aren't see-through, drawn on black and
  sent as a JPEG of at most 2 MB, read a few lines ahead of its line
  while other chats go on. The texter's picture is posted with the
  texter's name; the reader's, and a picture chosen as a reply, with
  "**You**:". A choice that is a picture is the button "📷", numbered
  when several show.
- **Voice messages** are the package's `.mp3` files, by the name a
  voice line gives: the one in the folder named after the story's
  language, else in `en`, else the one of that name. One from another
  language's folder is counted. Each is posted as a voice message of
  the texter's, on its own, never with a question's buttons: signalbot
  sends it as a voice message on Telegram, Signal and Discord. A clip
  over 2 MB, or no MP3, is not posted, and the log says so. The next
  line waits as long as the clip plays, up to a
  minute, at the story's speed.
- **Choices** are the ink's choices, as buttons, each with the reply it
  posts: the first message after it, said once as the reader's. A
  choice picked by typing its text, or words the model matches to it,
  posts none if the reply is only that text: the reader's message
  stands for it. A reply that says anything else is posted, as is any
  picked by a letter, a number or `/pick`.

### The journey map

A package can hold a map of the story's journey: a JSON file with
tables of points (each an integer id and `[tile, x, y]`) and one table
of paths between two of them (`"3-7"`), each drawn by a picture of its
name or made of other paths; a set of square map tiles numbered from 0;
the folder of path pictures; a global the story sets, to ten or more
point ids and never reads, that moves the reader on it; and perhaps a
strings-table key family naming the points, `place-3`. Each is found by
its shape: at least 90% of the paths' ends ids of one table, the tiles'
grid the width whose edges continue each other clearly better than any
other's, the path folder the one with pictures for at least 90% of the
paths. A package where any is missing, or ambiguous, has no map, and
check says why, by counts.

- **Posts:** the first move posts "_[command unlocked: /story map]_",
  then the map is posted after each move, captioned with what the
  strings table calls the point reached, and in full, every place reached, before the
  ending. `/story map` posts it at any time once the reader has moved,
  as for a map of an app's screen (Maps, docs/DETAILS.md).
- **Drawing:** the tiles around the journey, with the paths taken
  drawn over them in one dark colour, a dot at each place reached and a
  ring at the current one, the engine's own style; the positions and
  the tiles are the package's. A path with no picture is not drawn.
  Rewinds and past choices show the map as it was there.

### What is left out

- Music: its cues post nothing; check counts them.
- Subtitles for voice messages that only the app's code holds: the
  clips are posted without them, and check counts the clips taken from
  another language's folder.
- The app's picture effects, its scale, blur and tilt, and its fades:
  pictures are posted as they are.
- The app's own timing of bubbles, pictures and typing: the bot's pace
  stands in.

`storyengine check` says what it can't play: a part that can't run, no
ending, and, for a check alone, which plays a sample of 30 random
plays, those that end in an error, run out or stick; with none of
these it prints `ok, interpreted, N endings`. `storyengine check -v`
counts what it learned: whether the parts' dates were found, the app's
own screens, the speakers' lines, each direction's uses, the status words and where the busy text
came from, the pictures and clips found and left out, the questions
where a day might not be stable, the day counter, the floors, k and the
map, and the sample's days, floors and endings on a voice message.
Neither shows any of the story's text.

## Chat games whose story is their code

A Unity chat game whose story is its own C# code (recognised as in
Stories in Unity builds with Fungus, above) is played by running that
code: the chapters' own coroutines, as compiled, on a virtual clock,
with nothing of the story turned into Twee. Only the chapters, their
base class, the class of saved values and the pauses they build run as
compiled; any other method of the game's is a stub, and the calls into
Unity and .NET the chapters make are a fixed table. A call outside it
fails the run, and check says so. Everything is found by the shape of
the code, never by the names the game gives its classes, fields or
methods.

- **Chapters:** the chapters the game's loader plays, one after
  another, each a checkpoint titled as the game's code titles it (a
  year each, read at play time). A play's state is its chapter, the
  saved values as the chapter started and the answers given in it:
  each step plays the chapter again from its start with them, which
  takes a few milliseconds.
- **Saved values:** the game's PlayerPrefs are global, as in the game:
  kept across plays (`kept:`), so a chapter played again sees what
  later chapters set.
- **Before a chapter:** the player is asked, as the game asks on its
  own screens, for what its code saves: before the first, their name
  and the name the chat shows their lines by, each cut to as many
  characters as the game's input fields take (the character limit its
  scenes' NGUI input fields hold, read when it is played; no limit,
  with a note from check, where none is found or they differ); before
  each chapter that has icons, the icon their lines show, picked from
  that chapter's pictures, cut from the game's NGUI atlas, or kept as
  it is. Icons the game hides are left out. Signalbot's `names` and
  `handles` add-on permissions let the chat network's names help, each
  without the other. With `names`, the name is still asked, the first
  word of the player's display name there offered as its answer (a
  button, or, with no buttons, a one-choice text menu whose letter `a`
  takes it; anything else typed is the answer), as the story's lines
  say the name and a full name could say more than the player wants.
  With `handles`, the screen name is their username there; without
  one, it is that first word; it is asked only where neither is known.
  Each is cleaned and cut as a typed answer is, a username keeping its
  underscores but at its ends, where a pair would read as Markdown's
  italics around the bold name a line is posted by. Without a display
  name (no `names`, or none known) the name is asked with nothing
  offered. The log says once, in one line, which permission would have
  given what was missing: `names` for the name, `handles` for the
  screen name. A play saved at
  either name question asks it again when resumed, offering the answer
  the chat's names then give.
- **Lines:** the partner's lines, each after the wait the code gives
  it, with "typing…" where the code shows it; the game's notes
  (sign-ins, aways, a decision's caption, a reminder that a choice is
  remembered) as the app's own lines, in italics, their text read from
  the game's scenes. An empty partner line is skipped.
- **Names:** the partner's lines start with their name in bold, with a
  Telegram reply keyboard too, as the bot posts both sides' lines. A
  sign-in or away note starts with the name of who it is about. The
  partner's name is the text constant that both the code that sets up a
  line on the screen and the chapters load; if there isn't exactly one,
  the lines have no name and check says so.
- **The player's replies:** typed as the code types them, `<` a
  backspace and `~` send. Each run of backspaces ends a draft, posted
  with a bold `Draft:` and then edited in place: words erased are
  struck through, with the words typed in their place right after them;
  a draft erased whole, or cut into its first word, is struck through
  and left behind, and the next starts a message of its own; a one-word
  draft cut back but not emptied stays one message. The sent line is
  the last edit, with the player's bold name. Each state is shown for
  4 s, "typing…" on throughout, then the usual pace. A chat that can't edit the bot's
  posts or show struck-through text can't play such a story, and the
  reader is told why (README, Quick start).
- **Choices:** labelled as the code labels them, at play time.
- **Endings:** the last chapter's end, and where the last chapter has
  the player go away.

Left out: the side buddies, the clock, achievements, the game's own
profiles and hints; a note whose text can't be read as text, and the
icon picker where the pictures can't be read, each counted by check.

`storyengine check -v` counts the chapters, of the chapter classes in
the code, and, over its sample of 30 random plays, the endings reached,
the chapters, choices, drafts, drafts left behind, icons picked and
inputs given. Neither shows any of the story's text.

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
  that has a pause, a malformed `<<textinput>>` or one in
  `<<silently>>`, a `<<countdown>>` that isn't a number of
  milliseconds up to an hour, a `<<beat>>` that isn't a delay of a
  second to an hour, and a `<<typing>>` that isn't one or two of 0
  seconds to an hour;
- with joined choices, what follows a passage's first line with a link;
- a story with no ending;
- for a folder story, what it skipped, and what it made from its
  strings file (above), or derived from its game package, with `-v`
  how;
- for a package with a fix file (above), with `-v` a line for each
  language, `fixes cn: 3 applied, 1 skipped (0 changed source, 1 unknown
  id, 0 code mismatch, 0 other)`, and without it the same line only if
  fixes were skipped; a fix file that can't be read is a warning, and
  the story is read without it. It prints no text of the fixes.

The bot also checks each story file when it starts, and writes how many
problems it has to `storyengine.log`. Folders and packages are only
read when it starts, not checked: checking every language of a game
costs more than reading it, so the log says to run `storyengine check`
for their problems.
