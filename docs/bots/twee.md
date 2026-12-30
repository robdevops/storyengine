# The Twee format

Stories are Twee: plain text, split into passages. It's the text form of
[Twine](https://twinery.org) 1 and [Tweego](https://www.motoslave.net/tweego/)
stories, so write in Twine and export, or write by hand.

```
:: StoryTitle
The Relay Station

:: Start
Is this channel open?
I'm Mara. I keep the relay station on the ridge running.
<<choice [[Alice here. Is it lit?|Look]]>> | <<choice [[What do you need first?|Plan]]>>

:: Look
<<set $calm = 1>>
Thanks. Deep breath.
[[Plan]]

:: Yard
Heading out now. Back soon.
[[delay 90s|Shed]]

:: Shed
<<if $calm is 1>>Slow and steady.<<else>>My hands are shaking.<<endif>>
It caught! The lights are coming back on.
```

This page is about stories the bot plays a line at a time. A story can also be
[written as a chat](chat-stories.md), with pictures and groups. All the bot pages
are in the [index](README.md).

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
  starts, like `[Bob is busy]`, in italics; a shorter delay is
  silent. It can use `$variables` and `<<if>>`, so it can change as the
  story goes, like for another character, and `_speaker`, the
  speaker of the last line posted (below); a `<<set>>` in it changes
  nothing. Empty, or without one, `[user is away]` is posted.
- **`StoryBusyLong`:** if there is one, posted in place of `StoryBusy`
  at a delay of an hour or more.
- **`StoryWaiting`:** posted to remind the reader of a question left
  unanswered, an hour after it is asked and again a day later, like
  `[Bob is still waiting.]`, in italics. Like `StoryBusy`, it can use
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

  They are rendered as the story ends, so they can use its `$variables`,
  `<<if>>` and `_speaker`, like `StoryWaiting`. One due at night (22:00
  to 08:00, the bot's time) waits till morning, and one past the posting
  window is dropped, never moved ([Long waits](waits-and-restarts.md#long-waits)).
  Playing again, or `/story stop`, ends them. A line that looks like a
  delay but isn't one, or has another link, is left out, and `storyengine
  check` reports it.
- **`StoryStatus`:** a header the story's app shows above it, like
  `BEAT <<print $beat * 5 + 50>>`: posted in brackets, in italics,
  with a question, before it, when its text has changed since it was
  last posted, and before the ending. Like `StoryBusy`, it can use
  `$variables` and `<<if>>`; a `<<set>>` in it changes nothing; its
  lines are joined into one, and empty, it isn't posted.
- **`StoryCheckpoints`:** where a story can be rewound to, as links whose
  text is the button's label:

  ```
  :: StoryCheckpoints
  [[Start of Day 2|daytwo]]
  [[Start of Day 3|daythree]]
  ```

  `Start` is always the first, labelled "Start of Story" unless a link to it
  here gives another label; `[[Start]]` gives none, but `[[Start|Start]]`, its
  text written apart, is labelled "Start". A rewind restores `_speaker` as it
  was on reaching the checkpoint. Reaching a checkpoint saves the variables as
  they are on entering it. An ending offers a rewind to each one reached, with
  those variables; `/story rewind` goes to the last, during a story too once the
  chat has reached an ending of it (as in the apps;
  [Rewinding](how-a-story-plays.md)). A label is shown after "⏪ " on a button,
  so past 30 characters it is cut there; `/story rewind <label>` takes it whole.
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
  of them is shown as `**Alice:** line` too.

  `<<d alice>>…<<endd>>` marks a line as Alice's too: wherever it is on
  the line, the whole line is hers, and it goes on to no other line,
  with or without its `<<endd>>`. An ID `StorySpeakers` doesn't name,
  like `<<d system>>`, is shown plain.
- **`StoryEndMarker`:** words, a line each, that mark an ending where a line of
  a passage is one of them alone, case aside, like `THE END`. The line is never
  posted, and the story ends at its passage, unless a link before it in the
  passage is taken, which goes on as usual; a link after it is not taken, and
  `check` reports it. A marker in a tag, `<alice>THE END</alice>`, is one too. A
  line that is only the words game over, written as one word or joined by an
  underscore (not as two words), or as Korean writes them (with spaces between
  or none), case, bold and italics aside, is a marker in any story, as the apps'
  own engine has it, and so does the web player.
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
  `/story "Title"` can't choose between them. `storyengine check` names
  each, with its count of endings, and doesn't report the passages one
  reaches as unreachable. A link with no title, to a passage that isn't
  there or to a special passage, or to a passage an earlier link names,
  is left out, and check says so, as it does of an extra story with its
  story's title.
- **`StorySettings`:** settings, a line each, `name: value`:
  - `choices: joined` makes only links joined by `|` on one line, like
    `[[Yes|A]] | [[No|B]]`, a choice, as some apps read Twee: any other
    link goes straight on, the first one taken winning, even where
    there are more links after it. As those apps do, a passage is played only
    to the end of its first line with a link outside any `<<if>>`:
    the lines, macros and links after it are not, and `storyengine
    check` reports them.
  - `default speaker: alice` makes a line in no speaker's tag or
    `<<d>>` Alice's, unless it is wholly in square brackets.
  - `player speaker: me` makes the lines of the speaker `me`, by tag
    (`<me>…</me>`, named in `StorySpeakers` or not), `<<d me>>` or `default
    speaker:`, the reader's own: each is posted as a chosen reply is, "You:
    line", with no name and no "typing…" ([Lines](how-a-story-plays.md)).
    `_speaker` is `me` after one. On a reply keyboard, lines of it in a row are
    one key, joined with a period where a line ends in no mark of its own.
  - `kept: $count, $won` names variables the story remembers across
    playthroughs, a comma or space between two ([Variables](#variables)); not in a
    chat story.
  - `never ask: $age, $email` names variables a `<<textinput>>` never
    asks for, like personal data: such a `<<textinput>>` is left
    out, as if declined.
  - `busy: every delay` posts the busy line at every delay, not only
    from 30 seconds; `busy: own only` posts none at a delay, however
    long, but one its link gives itself (`[[delay 1h30m^Bob is out|Shed]]`).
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
    app's own pace ([Lines](how-a-story-plays.md)).
  - `released: 2019-03-07` is when the story came out: `/story` lists
    the stories oldest first, and those with no date after them. The
    date can also be written `7 March 2019`, `March 7, 2019`, with the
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

Each line of a passage is one message. It's sent once the line before it is
read, a pause that grows with that line's length, whatever its own: by the
story's pace (`pace:` in `StorySettings`, below), or the default of 2 seconds
and a thirtieth of a second a character ([Lines](how-a-story-plays.md)).

An HTML-like tag pair, like `<green>…</green>`, marks text shown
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

`<<audio hello.mp3>>` plays a sound clip of the story's game package on its
line, the rest of the line, perhaps none, its caption: the clip is posted as a
voice message, on its own, before any question, and the next line waits as long
as it plays, up to a minute. A clip that is no MP3 or Ogg Vorbis file, or is
over 2 MB, is not posted, its caption posted alone, and the log says so. A story
with no package, or whose package has no sounds, posts each such line as its
text alone, and `storyengine check` counts them.

`<<slow>>` and `<<endslow>>`, each alone on its line, make the lines
between them take three times as long to read, so the line after each
waits three times as long; `<<fast>>` and `<<endfast>>` a third as
long. They change only the pace.

## Links: what happens next

| Link | What happens |
|---|---|
| `[[Target]]` or `[[text\|Target]]` | goes straight on to Target; in a [chat story](chat-stories.md), `[[text\|Target]]` is one button |
| `[[delay 1h30m\|Target]]` | waits that long, for real, then goes on |
| `<<choice [[text\|Target]]>>`, two or more | the reader picks one; a `\|` between or after them is ignored |
| two or more plain links | also a choice, unless `StorySettings` has `choices: joined` |
| `<<textinput $name "[[text\|Target]]">>` | the reader types an answer (below), kept in `$name`, then goes on to Target |
| `<<textinput $name "[[text\|Target]]" "It is $name.">>` | the same, with the reader's reply as given (below) |
| no link | the story ends here |

- **Delays:** written like `30s`, `15m`, `2h`, `1h30m`, `1.5h` or `1d`,
  from 1 second to 30 days. A link is a delay only if its whole text is
  `delay` and a length: `[[Delay the launch|Target]]` is an ordinary
  link, and `storyengine check` notes it.
- **Pauses:** a delay link with no passage, `[[delay 90s]]` or
  `[[delay 90s^Bob is away]]`, outside any `<<if>>` and
  `<<silently>>`, waits there, then the passage goes on: the engine
  splits the passage at it, the rest becoming a passage named after it
  and ` ~1`, ` ~2`…. In an `<<if>>` it is an ordinary link, and
  `storyengine check` reports it. A `<<display>>` of a passage with a
  pause brings the pause along, its link taking over the passage that
  shows it; check warns of it.
- **Typed answers:** `<<textinput $name "[[text|Target]]">>` asks the reader to
  type an answer, the text before it on its line asking it: `My name is
  <<textinput $name "[[OK|Greet]]">>.`. The next message the reader sends is the
  answer: one line, without `*`, `_`, `<`, `>`, `[`, `]` and other marks, at
  most 40 characters. It is kept in `$name`, said as the reader's reply, the
  asking text, the answer and the text after the macro (or `.`): "You: My name
  is Alice.", and the story goes on to Target. A third argument, in double
  quotes, is the reply in place of those, its `$name` the answer and any other
  `$variable` its value: `<<textinput $pet "[[OK|Named]]" "It is called
  $pet.">>` says "You: It is called Rex.". One that isn't in double quotes, or
  has one inside, leaves the macro out, and check reports it. A passage with one
  asks it whatever links it has. `never ask` in `StorySettings` leaves one out,
  as does `<<silently>>` around it, which check notes.
- **Link forms:** `[[text->Target]]` and `[[Target<-text]]` work too.
- **Replies:** in `[[Yes^Loud and clear, Bob|Target]]`, the text after
  `^` is what the player says by the choice, its button showing `Yes`;
  a delay's, `[[delay 1h30m^Bob is out|Target]]`, is its busy line, posted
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
- **Kept variables:** `kept: $count` in `StorySettings` makes `$count`
  remembered across playthroughs, like a game's count of endings: each passage
  entered saves it for the chat, and a restart, a rewind or a past choice starts
  with it as last saved, after `StoryInit`, while every other variable starts
  afresh or rewinds as usual. One unset again is no longer kept.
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
- **Other macros** are ignored, unless one is [derived from a
  package](derived-passages.md).
