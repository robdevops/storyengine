# Interpreted stories, and what is saved

For work on the engine, and for knowing what it stores of a reader. All the bot
pages are in the [index](README.md).

## Interpreted stories

A compiled-ink story ([Compiled ink packages](formats/compiled-ink.md)) is not
made into passages: it is played by an engine, `story.Engine`, that
interprets it as it goes. The chat plays it as it plays a Twee story,
its posts, delays, questions, checkpoints and endings the same; only
where the play is in the story is the engine's.

- **The interface** (`story/engine.go`): `Step(state, target, vars)`
  plays on from a state, a play's place as bytes the engine gave, along
  a target, and gives a `Turn`: the lines to post, as a passage's
  render gives them, the new state, the kept variables, a `Place` and
  perhaps a `Mark`. A target is `EngineStart` for a new play,
  `EngineGo` to go on after a delay, a choice's target, or a mark's id,
  to go on from that checkpoint. `Place` is what the play keeps as its
  passage: an ending's id at an ending, else `EngineGo`, so past
  choices, moved saves and the endings found treat it as a passage.
  `Has` accepts every id the engine gives out; `Endings` and `Sites`
  are its endings and its choice points, for playthroughs; `Assets`
  its pictures and clips, for slim and check; `Check` its problems
  only, counts going into notes; `Run` one random play, for
  `storyengine playthrough` and the check's sample; and `Carry`, below.
  The engine keeps nothing of a play: one engine serves every chat.
- **States are paths:** a play's state is a version byte, which also
  says whether the play stopped at a question or the end; the build of
  the story it was made on, the first 8 bytes of a hash of its parts
  and of the engine's rules; the values its kept variables started
  with, if any, as JSON; how many lines on from the last choice it
  is, or 0 when it stopped; then the choices taken from the start,
  each as its place among those shown and a 2-byte hash of its text
  and of the knot or stitch it is in. The story plays the same each
  time, so replaying the path gives the play back. Leaving the kept
  values aside, it takes about 3 bytes a choice: some hundreds of
  bytes for a whole story. A chat keeps each state once, in `story.json`, by
  the first 12 bytes of its SHA-256, however many checkpoints and
  questions have it, and drops it once none does.
- **The cache:** the engine keeps the plays it made last, 256 of them,
  by a hash of their state, so a tick goes on with no replay; a state
  not kept is replayed from the start. A state
  kept is never changed: each Step plays on from a copy of it.
- **Carrying over:** when the package is updated, or the engine's
  rules change, a state of the old build is replayed onto the new one:
  each choice is matched by its place where its hash agrees, else by
  the one choice shown with its hash, so a line put in elsewhere
  changes nothing. `Carry` is exact when every choice still matches;
  else it gives the last checkpoint passed before the first that
  doesn't. After a restart each play on is carried: when the package
  was read afresh, as the stories are read; when it came from the
  cache, at the play's first step, once its engine is built (Loading,
  below). An exact one goes on as it was, else it starts again from
  that checkpoint, or the newest one reached that fits, or the start,
  posting "_[The story was updated, so it goes on from Day 3.]_" (or
  "…from the start.") first; the log says `carried over: exact`, `from
  a checkpoint` or `from the start`, with no text. A rewind to a
  checkpoint that no longer carries exactly says "That checkpoint is
  gone; restarted from the start.", and a past choice that no longer
  fits "That choice is too old to go back to.". A rewind asked before
  the story's engine is built waits up to 2 seconds for it; if it is
  still not built, the rewind goes ahead, and if the checkpoint then
  turns out gone, the play starts from the start, posting "_[That
  checkpoint is gone; restarted from the start.]_".
- **Loading:** the first read of a package learns its story, which
  takes a while: the story is played 90 times to find its clock's k.
  The cache keeps what was learned. A story's engine is built only when
  the story is first played since a start, after a first read too (a
  story with a play on when the package was read afresh keeps the
  engine it was read with), in the background, never holding up other
  chats; a story not played holds none. A play that comes due before
  its engine is built waits 300 ms, posting nothing, as the build is
  often done by then; then it posts "_[The story is loading.]_" once,
  and waits the rest of 2 seconds, then 2 seconds at a time.
