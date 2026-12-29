# Twee games

One of the kinds of [game the player opens](README.md).

- The story plays as storyengine plays it in a chat bot: lines, `<<choice>>` and
  plain links (two or more make a choice), `[[delay 1h30m|…]]` waits,
  `[[either(A, B)]]` (one of them at random), `<<set>>`, `<<if>>` (one
  left open ends with its passage), `<<silently>>`, `<<countdown 3000>>`,
  `visited()`, `either()`, `random(1, 6)` (a whole number from one to
  the other),
  `null` (read as 0), `StoryInit`, `StoryCheckpoints` (rewind points)
  and `StoryEndings`. Lines wholly in `[brackets]` are shown as system
  lines in the middle.
- As the apps that read Twee have them: a word an expression doesn't
  know is its own text (`<<set $place to garden>>`); in a set, `==`
  assigns and a name without its `$` is the variable
  (`<<set count = 2>>`); a variable never set prints as nothing
  (`<<print $name>>`), though it still counts as 0.
- Text that is wholly a number, a typed `10` say, is compared with a
  number as one (`$age gt 9`), as in Twine; two texts are compared as
  text, and `+` with a text on either side joins them.
- `<<display Name>>` (the name quoted or not) shows passage Name in its
  place, as if written there, up to 8 deep; one naming no passage shows
  nothing.
- `<<d alice>>…<<endd>>` makes its whole line alice's (that line only);
  a speaker `StorySpeakers` names is shown as a tag's speaker is, any
  other plain. `StorySettings`' `default speaker: alice` gives every
  other line with no speaker that one, unless it is wholly in brackets.
- `<<textinput $name "[[Done|Next]]">>` asks for a typed answer: the text
  before it on its line asks (shown over the answer field), the text
  after it ends the reply. The answer, cleaned (one line, no markup
  characters, at most 40 characters; an empty one is asked again), is
  kept in `$name`, shown as the reader's reply (the asking text, the
  answer, then the text after or a full stop), and the story goes on to
  Next. One in `<<silently>>`, or of a variable `StorySettings`'
  `never ask: $name, $age` lists, is left out, as if declined.
- A pause, a delay link with no passage after it (`^` and a busy line
  allowed), outside any `<<if>>` and `<<silently>>`, splits its passage
  there: what follows it plays after the wait.
- A passage header written `:: [[Name` is read as `:: Name`; one with no
  name is left out with its text. A link written `[[Go|[[Name]]` goes to
  Name.
- A link with no text, `[[|Bob_waits]]`, shows its passage's name, an
  underscore as a space.
- A `^` in a link's text splits it: the button shows the part before,
  and once picked the reply shows the part after, `[[Yes^Yes, I'll
  go.|Next]]`. In a delay, the part after is the busy line, shown in
  brackets as a line of the story: `[[delay 1h30m^Bob is away|Next]]`.
- Tags: `<br>` breaks the line, `<i>` (or `<em>`) the passage closes is
  italics, and any other tag it closes is bold. Such a tag, other than
  an HTML one, names the line's speaker, `<alice>…</alice>`: the line is
  shown all bold, in the speaker's colour ([App code](app-code.md)). A speaker's
  tag opened in a line names that line's speaker over one left open
  from the lines before; closing it goes back to the earlier one, if
  still open. Tags in a link's text and its `^` reply are shown the same
  way, never as written.
- A `[[` with no `]]` on its line, a link broken by a typo, is left out
  with the text after it on that line (a macro after it still runs);
  with a doubled opener, `[[[[Go|A]]`, the link starts at the last one.
- End markers: a line that is only the words game over (written as one
  word, or joined by an underscore), or as Korean writes them, case,
  tags, bold, italics and the spaces between words aside, as the apps'
  code has it, or one of the story's `StoryEndMarker`
  lines, is never shown. The story ends at its passage, unless a link
  before it there is taken, which plays on; a link after it is never
  taken.
