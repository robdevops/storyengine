# Setup

storyengine is an add-on for signalbot, which starts it and passes on what
readers send. All the bot pages are in the [index](README.md).

## What you need

- A signalbot with buttons on addon posts, renewable watches, typing and
  48-hour watches (the `claude/addon-post-buttons` branch until it is merged).
- Go 1.27 or newer, if you build storyengine yourself.

Some stories need more of signalbot:

- **Drafts.** A story that shows the reader's replies as drafts, posted and then
  edited in place with words struck through, needs a signalbot that takes edit
  ops (`edits`, branch `claude/busy-maxwell-jo5ojy` from 2add672) in a chat that
  can edit posts and show struck-through text (Signal, Telegram, Discord and
  Slack can). Anywhere else it isn't started, and the reader is told why. A draft
  its message can no longer take, past the network's edit limit or window
  (Signal: 10 edits, a day; elsewhere signalbot's own 100 edits, a day), is
  posted as a message of its own. So is a draft in flight when storyengine
  restarts, since signalbot forgets its posts then.
- **Stickers.** Emblems and other see-through pictures go out as
  [stickers](pictures-and-maps.md#stickers), or on dark grey, with a signalbot
  that takes them (`sticker` on addon images). An older one sends them as plain
  pictures.

## The quick way

With signalbot `29bba8b` or newer, on Linux amd64 or arm64:

```
sudo signalbot addon install story
```

That downloads the nightly build of `main`, checks it against the release's
`SHA256SUMS`, puts it in `/opt/signalbot-addons`, and writes the server block
[below](#add-it-to-the-mcp-servers-file), enabled, to
`/etc/signalbot/mcp.d/story.json`, with `"chats": ["all"]`. Then:

1. [Add stories](#add-stories).
2. For DM passes from a group, put the group's ID in place of `"all"`
   ([the servers file](#add-it-to-the-mcp-servers-file)).
3. Point `MCP_CONFIG` at `/etc/signalbot/mcp.d` in signalbot's environment file
   (`/etc/signalbot.env`), restart signalbot, and send `/story`.

`sudo signalbot addon disable story` turns it off, and `enable` on again; see
[Installing an
addon](https://github.com/robdevops/signalbot/blob/main/docs/FILES_LINKS_TOOLS_MCP.md#installing-an-addon).

## By hand

### Build it

```
git clone https://github.com/robdevops/storyengine.git
cd storyengine
CGO_ENABLED=0 go build -ldflags='-s -w' -o /tmp/storyengine . && sudo install -D -m 755 /tmp/storyengine /opt/signalbot-addons/storyengine
```

Or skip building: download the nightly build of `main` (untested; each one
replaces the last at
[releases/tag/nightly](https://github.com/robdevops/storyengine/releases/tag/nightly),
Linux amd64 and arm64):

```
curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/storyengine-addon-linux-amd64.tar.gz
curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
tar -xzf storyengine-addon-linux-amd64.tar.gz && sudo install -D -m 755 storyengine-addon-linux-amd64/storyengine /opt/signalbot-addons/storyengine
```

### Add stories

Put them in the stories folder: `addons/story/stories` in signalbot's state
directory (`/var/lib/private/signalbot` under systemd), or the folder `STORY_DIR`
names. It takes:

- `.twee`, `.tw` or `.txt` files in [the Twee format](twee.md);
- [chat stories](chat-stories.md), in Twee or in ink exported to `.json`;
- [a folder for each story](stories-folder.md#a-folder-for-each-story), or a zip of one;
- [game packages](game-packages.md).

The folders must belong to the bot's user, or the engine can't start ("server
exited" in signalbot's log). To try the sample,
[`relay.twee`](../../stories/relay.twee), under systemd:

```
sudo install -D -m 644 -t /var/lib/private/signalbot/addons/story/stories stories/relay.twee
sudo chown -R --reference=/var/lib/private/signalbot /var/lib/private/signalbot/addons
```

Under Docker, the state directory is the host's `/var/lib/private/signalbot`
too, owned by user 65532: use
`sudo chown -R 65532 /var/lib/private/signalbot/addons` instead.

### Add it to the MCP servers file

That is the file `MCP_CONFIG` names. The server must be called `story`, which
gives it the `STORY_` [settings](settings.md):

```json
"story": {
  "command": "/opt/signalbot-addons/storyengine",
  "chat_commands": {
    "story": {"tool": "story", "direct": true},
    "resume": {"tool": "story", "direct": true},
    "continue": {"tool": "story", "direct": true},
    "pick": {"tool": "pick", "direct": true}
  },
  "addon": {"chats": ["<group ID>"], "dms": true, "post": true, "react": true,
            "watch": true, "watch_max": "48h", "dm_from_groups": true, "names": true, "handles": false,
            "model": {"per_hour": 60, "max_tokens": 300},
            "rate": {"per_minute": 40, "burst": 10}}
}
```

With `MCP_CONFIG` a directory, like `/etc/signalbot/mcp.d`, put it in a file
of its own there, `story.json`, as `{"mcpServers": {…}}`.

What the `addon` block's keys do is [below](#the-addon-block).

### Restart signalbot

Then send `/story`.

## The addon block

Stories are played in a DM with the bot.

| Key | What it is for |
|---|---|
| `dms` | Lets it play in DMs |
| `chats` | The groups and channels that can start stories, by ID. The story always plays in the sender's DM |
| `dm_from_groups` | Gives the engine that DM, for people who can't otherwise DM the bot |
| `react` | Lets it put 📩 on a group's command |
| `watch`, `watch_max` | Typed answers reach the story: while one is on, the DM's messages go to it instead of the model |
| `model` | The bot's model reads answers that aren't a choice's letter or words. Without it, those get a pointer to the question |
| `names`, `handles` | A sender's display name and username, for games that ask the player's name |
| `rate` | How many posts a minute signalbot lets it make in a chat, and how many at once |

**`chats`.** A Signal or Telegram group's ID is as the app shows it, a Discord
channel's `discord:<channel ID>`, a Slack channel's `slack:<channel ID>`. A
thread counts as its channel: a Slack thread always, a Discord thread once
Discord has told the bot whose thread it is, as it does for threads open at
startup and new ones. `"all"` gives no passes, so there only people allowed to DM
the bot get the DM; the others are told to ask the bot's admin. In a chat not
listed, `/story` gets "isn't available in this chat".

**`dm_from_groups`.** It gives a DM pass for this add-on alone to people
`<NETWORK>_DM_USERS` doesn't let DM the bot, so that setting needn't change. A
pass ends when the person leaves the group or channel, else 24 hours after their
last use of the story. Leaving is noticed on Telegram only where the bot is an
admin of the group, on Slack for the channel, and on Discord for the server, and
only with Server Members Intent on. An archived Discord thread from before
startup keeps its passes. This needs a signalbot build that offers `dmFromGroups`
(branch `claude/addon-dm-from-group`; Discord and Slack channels in `chats` from
its d302aa5, pinned here at 5b6edf2). With an older one, a group's `/story` is
told to send `/story` in a DM.

**`names` and `handles`.** They are for a chat game that asks the player's name
and screen name ([Unity chat
games](game-packages.md#a-unity-game-whose-story-is-its-code)).

- `names` gives the engine each sender's display name on the chat network. The
  name is still asked, with the display name's first word offered as the answer.
  Without it, nothing is offered.
- `handles` gives their username, then used as the screen name, not asked.
  Without it, or with no username there, the screen name is the display name's
  first word, and is asked only where neither is known.
- Each works without the other. The log says, once for each, when it would have
  helped.
- The example leaves `handles` off: turn it on where usernames are public anyway,
  as on Telegram, Discord and Slack. On Signal, a username isn't shown on a
  profile or in a group, so keep it off there unless it is fine for a game to
  post it (signalbot's PRIVACY.md).
- `handles` needs a signalbot that has it, and older ones refuse the key, so
  drop it for those.
- The names are kept in memory only, beyond what a game saves of them.

**`rate`.** signalbot drops a post over it, so the engine keeps its own count and
waits for room instead of posting into the limit. Its count is `STORY_RATE` and
`STORY_BURST`, 40 and 10 by default, as signalbot's are; keep them no higher than
`rate` here. The line is kept for older signalbot builds, whose default of 20 a
minute is under the engine's: with one of those, either keep the line or set
`STORY_RATE=20`.

## Loading new stories

After adding stories, run `storyengine reload` (or `storyengine scan`, the same)
as the service user or root, from the stories directory or its parent.

- The command looks for the engine's private Unix socket, `reload.sock`, in the
  current directory and then its parent. Set `STORY_STATE_DIR` to pick one engine
  or run from elsewhere: then only that directory is checked.
- It says how many new story IDs were added. Active games go on.
- It also checks the address in `STORY_TRANSLATIONS`: a new language is added, and
  a changed translation goes into the stories already loaded, so a game in
  progress carries on in the new text from its next passage. The command says how
  many were updated, and if the address couldn't be reached. A running engine
  checks the address by itself once a day, and reloads if anything there has
  changed.
- `sudo systemctl reload signalbot` does the same, with the answer in signalbot's
  log: a signalbot that can reload passes it on to the engine.
- Restart signalbot to replace a story whose own file or package changed, or to
  remove one.
- If a package shows zero stories, look in the log and run
  `storyengine check PACKAGE` as the service user, to see that it can read it.

## The first start is slow

The first load converts and reads each story package, `.slim.zip` archives
included, and logs `NAME: reading…` as each one starts, so a slow first start
shows what it is on. It doesn't check them; run
[`storyengine check`](checking.md) for their problems. Later starts log
`(cached)` for unchanged packages.

- Keep the original files in place: the engine still scans the archives and takes
  pictures and maps from them.
- A change to an archive or its translation fixes makes that package be read
  afresh.
- Routine updates of storyengine keep the cache. Reader revisions invalidate only
  the packages that use that reader, the Android revision covers the shared
  Android package layer, and a new `cacheVersion` invalidates all of them.
- Loose story files and the `check` command always read the sources.

The private `story-cache/` directory under `STORY_STATE_DIR` holds story text. It
is safe to delete while the service is stopped, which frees the space of packages
since removed too. Keep `story.json`, which has the players' saves. A missing or
damaged cache is built again by itself.

## If signalbot says "server exited"

signalbot doesn't log an addon's errors, so run the engine by hand to
see why, with the bot's settings, and press Ctrl-D to end it:

```
sudo env STORY_STATE_DIR=/var/lib/private/signalbot/addons/story /opt/signalbot-addons/storyengine
```

The usual cause is a folder in `STORY_STATE_DIR` that the bot's user
can't write, like one made with `sudo`: give it to the bot's user
with `sudo chown -R --reference=/var/lib/private/signalbot
/var/lib/private/signalbot/addons`. Running it by hand as root can make
root-owned files there too, so run that `chown` afterwards.