- **Package files:** a package's pictures, clips and map tiles are read
  from its APK, kept open while the engine runs. An APK stored in the
  package is read where it is; one compressed in it is unpacked once,
  to a file only the engine can read in `story-cache/apk/` under
  `STORY_STATE_DIR`, replaced when the package changes.
- **The conformance suite** (`story/enginetest`):
  `enginetest.Conformance(t, engine, enginetest.Options{Kept: …,
  Reset: …})` checks, on seeded random walks, what every engine must
  keep to: the same seed gives the same turns and states; a state
  stepped again, its cache cleared, gives the same turn; every id a
  turn gives is one `Has` accepts, and an ending's is one of `Endings`;
  each turn ends in exactly one of choices, a delay, going on, or an
  end; entering a mark gives the same mark and goes on as before;
  `Check` is empty on a story with no problems; `Carry` of a state on
  its own build is exact and the same; `Run` is a loop over `Step`;
  turns' variables are only the engine's own and the kept ones; and
  each line's pictures, clips and beats belong to a line. It runs
  against a scripted fake engine (`enginetest.Fake`) and the ink engine
  (`internal/inkchat`), with its cache on and off.

## What it keeps

`STORY_STATE_DIR/story.json`, rewritten whole on each change:

- for each chat, by signalbot's pseudonym:
  - the playthrough: the story's id, the passage, its variables, how
    many times it has entered each passage (for `visited()`), the
    lines still to send, the last 6 lines sent (for the model), the open
    question's text and choices and the post that asked them, each
    checkpoint reached with its label, variables and visit counts, the watch's ID, and
    timings;
  - a playthrough set aside, its story missing at a start (a package
    being replaced, say): a later start or reload that finds the story
    puts it back, unless another story is on;
  - a question asked before a story starts (its language, disappearing
    messages) and when it lapses, until it is answered, a message comes
    after it lapsed, or a story starts;
  - when the open question was posted and how many reminders of it
    have been posted;
  - after an ending, the story's posts still to come after it
    (`StoryAfterEnd`), each with its text and when it is due, the
    chat's last use, when the story ended and when the last was posted;
  - the endings found, by story, the count of its plays, the latest
    ending's post and buttons and the checkpoints its playthrough
    reached, whether fast mode is on, the chat's language, and the
    latest list with a flag: its post and its number;
  - by story, the variables it keeps across playthroughs (`kept:` in
    `StorySettings`), as the latest playthrough last set them; a
    story's new id (`formerly:`) takes them with its other saves;
  - for a story with a map, what its playthrough has posted of it:
    whether the line that it is open has gone, and the places posted,
    each a variable and its value, since the playthrough began or was
    last rewound;
  - for an interpreted story (Interpreted stories, above), each
    play's, checkpoint's and question's state, kept once by its key in
    the chat's table of states, and the lists of checkpoints its
    questions had reached, kept once each;
  - its tokens for signalbot's rate, as of when they were counted and
    when they last filled up, and the posts held for them, each with
    when it was held and the playthrough on then;
  - each question asked with buttons, the newest 300 in all chats and at most 2
    MiB of them, for 7 days, for going back to a past choice: its playthrough
    and step, when it was asked, the passage, the variables and visit counts,
    the checkpoints reached and the last of them, the last 6 lines sent, the
    question's text and choices, the post that asked it and the choice its
    buttons show made;
- outbox posts and ops the bot hasn't read yet, held for at most a day, as while
  the network is down: they go out in order once it is back.

A group's playthrough saved by an older version is dropped at start
(**From a group**). A group's `/story` waiting for its DM post's report
is kept in memory only. So are the maps drawn, the latest 6.

`storyengine.log` (rotated past 4 MiB at startup) records stories loaded, with
how many problems each story file has ("story mystory: 2 problems; run
storyengine check"; folders and packages aren't checked at start, as
that costs more than reading them, and the log says to run `storyengine
check` for theirs), starts, stops, pauses, reminders, fast mode turned on or off,
a chat's language set, endings found, a group's `/story` gone on
to a DM or its post failed, and a map that can't be drawn. It never
holds a story's text, a passage's name or anything a chat said:
`storyengine check` shows the problems. Permission failures name the
affected file or directory as warnings in Signalbot’s log.