- The rules in the story's special passages apply: `StorySpeakers` makes only
  the tags it names speakers', each line starting with its speaker's name
  ("Alice: …"); `StorySettings` with `choices: joined` makes only links joined
  by `|` on one line a choice, any other link going straight on, the first one
  taken winning; the passage then plays only up to the end of its first line
  with a link outside any `<<if>>`. Where the app's code has its own rule for
  these two, speakers and joined choices ([App code](app-code.md)), the app's is
  used. The story's other special passages apply as usual: `StoryEndings` (a
  passage named there ends the story, its links not taken) and
  `StoryCheckpoints`.
- Speeds, for an app's Twee (its pace or speakers read from its code, [App
  code](app-code.md)): as the app. The app adds, after each line, a time worked
  from that line's length (UTF-16 units) to the time it posts the next at, of
  one of two forms its code tells apart (*Pace*, in [App code](app-code.md)): 1
  s + 4 s per 120 characters, 1.5 s after a pick and none at the start; or 2 s +
  4 s per 120 characters, 2.5 s after a pick and 1 s at the start. The
  per-character part is three times that in Japanese where the code tests for
  it. A delay starts when the app has reached its time (its busy line posted
  then) and the line after it comes as it ends; a choice's row comes 1 s + 1 s
  per whole 30 characters of the line before. In the second form `<<slow>>` and
  `<<fast>>` make the time after their line three times or a third as long. Fast
  is 1 s a line and 3 s a delay; the second form also has Superfast, 0.1 s each.
  The story's `pace:` changes nothing here: the app's own pace wins. The typing
  row shows for a line due within 15 s, as the app's spinner.
- Speeds, for a Twee story with no app: Normal waits as in a chat bot, so an
  author sees the same timing in both: a line comes once the line before it is
  read, its own length aside, at `StorySettings`' `pace:` if it gives one, else
  2 s + 1/30 s (33.3 ms) a character of the line before (a Chinese or Japanese
  character 100 ms, a Korean syllable two characters' time), with no most, the
  first after a choice 2 s; `<<slow>>` and `<<fast>>` scale it by 3 and 1/3. A
  delay starts once the line before it is read, and the line after it comes as
  it ends; Fast waits a second per minute written (30 seconds at most); Instant
  does not wait. A wait of 30 seconds or more shows the busy line (`StoryBusy`,
  or `StoryBusyLong` for a wait written as an hour or more if there is one; else
  the strings file's "is busy" line, if it has one character's only);
  `StorySettings`' `busy: every delay` shows it at every wait. A question left
  open an hour shows `StoryWaiting` below it, and again at 23 hours. In both,
  `_speaker` is the speaker of the last line before.
- Lists: `<<set $seen to []>>`, `[1, 2]`, `$seen[0]` (nothing when out
  of range), and in a set `$seen.unshift($x)` or `$seen.push($x)` (a new
  list each time). A list prints as `[a, b]`, is true when it has items,
  and equals only a list with the same items. `$name.toLowerCase()` and
  `.toUpperCase()` work on text.
- `previous()` is the passage played before the current one (the parts
  of a passage split at a pause count as that passage); it is kept with
  the progress and its rewind points.
- A word opened with a typographic quote mark is read, as the apps read
  it, up to the next space, `>` or `)`, quote marks and all, as text.
  An `either(…)` the reader can't parse as an expression picks one of
  its items split at commas (plain quotes taken off, empty items at its
  end left out).
- An expression the player can't read never stops the story: a `<<set>>`
  with one is skipped, an `<<if>>` or `<<elseif>>` is false, and a
  `<<print>>` shows nothing. Each is noted once as a warning in the
  browser's console.
- `<<slow>>` and `<<fast>>`, each on a line of its own, until
  `<<endslow>>` or `<<endfast>>`: the lines between take three times, or
  a third of, their own time (the gap before each line, not the waits
  written in links). At Fast and Instant they change nothing.
- Music: these games have no `music_start`. The app's music table, if its code
  has one, picks the track ([App code](app-code.md)); else the largest music
  track loops from the start. The music setting and pausing rules are [the
  same](README.md#music).
- Tap a past reply to choose again; the story is replayed to that point
  with the same random draws. A language change replays the choices made
  in the new language's story.
- An ending offers the rewind points reached, and a restart.
