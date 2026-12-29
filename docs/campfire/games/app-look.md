# The app's look

For the [games the player opens](README.md) whose story is Twee or waypoints.

A game's package also says how its story screen looks. When the dropped package
has its compiled resources (an `.apk`, or a `.zip` or `.xapk` of it with its
split packages), the player reads them once, as the files are loaded, and draws
the story the app's way. It keeps what it found in `app-code.json`, and the
pictures it uses as `skin~N` files. A Twee game's look is of the first kind
below (a Twee game's package is never read for the second kind); an `engine.js`
game's is used only if it is of the second or third kind ([Other
looks](other-looks.md)). Without such resources, or when the pictures are not
all there (a package without its density split, say), the player's own chat look
is used.

Everything is found by structure and by Android's own names, never by a
game's:

- **Resources.** The resource tables of the package and of its split packages
  (the same package name) are merged; for each resource the entry a phone in
  portrait would use is taken (no tablet, landscape, watch or TV variants; the
  density nearest a phone's, and its pictures sized by their density). Where a
  language has resources of its own, the default ones are taken (the look is
  read once for all languages). Layouts, drawables and the manifest are compiled
  XML, read in the browser; 9-patch pictures are drawn by the stretch areas and
  padding in their `npTc` chunk, each at its box's size in device pixels, so
  that no seams show where its parts meet; the frame too. A box over 16
  megapixels (past a 5K screen) is drawn smaller and stretched to fit. A picture
  that can't be read is left out, and what is left of the look is still used.
- **The story screen** is the layout with a `ListView` that stacks from the
  bottom: its margins and padding place the story. A picture after it covering
  the whole screen (both sizes `match_parent`, stretched by `scaleType` `fitXY`
  or being a 9-patch) is the frame, drawn over the story. A panel after it at
  the bottom whose first part holds an image button is the menu: only that part
  shows, at the bottom in the middle, and it opens the app's panel ([The app's
  settings](app-settings.md)), else the player's menu. Pictures after the list
  with an `onClick` (an `ImageView`, or the only child of a box with one) are
  buttons on the frame, if they are not `gone`, the code defines a method of
  that name taking a `View`, and the code doesn't only ever hide them
  (`setVisibility` on their id, or on the field it was stored in). Each is drawn
  at its view's size, in its box's padding, in the corner its `layout_gravity`
  names, over the frame. One whose method opens a dialog (makes a `Dialog`, or
  inflates a layout) opens [the app's settings](app-settings.md), else the
  player's menu, with the tap sound; one whose method starts an `Activity` of
  the app's own ([Screens a button opens](#screens-a-button-opens)) opens that
  screen; the others are only drawn. Without either, a small menu button sits in
  the top corner.
- **Lights on the frame.** A group after the list made only of plain
  pictures (no `onClick`) is laid out by its `RelativeLayout` rules
  over the whole screen: margins (negative ones too), the parent's
  right or bottom edge, its centre, and `layout_above` / `layout_below`
  another picture (with both, a box spanning the gap, the picture
  centred in it, as `fitCenter`), turned by `rotation`. The code's other
  picture for them (the one it sets on the same ids with
  `setImageDrawable` or `setImageResource`) is shown while a choice of
  two or more waits, the layout's at all other times.
- **The rows** are the layouts the list's adapter inflates (the method
  that inflates the most layouts, or that also loads a font), told
  apart by what they hold: a text view (a line of the story), two or
  more buttons (a choice), a single button (the ending; of two, the one
  whose button looks different when pressed, the other showing a choice
  made; for three such rows, see Lines the code styles itself), an
  animation (the typing row: its frames fitted into its view's box by
  its `scaleType`, then scaled by `scaleX` and `scaleY`). Each is drawn
  with its
  layout's height, margins, padding, gravity, text size and colour, its
  background (a 9-patch drawn by its stretch areas) and, for buttons,
  the pictures of its selector's states, with the pictures beside them
  (`layout_weight`, mirrored by `scaleX`; as on Android, a button's
  padding is inside its share of the row). Pictures stacked above or
  below a row of buttons in its layout (an `ImageView`'s `src`, not
  `gone`) are drawn there as rules, at their view's size (the picture's
  for `wrap_content`), placed by its `scaleType`, and scroll with the
  story; the margins of the part holding the buttons are kept. Lines
  are spaced by the font's ascent and descent, as on Android (no line
  gap). A button's label also has Android's font padding (the font's
  bounding box past its ascent and descent, from its `head` and `hhea`
  tables, unless the layout turns `includeFontPadding` off), and a
  button whose row has no height of its own is at least 48 dp tall
  (Android's, or the layout's `minHeight`) and as tall as its picture.
