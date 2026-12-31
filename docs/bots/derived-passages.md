# What is worked out from a package

A Twee story in a [game's package](game-packages.md) says nothing of its busy
lines, speakers or checkpoints: the app has them. This page is how storyengine finds
them. All the bot pages are in the [index](README.md).

`storyengine check -vv PACKAGE` says what was derived, and how.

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
  these; the rules of one app are built in for its encrypted copy
  (`lostrules.go`). An app written in Swift numbers its strings file's
  ids, and its code is followed from the number to the id. `StorySpeakers` are the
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
  own `<<img NAME>>` ([Text](twee.md#text)) shows a picture too.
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
too ([Maps](pictures-and-maps.md#maps)).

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

In an iPhone package the header is found, in an app written in Objective-C, by
running its code with the limits above, not by its shapes: the screen's
`viewDidLoad`; then the method that reads the save's `story` object, given each
value of a variable from -64 to 256; then the method that takes the story's
entries, given one of each type, numbered as in an Android app. The number's
label is the one showing a level multiplied by a constant, with another added,
over a range from 0 or more, independent of the level before; the second
variable is the one that, at 1, has it show one number whatever the first is;
and the flag is the label whose text in capitals some types change and others
change back, though not every type. The two titles are the other labels given
texts in capitals, the number's first. Any other shape makes no header. Three
details are simplified: an app can keep its previous level on screen when the
variable leaves its range, where storyengine shows the range's nearest; a number
it varies a little at random as it is shown keeps still; and the fixed number is
shown whenever the second variable is 1, also where an app does so only once.
