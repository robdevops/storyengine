# Waits and restarts

What happens when a story waits longer than the bot is allowed to post, and when the
engine is restarted. All the bot pages are in the [index](README.md).

## Long waits

The bot lets an addon post in a chat only within 24 hours of the chat
last using it: a command, a button press, or a typed answer to the
story.

- **Within that window:** a wait that ends in time plays as written.
- **Past it:** before a wait that would end later, the story posts a
  note: "The story goes on in 2 days. If nobody here has used it since,
  send /story then to carry on."
- **When the wait ends outside the window:** the story pauses. `/story`
  carries on at once, posting what was due.
- **Keeping to signalbot's rate:** signalbot takes a token from a
  chat's bucket for each post it reads from the outbox, `per_minute`
  of them a minute and at most `burst` saved, and drops a post that
  finds none without telling the engine. Typing, button changes and the
  answers to commands and presses take none. The engine keeps the same
  count for each chat, by `STORY_RATE` and `STORY_BURST`, and never
  queues a post without a token for it, with a second's refill to
  spare in case the bot reads one post late; with a `burst` smaller
  than that, the bucket must also have been full for the rest of that
  second. When there is none, the story's next line, question, busy
  line or ending waits until there is, its line typed meanwhile; at
  the posting window's end it pauses
  as any wait does. A post made at once, the reply said after a press,
  a reminder or a question asked again, is held, and the held posts go
  out in order, one a token, before the story's next. A pointer to the
  question goes only with room left for one more post, and is left out
  otherwise: it points at what is there already, and a pile of them,
  held, would hold the story back. When the story stops, restarts or
  goes back, what its play still held is dropped, so nothing of it comes
  after. Nothing else is dropped and nothing changes order; at the
  normal pace in a DM there is always room, so nothing waits. It shows
  in fast mode with picks made at once, with `STORY_SPEED`
  under 1, or with signalbot set to a lower rate. A post held over an
  hour, as the outbox would drop it unread, is dropped. The engine
  counts a post when it queues it, not when the bot reads it: if the bot
  stops reading for a while and then reads many posts of one chat at
  once, it can still drop some.

## Restarts

A playthrough, with its place, its variables, the lines still to send
and when the next is due, is saved in `story.json`. After a restart,
each one carries on at its time. A step that came due while the engine
was down plays at start, one line at a time with the usual pauses. The
count of posts for signalbot's rate and the posts held for it are
saved too, as signalbot's count outlives the engine: after a restart the
engine waits as signalbot would have it, and the held posts go out in
order. Variables a story keeps across playthroughs (`kept:`) are
saved with the chat, so they outlast a restart too.
