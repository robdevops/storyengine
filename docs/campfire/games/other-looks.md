# Other looks

[The app's look](app-look.md) is of the first kind. These are the two others. All the
kinds of game are in [the index of games](README.md).

## A look of the second kind

Some `engine.js` apps draw the story natively, in a list that stacks
from the top. The player reads such a look by the same rules where
they apply (resources, pictures, 9-patches, the typing row and its
limit, the choices' row, the ending's button, sizes in dp), and by
these:

- **The story screen** is the layout with a `RecyclerView` (or a `ListView`
  without `stackFromBottom`) filling its screen, with a view after it, or after
  a box holding it, that also fills the screen and has a background picture:
  that view is the frame, drawn over the story, and its image buttons (not
  invisible or gone) are buttons on it, placed by their `RelativeLayout` rules;
  the first opens [the app's settings](app-settings.md). The screen's own
  background is the page's. Rows stack from the top, and the story keeps
  scrolled to its end.
- **The adapter** is the method that inflates the most row layouts,
  directly or through a view binding (a class's own static `inflate`,
  which inflates the layout); the font is the one its class loads.
  Views take the attributes of their `style` too.
- **A story line's row** holds two or more panels (a box with a single text
  view), with a box holding a picture before them and after them, the avatars'
  places, drawn over the panels when raised (`elevation`). As the app's code
  does, one panel shows: a line whose row before is not a line, or a line of
  another style (the node's `styleKey`), starts a group with the panel that has
  a top margin and the avatar of its style; the panel with a left margin
  continues a group of the default speaker (no style), the one with a right
  margin one of a named speaker, and the one with no margin is for the system
  style's lines, never with an avatar. The background the adapter's class sets
  that is none of the panels' is the starting panel's for a named speaker. A
  style's `avatar` names a drawable; it is drawn on the left if the left box has
  that picture in the layout, else on the right, as the app's code does. The
  text has its style's colour and alignment (`bold` is not used: these apps
  don't); `<i>` is slanted.
- **A panel** is at least as tall as its picture, as on Android, with
  the picture's 9-patch padding where the layout sets none. Lines are
  spaced by the font's ascent and descent.
- **A choice made** (or an answer typed) is the row with one panel and,
  after it, a box with the player's picture and, below it, a sign: the
  text is the action's full text in the player's style. The sign shows,
  and a tap goes back to the choice, once the story has reached an
  ending (the engine's game-over state); until then the row is locked.
- **The choices** are the row of two or more buttons, each with its own
  picture; the text turns the colour its colour list gives while
  pressed.
- **The typing row** shows when the next line, choice, input or ending
  (not a delay, music or style node) is due within the limit; its
  picture sits at the top of its row, in its view's box scaled about the
  box's centre.
- **The ending's button** can have a `<shape>` background: its gradient
  (by angle), fill, stroke and corners are drawn.
  Its label is the strings file's `display_system_message`, or a key
  ending in `_display_system_message` when the plain key is missing.
- **The busy line** (the player's own addition) is drawn in the system
  panel.

## A look of the third kind

Other `engine.js` apps draw the story in a list below a header: a bar of the
app's own views (values its code keeps up to date, animations) over the list,
with, in some, a layer of pictures the code fades in and out behind it. The
player reads such a look by the rules of [the first kind](app-look.md) (rows,
pictures, 9-patches, the choices' row, sizes in dp), and runs the app's own code
that goes with it:

- **The story screen** is the layout whose list (a `RecyclerView`, or a
  `ListView` without `stackFromBottom`) has, before it, a view with a
  background, no taller than the list's top margin (its own or that of
  a box it is in). That view is the header. Failing that, a view of
  `wrap_content` height counts by its background picture's height, as
  Android measures it: alone, or as the first of a column whose other
  views (a shadow, say) lie over the list's top; the whole column is
  then the header. In such a header a picture of `wrap_content` size has
  its own size, a box is at least as tall as its background picture,
  and a `RelativeLayout` centres a view without its margins on that
  axis, and not on an axis where it is aligned to an edge; a view of the screen that
  fills it, is invisible and holds only pictures is the layer behind
  the list. Both are drawn from their layouts (`RelativeLayout` rules,
  `LinearLayout` rows and weights, text views, image buttons with their
  pressed picture). The header's image button whose handler opens a
  dialog opens [the app's settings](app-settings.md); the header's other buttons
  are drawn but do nothing.
- **The code** is found by shape, from the screen's class (the one that
  sets the screen's layout) and the list's adapter: the adapter's
  binder and the two methods it calls for a text row (the row's text,
  given the cell and the node, and its colour, given the node), the
  method that makes the app's node of the engine's object (one that
  reads three or more of its keys), the engine object's method taking
  the saved game (it reads a JSON object and posts messages), its method
  taking the new nodes and an index, its method run before a rewind,
  the maps it fills from the package's `.json` files, the screen's test
  of a node (a row it leaves out) and its methods taking a message of
  one of the app's classes. The code they call is kept with the look,
  up to a budget, with the frame animations and pictures it names.
- **Running it** follows the app: at load the screen object, the engine
  object and the adapter are made, the saved game is given to the
  engine object's method, and the screen's resume method and its
  handlers of messages with no data run. Each time the story moves, the
  new nodes go to the engine object's method and the saved game to its
  other one; a rewind or restart first runs its rewind method; a change
  of speed runs the screen's message handlers with no data again (they
  read the speed). A message posted on the app's bus goes to the
  screen's handler for its class. Views are those of the header and the
  layer (by id), handlers' delayed posts are timers, an animation list
  is its frames, a fade is a fade of the view, a link opens in a new
  tab. The engine object's own bridge to the engine is answered by the
  player's engine, by the call's name (the game speed, say); a map of
  the game's words it fills elsewhere reads the strings file. Calls
  into other classes answer nothing. A run that fails stops there.
- **A row** is the app's: a node its test leaves out has none; a node the
  adapter draws in its text cell (by running its view type and its cell maker)
  gets the text its code gives (typed out character by character when its code
  does it, at the normal speed only), in the colour its code gives, upper case
  where its binder makes it so. A choice made, or an answer typed, is drawn in
  the layout's past-choice row (its gravity, margins, picture and text colour; a
  choice made in the colour the colour method gives, where the binder's part for
  that row calls it). The choices, typing row and ending are drawn as for the
  other kinds, but where the binder's part for the choice row gives a flagged
  node's buttons the colour method's colour and capitals (the flag it reads
  before upper-casing a line), a flagged choice's buttons get them too. The
  ending's row and a choice made's taps open the app's own dialogs ([Rows that
  open the app's windows](app-settings.md#rows-that-open-the-apps-windows)). A
  null reference counts as zero in the code's tests, as on the device. A view
  the code shows again keeps its own layout (a row of views stays a row).
- **A binder that does everything itself.** Some adapters call no
  methods of their own for a line's text and colour: their binder
  tests which holder a row has and sets each view itself (colours,
  backgrounds, pictures, padding, gravity, visibility, text). Then the
  binder itself is run for every row:
  - the holders are the classes the binder tests for, each one's views
    found by id as its view binder class (`Holder$$ViewBinder`) stores
    them in its fields; the node is the class the binder casts the
    list's items to; the engine object is the class of the app's own
    whose instance, got by its static method given a `Context`, the
    binder calls;
  - for a row, the adapter's `onCreateViewHolder` is run for the row's
    view type: its `inflate` makes views from the layouts it names
    (drawn as Android lays them out: rows and columns, frames stacking
    their views, a picture of `wrap_content` size at its own size and
    not shrunk, the text taking what is left, `<shape>` pictures read
    as for the second kind), and the holder's view binding fills its
    fields; then `onBindViewHolder` is run on it for the row's place.
    What it sets on the views is the row: `setTextColor` (also of
    `Color.rgb`), `setBackground` of a resource's drawable (a 9-patch
    giving the view its padding, as on Android), `setImageDrawable`,
    `setPadding` (in device pixels, at 3.5 to a dp), `setGravity`,
    `setVisibility` and `setText`;
  - a map the engine object fills with what its bridge returns, given
    nothing, is filled by running that code when first read; the
    bridge's JavaScript text calling the engine (`engine.f()`) is
    answered by the player's engine, its objects and arrays read as
    they are; the engine object's game-over state is the player's (its
    getter the binder calls that only reads the boolean field that a
    setter of its own, also called by the binder, writes);
  - the rows the list leaves out: as the screen's test of a node, or,
    where the screen has no such method, the node types the method
    building the list tests (its node's int getter equal to a constant,
    or zero) to go back to its loop without adding the node; a node of
    a type it tests before the node's time is passed over when the
    typing row looks for the next node due;
  - the player's rules answer taps: a choice's buttons, in the layout's
    order, are its actions; a choice made the binder gives a click
    listener goes back to it once the story has reached an ending; a
    visible text field asks for the typed answer in the row (Enter
    sends it; an empty one shows, in a toast, the strings file's value
    of the key the app's key listener looks up for its toast), in place
    of the player's own; the ending's button opens the ending; the
    field is in the font its layout sets (`android:fontFamily`, else
    `android:typeface`), else Android's default sans-serif, not the
    lines' typeface;
  - the app's settings and other dialogs are read with their `<shape>`
    pictures too (a layer list's item drawn inline included);
  - when the code can't run for a row, the player's own row is drawn.
