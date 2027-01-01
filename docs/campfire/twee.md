# More of Twee

**English** · [中文](zh/twee.md) · [Français](fr/twee.md) · [Deutsch](de/twee.md) · [Español](es/twee.md) · [日本語](ja/twee.md) · [한국어](ko/twee.md) · [Русский](ru/twee.md)

A chat story is mostly messages and [bracket lines](chat-format.md). Under them is Twee,
the text form of a [Twine](https://twinery.org) story, and most of it works in a chat
story too. A first story needs none of this. All the pages are in the
[index](README.md).

## Passages

- **`:: Name`** starts a passage. Anything after the name in `[tags]` or `{…}` is
  ignored, but for a passage tagged `stylesheet` ([Looks](looks.md#a-style-sheet)).
- **Where it starts:** at the passage Twine marks as the start, else at `Start`, else at
  the first.
- **`StoryTitle`** holds the title. Without one, the file's name is used.
- **`StoryInit`** runs once before the start, for setting variables. Its links are not
  followed.
- **`StorySettings`** has the [settings](chat-format.md#settings), a line each.
- **A name defined twice:** the later passage replaces the earlier, and the check says
  so.
- **A line starting `//`** is a comment, never shown.

## Links

| Link | What happens |
|---|---|
| `[[text\|Target]]` | A choice, a button even when it is the only one |
| `[[Target]]` | A choice when there are others; alone, it goes straight on to Target |
| `[[Yes^Loud and clear, Bob\|Target]]` | The button shows the words before the `^`, and the reader says those after it |
| `[[text->Target]]`, `[[Target<-text]]` | The same as `[[text\|Target]]` |
| `[[delay 1h30m\|Target]]` | Waits that long, for real, then goes on. `[wait 1h30m]` is the simpler way |
| `[[delay 1h30m^Bob is out\|Target]]` | The same, with `[Bob is out]` as the wait's status |
| `[[delay 90s]]` | Waits there, then the passage goes on. Not in an `[if …]` |
| `<<textinput $name "[[OK\|Target]]">>` | The reader types an answer, kept in `$name`; the text before it on its line asks. `[ask name What's your name?]` is the simpler way |
| no link | The story ends here |

- **Lengths** are written like `30s`, `15m`, `2h`, `1h30m`, `1.5h` or `1d`, from
  1 second to 30 days. A link is a delay only if its whole text is `delay` and a
  length.
- **A typed answer** is one line of at most 40 characters, without marks like
  `*`, `_`, `<` and `[`. A third argument is the reply in place of the
  question's words: `<<textinput $pet "[[OK|Named]]" "It is called $pet.">>`. In
  a chat story in the player, an answer can have 60 characters and keeps its
  marks, but square brackets become round ones, and the reply is always the
  reader's own words. The answer of a `<<textinput>>` is always text, as in
  Twine.
- **`never ask: $age, $email`** in `StorySettings` names variables a `<<textinput>>`
  never asks for, like personal data: it is left out, as if declined.

## Special passages for going back and for endings

`StoryCheckpoints` names passages an ending can go back to, as links whose text is the
button's label. `[checkpoint …]` lines do the same:

```
:: StoryCheckpoints
[[Start of Day 2|daytwo]]
```

`StoryEndings` names the passages that end the story, as links whose text, if any, names
the ending. The story ends once such a passage's lines are sent, without following its
links. An `[ending …]` line does the same:

```
:: StoryEndings
[[Rescued|saved]]
[[lost]]
```

## Variables

`[set …]` and `[if …]` are all most stories need
([If](chat-format.md#if-lines-shown-only-sometimes)). These work too, also
within a line:

- **Set:** `<<set $v = 1>>`, `<<set $v to "text">>`, `<<set $v = $v - 1>>`, `+=`, `-=`,
  and several separated by `;`.
- **Conditions:** `<<if $v is 1>> … <<elseif $v gt 2>> … <<else>> … <<endif>>`
  (`<</if>>` works too), on one line or across lines, one inside another.
- **Operators:** `is`, `eq`, `==`, `===` and `=`; `is not`, `isnot`, `neq`, `!=`
  and `!==`; `gt`, `gte`, `lt` and `lte`, also `>`, `>=`, `<` and `<=`; `and`
  and `&&`, `or` and `||`; `not` and `!`; `+`, `-`, `*`, `/`, `%` and brackets.
  `not` binds tighter than the rest: `!$a == 1` is `(!$a) == 1`.
- **Text that is a number** counts as that number when it is compared with one: with a
  typed `10`, `$age gt 9` is true. `+` with a text on either side joins them.
- **Never set:** such a variable is 0 in a condition, and shown as written in text.
- **Shown:** `$name` in a message shows its value, and `<<print $v + 1>>`, `<<= $v>>` or
  `<<$v>>` a value worked out.
- **`_name`** is a variable that lasts until the next passage. Show it with
  `<<print _name>>`.
- **`<<silently>> … <<endsilently>>`** runs what is inside and shows nothing.
- **`visited()`** is how many times the reader has been in this passage in this play,
  this time included, and `visited("Hall")` in another.
- **`either("cat", "dog")`** is one of its values, at random, and **`random(1, 6)`** a
  whole number from the first to the second.
- **`previous()`** names the passage the story came from.
- **Lists:** `[1, "two", $v]` is one, and `$list[0]` its first item.
  `<<set $list.push(4)>>` adds an item last, `<<set $list.unshift(4)>>` first. A list is
  true if it has items.
- **`.toLowerCase()` and `.toUpperCase()`:** a value's text in lower or upper case.
- **`<<display "Name">>`** shows the passage Name there, as if its text were written in
  its place, up to 8 deep.
- Other macros are ignored.

## What a chat story ignores

Bracket lines do this instead: `StorySpeakers`, `default speaker`, `StoryBusy`,
`StoryBusyLong`, `StoryWaiting`, `StoryStatus`, `<<beat>>`, `<<typing>>`, `<<slow>>` and
`<<fast>>`. `<<img>>` and `<<audio>>` aren't for a chat story either: write
`[picture gate.png]` and `[voice steps.mp3]`.
