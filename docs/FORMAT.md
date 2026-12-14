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
  `{…}` is ignored.
- **Where it starts:** the story starts at `Start`, or the first passage
  if there's no `Start`.
- **Title:** `StoryTitle`'s text is the story's title; if there are two,
  the first. Without one, the file's name is used.
- **`StoryInit`:** runs once before `Start`, for setting variables; its
  links are not followed.
- **`StoryBusy`:** posted as each `[[delay …]]` of 30 seconds or more
  starts, such as `[Bob is busy]`, in italics; a shorter delay is
  silent. It may use `$variables` and `<<if>>`, so it can change as the
  story goes, such as for another character; a `<<set>>` in it changes
  nothing. Empty, or without one, `[user is away]` is posted.
- **`StoryWaiting`:** posted to remind the reader of a question left
  unanswered, an hour after it is asked and again a day later, such as
  `[Bob is waiting for you.]`, in italics. Like `StoryBusy`, it may use
  `$variables` and `<<if>>`, and a `<<set>>` in it changes nothing.
  Empty, or without one, `[Waiting for your answer.]` is posted.
- **`StoryCheckpoints`:** where a story can be rewound to, as links whose
  text is the button's label:

  ```
  :: StoryCheckpoints
  [[Start of Day 2|daytwo]]
  [[Start of Day 3|daythree]]
  ```

  `Start` is always one, "Start of Story". Reaching a checkpoint saves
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
- **A name defined twice:** the later passage replaces the earlier, as
  in Tweego. The checker says so.

## Text

Each line of a passage is one message. It's sent after a pause that grows
with its length, the time to read it, or, if the line before it is
longer, the time to read that one.

An HTML-like tag pair, such as `<green>…</green>`, marks text shown
another way: it becomes bold, `**…**`. A line wholly in square
brackets, such as `[signal lost]` but not `[Alice] and [Bob]`, is shown
in italics. `<br>` (or `<br/>`) starts a new line, `<hr>` is dropped,
and a tag that isn't closed in the passage, such as `<Bob>`, is shown
as written.

## Links: what happens next

| Link | What happens |
|---|---|
| `[[Target]]` or `[[text\|Target]]` | goes straight on to Target |
| `[[delay 2h\|Target]]` | waits 2 hours, for real, then goes on |
| `<<choice [[text\|Target]]>>`, two or more | the reader picks one; a `\|` between or after them is ignored |
| two or more plain links | also a choice |
| no link | the story ends here |

- **Delays:** written like `30s`, `15m`, `2h`, `1h30m`, `1.5h` or `1d`,
  from 1 second to 30 days. A link is a delay only if its whole text is
  `delay` and a length: `[[Delay the launch|Target]]` is an ordinary
  link, and `storyengine check` notes it.
- **Link forms:** `[[text->Target]]` and `[[Target<-text]]` work too.
- **Endings:** a passage with no links, or one `StoryEndings` lists, is
  an ending. The story posts "— The End —" (with its name, if it has
  one) and how many of its endings the chat has found.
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
- **`_name`:** a temporary variable, apart from `$name`. It lasts until
  the next passage is entered, and isn't saved. It's not shown in text:
  use `<<print _name>>`.
- **`<<silently>> … <<endsilently>>`:** runs the macros inside and shows
  nothing.
- **`$name` in text:** shows its value. A name never set is shown as
  written.
- **`<<print $v + 1>>`, `<<= $v>>` and `<<$v>>`** show a value, worked
  out like a condition; a variable never set shows 0.
- **Other macros** are ignored.

## Languages

A story in several languages is a file for each, named after its
language: `mystory_en.twee`, `mystory_de.twee`, or `mystory.de.twee`,
the code after the last `_` or `.`, each with the same `StoryTitle`. The
codes are `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`,
`ru`, `uk`, `ja`, `ko` and `zh` (or `cn`). The list shows them as one
story with a flag for its language, and `/story mystory_de` still starts
one. Each has its own add-on file, such as `mystory_de.add.twee`.

## Add-on files

To add to a story without changing its file, put a file beside it with
the same name ending `.add.twee`: `mystory.add.twee` for `mystory.twee`,
`mystory.tw` or `mystory.txt`. Its passages are added to the story when
it loads, and replace any of the same name, such as `StoryEndings`,
`StoryBusy` or `StoryCheckpoints` for a story that has none, or a fixed
passage. A `StoryTitle` in it is the title. It is not a story of its
own, and `storyengine check` checks it with its story.

## Checking a story

```
storyengine check mystory.twee
```

It reports:

- links to passages that don't exist;
- a passage name defined twice;
- passages nothing leads to;
- an `<<if>>` or `<<silently>>` with no end;
- a second `<<else>>`, or an `<<elseif>>` after `<<else>>`, in one
  `<<if>>`, which are never taken;
- a `<<` with no `>>` on its line: a macro must be on one line;
- a passage whose one link leads straight back to it;
- a stray `>>` after a link;
- a link starting `delay` that isn't a delay, and bad conditions;
- variables read but never set;
- a story with no ending.

The bot also checks each story when it starts, and writes how many
problems it has to its log.
