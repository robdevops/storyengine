# The app's settings

For the [games the player opens](README.md) whose story is Twee or waypoints.

The app's own settings are drawn and run from its package, as it has
them: the dialog the menu button (or gear) opens, or the panel the grip
at the bottom slides up. All of it is found by the rules below and read
when the game loads; nothing of a game is written into the player, and
the texts (the credits among them) are the package's own, in full.

- **Where they are.** For a button on the frame whose method opens a dialog,
  that method (of the activity with it; if several have it, the one whose
  `onCreate` sets the story's layout). For the grip, the panel's layout (the
  menu of [the app's look](app-look.md)) and the activity whose `onCreate` sets
  the story's layout as its content: its constructor, `onCreate`, and the
  listener `onCreate` sets on the grip. From there the code is followed into the
  class's other methods, its inner classes, the dialog classes it shows (a class
  with `onCreateDialog`) and their view bindings (a class's own static
  `inflate`, or the `$$ViewBinder` class ButterKnife makes for one, which gives
  it its views and listeners), but not into Android's, Java's or other
  libraries'. A dialog none of whose buttons has a listener found this way is
  not opened: the player's own menu is. Kept with it: the layouts, pictures (for
  each language), strings (for each language), colours and sounds its code names
  by id, the window style each dialog is made with (its background, whether it
  floats, is full screen, dims what is behind it, or has no animation), and the
  call that plays a sound (the one most often given a sound's id).
- **Running it.** A small interpreter runs the kept methods, taking a
  single path through each: a value it can't know (a phone service's
  answer, say) reads as Java's default (0, false or null), and a branch
  goes the way that default sends it. Calls are modelled by their names and shapes:
  - views: `findViewById` (and a binding's lookup) on an inflated
    layout, and what the code sets on a view (text, a string resource,
    text size, typeface and bold, colour, background, picture,
    visibility, selected, enabled, tag, progress, its listeners);
    `getTop` and `getHeight` as drawn; `animate().translationY`;
    pre-draw listeners;
  - dialogs: a `Dialog` with a layout as its content and its style,
    `setCanceledOnTouchOutside`, `setCancelable`, its window's
    background and `setLayout`, `show`, `dismiss` and `cancel`, its
    cancel and dismiss listeners; a dialog class shown with `show`
    (its `onCreateDialog`, its `onCancel` and `onDismiss`);
  - Java's strings, number boxes, `Math`, `StringBuilder`, maps, lists
    and their iterators, the first value of a `Pair`, `Color`,
    `Typeface.createFromAsset`, `currentTimeMillis`; `getPackageName`
    is the app's own id, from its manifest; an `Intent` to view an
    address (its action `ACTION_VIEW`, or none given; the address from
    `setData` or what it was made with, after `Uri.parse`) with
    `startActivity` is a link;
  - a call taking one string that is a key of the story's strings, and
    returning a string, is that string (else the phone one of the keys
    ending in it); a call taking one `"$name"` string reads the story's
    variable;
  - the app's other code, by what it takes and returns: a call returning
    a boolean or a number reads a setting, named by the call's name
    without its `get`, `set`, `read`, `write`, `is`, `has`, `load`,
    `save` or `put` and the strings it is given; the matching call given
    a value writes it (kept per game in this browser). A call given a
    language the story has changes the language; one given the name of
    one of the engine's speeds changes the speed; other calls on the
    object that plays the sounds are skipped. A sound the run plays is
    heard only if the sound setting is on at that point of the run: a
    listener that taps and then turns sound off is heard, one that taps
    and then turns it on is not.
- **What the settings mean**, found when they first open, by running
  the rows' listeners (and the choices of the dialogs they show) without
  drawing or changing anything:
  - a row whose listener reads a setting and writes the other value is a
    toggle. Of the toggles shown, the one that calls the sound object
    by a name of music (else the first that calls it) is **music**,
    another that shows no dialog is **sound**: they are the player's
    music and sound settings;
  - the row whose listener, or a confirmation it shows, changes the
    speed, or a toggle that shows a confirmation, is **fast mode**: on
    is the engine's second speed, off its first;
  - the setting the slider's listener writes when let go is the
    **text size** of the story, in sp: the story's text takes it at
    once and keeps it over a reload (a value outside 6 to 48 sp is not
    taken as a size, and the story keeps its own);
  - a setting the dialog reads that no row writes, and that shows or
    hides rows, is whether the story has **reached an ending** (the
    player's own test). The rows it hides, but fast mode, go back to a
    rewind point: the app's list of points is the story's chapters
    reached, and the choice in the app's dialog rewinds to that chapter.
    A tap on such a row before an ending does nothing;
  - a button drawn with no words of its own (only a picture) is named for a
    screen reader by what it was found to do: music, sound effects, fast mode,
    or close (a listener that only dismisses its dialog, with a sound or not);
  - a language button for a language the story lacks is hidden;
  - a setting the choices of a row's chain write with two values, in a chain
    that asks for Android's notification permission (else one named for
    notifications), is the app's **notifications**. Its value picks grouped (1)
    or separate (0); named for separate ones, 1 picks separate; named for
    turning them on (enabled, allow, show or on, and not for a grouped style), 1
    turns them on (grouped) and 0 off. The row runs the app's own dialog; the
    choice is kept per game, and the tap that makes it asks the browser's
    permission when it has not been given (a toast says so when the browser
    refuses it or has no notifications). Unset, it is grouped, as each app
    starts. See [Notifications](README.md#notifications);
  - a call with no result of the app's other code, from a choice of a
    dialog the settings show (not a rewind's), given a string that
    names a passage of the loaded story (but its start), directly or in
    a method of the app's that the kept code calls (kept on its own for
    this: its own callees are not followed; there the call naming the
    passage can answer whether it went), **goes to that passage**, once
    the story has reached an ending (before, the app's own code shows
    something else from the row). As the apps do, the lines still to come
    are dropped, then an ending's row last, or a choice or question
    left open there (the ending's flag stays through a restart or a
    rewind, so the jump can be made partway through the story too),
    and the story goes on from that passage, saved. The jump is kept
    with the choices: a reload keeps it, and a rewind to a choice after
    it or a change of language makes it again after the same choices,
    at the same line of the same passage (or sooner, at a choice or an
    ending, so a language whose lines differ keeps its ending's lines);
    a rewind to a choice or chapter before it, or a restart, leaves it
    out. Settings kept by an older player lack those methods: a choice
    of theirs that calls the app's other code asks for the files to be
    loaded again;
  - a row (or a choice of a dialog it shows) whose code does none of
    this but calls the app's other code is drawn as the app draws it,
    marked disabled, and tapping it says it needs the phone app;
  - a row (or a choice of a dialog it shows) that opens a link opens it
    in a new tab, the address as the app's code builds it (its own
    helpers run, strings joined, its own id put in): a web address as
    it is, a store link as the same page of the store's web site
    (`market://details?id=…` as
    `https://play.google.com/store/apps/details?id=…`, `market://search?q=…`
    as `https://play.google.com/store/search?q=…`). Any other store link
    says it needs the store, and any other link or screen of the app
    says it needs the phone app. Settings kept by an older player
    (before it read the app's id) have no id to put in a link, so a link
    built with it asks for the files to be loaded again.
- **Drawn.** A dialog is drawn over the phone as Android draws a dialog
  window: a floating one centred over a dim (0.6), in Android's own frame
  (approximated by a thin grey line) unless its style or code gives it a
  background, at most the screen less 16 dp each side (past that, the
  first scroll view tall enough gives up the difference and scrolls, as
  Android fits a dialog's scroll view); one whose style is full screen, or that the code
  sizes to the whole screen, over all of it. It opens with Android's
  dialog animation (200 ms, a fade and a scale from 0.9) unless its style
  has none, and the browser doesn't ask for reduced motion. Views are
  laid out as Android lays them out: a `FrameLayout` (or any other
  group) stacks its children by `layout_gravity`; a `LinearLayout`
  shares what its views leave by weight, padding inside the share, and
  one inside a box as wide as its content is as wide as its views at
  their own size; a `RelativeLayout` places its children by their rules
  (the parent's edges and centre, `layout_below`, aligned to a
  sibling's edges; a side set by an edge rule holds over a centre
  rule, which places a view only where neither side is set); a view of
  fixed size clips its children; a
  `wrap_content` view is at least its background picture (a `Button`
  also at least 88 dp wide and 48 dp tall, its text in capitals unless the layout says
  not); padding comes from a 9-patch background where the layout gives
  none; a selector by the view's state (pressed, selected); an
  `ImageView` with a 9-patch fitted to it (`fitXY`) stretches it as a
  9-patch; a `SeekBar` is its thumb on a 2 dp track, inset 16 dp each
  side; an `EditText` is a text field, its text 18 sp over a line, its
  input type's capitals and keyboard. A floating window is as wide as
  its content, and a `RelativeLayout` with a child that fills its width
  takes all the width it is given, so a dialog whose layout's boxes fill
  their parents down to such a `RelativeLayout` is the width of the
  screen (less the 16 dp each side only where its window has Android's
  frame rather than a plain colour).
- **The grip's panel** is drawn in the menu's box, under the grip as
  drawn before: the box shows as much of the panel as the code's
  translation leaves on the screen (the first one, as the activity sets
  it before drawing, being the box as drawn before), and the code's
  animation (300 ms, ease in and out) slides it. Moved up past its whole
  height, the panel leaves the screen's bottom. The grip shows the
  picture of its box the code leaves shown. Its rows take taps only
  while shown. What the panel shows is set up again from `onCreate`'s
  own calls that only set its views, each time it opens.
- **Taps and keys.** Only views with a click listener take a tap, and
  are buttons for the keyboard; a tap on a view with none (a picture or
  label drawn over a button) goes on to the view under it, as on
  Android. A tap outside a floating dialog cancels it unless the code
  says not. Escape and the browser's Back cancel the top dialog, one at
  a time, unless the code makes it not cancelable (Back then leaves it
  open); with no dialog open, Escape slides the grip's panel down. Tab
  stays among the top dialog's controls. The slider takes a drag and
  the keys (the arrows by a twentieth of the bar, as Android steps it,
  Page Up and Page Down by a fifth, Home and End to its ends; a code
  that keeps the bar to steps of its own is moved on to its next), telling
  the code of the progress as it moves and when let go (a key held and
  let go is one drag).
- **First run.** When the story screen's `onCreate` reads a flag kept on
  the device whose default is true and, when it is set, starts an alpha
  animation on a view (with its length, repeat count and repeat mode)
  whose listener moves the screen's `ViewAnimator` on: on a game's first
  opening the first panel of that animator covers the story, its
  pictures centred and fitted to the screen, and the view fades as the
  code has it (each repeat reversing, for the reverse mode). Then its
  pictures fade out and the story fades in, for the lengths of the
  listener's own fades. A tap skips it. After it, if the listener calls
  one of the screen's methods (taking a flag or a number) after testing
  the story's size, and nothing has been answered yet, that method runs
  in the settings interpreter: its dialog opens as the app's. Whether
  the opening was shown is kept per game in the browser; *Reset
  progress* makes the next opening a first run again.
- **Not drawn or not possible here:** links of a scheme with no web page,
  the app's sync of its settings to other devices, Android's exact
  dialog frame, the status and navigation bars, and tablet layouts. A
  package whose settings were not found keeps the player's menu behind
  its button.

## Rows that open the app's windows

Some rows of the story's list open the app's own dialogs when tapped.
Their listeners are found in the list's adapter (its inner classes with
a click method), kept with the settings' code (the same rules) and run
by the same interpreter when the row is tapped, the dialogs they show
drawn as the settings' are:

- **The typed answer's row**: the listener whose tap inflates a layout
  with a text field. The row is the layout the adapter inflates last
  before it makes that listener, drawn from the layout; its first text
  view shows the text the code makes there (the strings it loads, each
  the story's string when it names one, joined), in the colour the code
  sets on it (a constant, or `Color.rgb` of constants, kept in one of
  the adapter's fields) and the size a story's string gives when the
  code reads that string as a number for the text size. A tap runs the
  listener: its dialog, its text field typed in (in the font the
  field's layout sets, `android:fontFamily` or `android:typeface`, else
  Android's default sans-serif, as the window's text), its buttons. The call
  with no result given the typed text and the question's node (or a
  field of it) sends the answer, as the player's own input does. A
  typeface the adapter keeps is the font the look's lines are in. The
  row is used only where the player has no row of its own for the
  question and every string of its text is the story's or has no
  letters; the player's input stays otherwise.
- **A look of the third kind's ending and choices made** (where the
  list's nodes are known): the listener made with the adapter alone is
  the ending row's, the one made with the adapter and a node is a choice
  made's. The ending's button is drawn as the layout's single-button
  row (a `<shape>` of the button's selector read as for the second
  kind), its label the strings' display system message (the phone one
  of the keys ending in it); a tap runs the listener, whose dialog
  offers the app's choices (its links, and the rewind points as the
  settings' rewind row offers them). A choice made, once the story has
  reached an ending, shows the layout's picture beside its text (the
  code shows it then), and a tap runs its listener with the row's node
  (its getters read the node's values by name): its confirmation's yes
  goes back to that choice, a call naming the choice's value and rewind
  key being the engine's going back. Without such listeners the
  player's own panel and confirmation stay.