- **The typing row** shows when the next line is due within the time
  the code compares just before loading the marker string its adapter's
  class tests rows for (15 s without one), whatever comes next. A look
  stored by an older player (before it read corners, lights and this
  limit) keeps the old rule until the package is loaded again.
- **Choices** are a row of their buttons in the story. Once one is picked, the
  row stays, drawn with the selector the code sets after a pick: the chosen
  button selected, the others not. If the app shows only the choice made (a
  single-button row), that is drawn instead. As in these apps, past choices are
  locked until the story first reaches an ending: their buttons still look
  pressed when tapped, but do nothing (a choice made is disabled; a tooltip says
  why). From then on, kept with the progress (through reloads, rewinds, restarts
  and language changes), tapping one plays the tap sound and asks
  `dialog_rewind_time` (`dialog_no`, `dialog_yes`) before going back to it; a
  picture laid over the choice-made row and hidden in its layout (in a
  `FrameLayout` with the button) is shown on it then. Choices missing from the
  loaded files are reported, as without the look.
- **Colours and font.** The adapter's colours are the ones its code makes
  from constants (`Color.rgb`): the one after a check for `[` or `]` for
  lines in brackets (centred), the one after a closing tag for lines
  with that tag, the last for other lines; else the text view's colour.
  A text colour the adapter sets (`setTextColor` of a colour made from
  constants, directly or through a field its class stored it in, or of
  an opaque colour constant) is
  that of the row it inflated last before it: so a choice made can have
  a colour of its own, else it has the story's.
  The font is the one the adapter loads from the package's fonts (its
  bold too, if there is one), the text size the strings file's phone
  font size (a name ending `font_size`), else the layout's. A button's
  text colour that would be hard to read on its picture gives way to
  black or white.
- **Background and splash.** The story's background is the bitmap of a
  layer list the code sets as a background (stretched, tiled or
  centred, as the bitmap says), else a drawable called `background`,
  else the app theme's window background. The launcher's theme's window
  background is the splash, shown on the start screen only.
- **Size.** The look is laid out in dp for a phone 411 dp wide: the
  story is a phone-shaped column as tall as the window (on a narrow
  window, as wide as it), centred, and everything scales with it. New
  rows fade in, as in the app.

## Lines the code styles itself

In some Twee apps the adapter styles each line by its own tests. When
its code has that shape, the player reads it, and these rules apply on
top of the ones above:

- **The tests.** After the adapter tests that a line starts with `[`
  and ends with `]`, the branch it runs for such a line gives the
  bracketed lines' style. Then comes a chain of branches, each opened by
  comparing the line's speaker (case aside) with a constant name, each
  ending at a jump. A branch gives that speaker's text colour (a
  `Color.parseColor` of a constant, set with `setTextColor`), its font
  (`setTypeface` of a field the adapter's class fills, in its
  constructor, with `Typeface.createFromAsset` of a font in the
  package), its gravity (`setGravity`) and its margins (a `setMargins`
  call with constant arguments, in device pixels, laid out here at 3.5
  device pixels per dp, the phone the look is drawn for). The branch
  after the chain gives every other speaker's style. What the code sets
  before the tests (font, margins, gravity) holds where a branch sets
  nothing. No speaker's name is shown, and nothing is made bold.
- **Runs.** A line is the last of its speaker's run unless the next row
  is a line of the same speaker (rows that show nothing aside; the
  typing row counts as another row). A branch's picture and margin set
  only under a test are those of the run's last line; the other lines
  get the picture the chain loads with no test, and that margin as 0.
  A line is redrawn when the next one arrives. A line's speaker here is
  the one the story names for it; a line with none, a bracketed one
  too, is in the run of the story's default speaker (`StorySettings`),
  as the app's code gives every line its default speaker unless one is
  named.
- **Text as Android lays it out.** Each font the code sets on lines is
  spaced by its ascent and descent (`hhea`) alone, each rounded to whole
  pixels of that phone at the text size; and on lines and the rows'
  buttons, each character's advance (`hmtx`, through `cmap`) is rounded
  to whole pixels the same way, the difference over a text spread as
  letter spacing, so lines fill and break about as in the app.
- **The picture behind a line** is the one the branch sets on the
  `ImageView` aligned to the text view's top and bottom (a 9-patch drawn
  over the whole text view, padding included); a branch that sets an
  Android colour (transparent) has none.
- **The rows.** The rows also include the layouts the adapter loads as
  constants. A single button with a picture aligned to its top and
  bottom in the same `RelativeLayout` has that picture as its own (and
  its gravity), never a rail. The row asking for a typed answer is the
  layout inflated just before the code loads a pattern containing
  `<<textinput`: it shows the text that asks, then the last string the
  code loads after the pattern (the one before that when nothing asks).
  A tap on it asks for the answer, without a sound. Of the other
  single-button rows, the ending's is the one whose button has its own
  `android:background`, not a picture aligned behind it; the other is
  the choice made, shown as soon as the choice is made, with no fade or
  sound. A row whose layout the code loads as a constant just before it
  inflates the lines' layout (one inflated through the same register)
  takes the colour the code sets after the speakers' chain, before the
  next layout is inflated; other rows keep their layout's colour unless
  the code sets one after inflating them.
- **The choices.** A box aligned to the buttons' box by `layout_alignTop`
  and `layout_alignBottom` holds pictures drawn behind the buttons: each
  takes its weight's share of the width, from the box's top margin down
  to the bottom, stretched as a 9-patch. The buttons' box keeps its
  margins, and each button its own margins and padding. The text colour
  is the one the code sets with `Color.parseColor` after inflating the
  row.
- **A choice tapped.** When one of the adapter's own listener classes
  fades a view out (`ViewPropertyAnimator.alpha(0)`) for a time it sets
  (a constant, or a field the class sets to one constant or another: the
  longest, the shortest at the fastest speed), a tap plays only the raw
  sound that listener loads, the choices fade out for that time, and
  then the choice is made. At the fastest speed, as the app's fast mode,
  new rows also come with no fade-in and no sound. Rows fade in, and the
  choices out, on an ease-in-out curve, as Android's default one.
- **Stacking.** If the app's own code (the adapter's package) calls
  `setStackFromBottom(false)`, rows stack from the list's top while
  there are fewer than fit; once they overflow, the newest stays in
  view.
- **Buttons on the frame** that the code hides (`gone`) and shows again
  by a test just after loading a constant string, one naming a passage
  of the story, are hidden until the story has played that passage.

## Screens a button opens

A button on the frame whose method makes an `Intent` naming a class
(`const-class` passed to `Intent(Context, Class)`) and then starts it
opens that screen, when the class is an `<activity>` the manifest
declares and its `onCreate` calls `setContentView` with a constant
layout. Only the class the button's own method names counts: one the
screen itself starts (an app's way back to its start screen when its
data isn't loaded) does not. The button is a real button, labelled by
its `contentDescription`, and keeps its hiding until a passage.

- **What is kept, at load.** The screen's layout (the phone one, as for
  the rest of the look) as a tree of views, and its class's code,
  decoded. Its pictures: those of its image views, the drawables its
  code names by id, and, when its code looks pictures up by name
  (`Resources.getIdentifier`), the drawables whose names start with a
  string its code loads. Each picture is kept for every language the
  story has (the language's own resource, else the one with no
  language). A picture that is the same file in two languages is kept
  once. The pictures are read when the game loads and shown only when
  the screen first opens.
- **Drawn.** Over the whole phone, above everything, on black. A
  `FrameLayout` stacks its children in one cell, each placed by its
  `layout_gravity` (`match_parent` filling it), and so does any other
  view group (a `RelativeLayout` or `ConstraintLayout` loses its
  relative rules); a `LinearLayout` puts
  them in a row or a column, sharing what is left by `layout_weight`;
  margins (negative ones too) and padding as written. An `ImageView`'s
  picture is fitted by its `scaleType` (`fitCenter` when it has none);
  a `TextView` has its size, colour and gravity; a background is a
  colour, a picture, or a bitmap with `tileMode` repeated pixel for
  pixel. Text uses the font the code sets on it, else the system's.
- **What the code sets, as it opens.** The class's `onCreate` and then
  its `onResume` are run by a small interpreter of their instructions,
  on the story's variables at that moment, from each method's start
  (so a value a register keeps from an earlier, unrelated use is still
  there, as on the phone). Calls are modelled by their names and
  shapes, never by the app's own names. A call taking one `"$name"`
  string reads that story variable as text, as the app's engine keeps a
  bare word. The player keeps the bare words `null` and `false`, and the
  number 0, all as 0: each reads as the text `null` here, and `true` as
  `1`. A variable never set is Java's null. Then:
  `String.hashCode` and `equals` as Java's, so a `switch` on a string
  works; `HashMap` `put` and `get`; `StringBuilder` `append` and
  `toString`; `findViewById`; `getIdentifier` (the resource of that
  name and type, else 0); any call returning a `Bitmap` or a `Drawable`
  given a resource id is that picture; `setImageResource`,
  `setImageBitmap`, `setImageDrawable` (0, null or one of Android's own
  colours: no picture), `setText`, `setTypeface` of a font made by
  `createFromAsset`, and `setVisibility` on a view; a call taking one
  string that is a key of the story's strings file, and returning a
  string, is that string. Any other call gives a value not known; a
  test or switch on one is followed both ways, and a way that calls
  `finish` or starts another screen is left. The first way through
  both methods is what is drawn; when none is found within its limits
  (64 ways, 20,000 instructions), the layout is drawn as written.
  Instructions not modelled (arithmetic, array reads, comparisons) leave
  the register they write not known; a `throw` ends its way. Calls into
  the screen's own other methods are not followed, so a screen that does
  its work in a helper method is drawn as its layout.
- **Taps.** As on Android, only views with a click listener take a tap:
  one whose listener (an inner class of the screen that it makes, whose
  `onClick` calls `finish`) closes the screen, as do Escape and the
  browser's Back. Such a view is a button for the keyboard, labelled by
  its `contentDescription` (else "Back"). When no such view is found (a
  listener that is the screen itself, or a lambda, is not recognised), a
  tap anywhere closes it, and a hidden "Back" button serves the
  keyboard. Focus goes back to the button that opened it. Opening and
  closing play the player's tap sound (the app's button tap, which these
  apps play there); the music plays on, and the story's rows that come
  meanwhile sound when it closes (*Sounds*, in [App code](app-code.md)).
- **Transition.** When the button's method asks for Android's own fade
  (`overridePendingTransition` with `android.R.anim.fade_in` and
  `fade_out`), the screen fades in, and fades out when the screen's
  `onBackPressed` or closing listener asks for it, with Android's
  durations and curves for those (500 ms decelerating in, 400 ms
  accelerating out). Other transitions are not drawn, and none when the
  browser asks for reduced motion.
- **Not drawn:** the phone's status bar and display cutout (the app
  hides the status bar; the player's screen starts at the top of its
  frame), transitions other than the fade, and a tablet's layout. A button the
  code hides keeps the box around it tappable in some apps; the player's
  hidden button is not.
