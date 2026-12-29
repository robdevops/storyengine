# Settings

signalbot passes an addon server called `story` every `STORY_` variable
from its environment file. All the bot pages are in the [index](README.md).

| Variable | Default | What it does |
|---|---|---|
| `STORY_STATE_DIR` | set by signalbot (`addons/story` in its state directory) | where `story.json` and the log are kept |
| `STORY_DIR` | `stories` in `STORY_STATE_DIR` | the story files: `.twee`, `.tw` or `.txt`, one story each, game packages, and folder stories: a folder for each story, of an author's Twee files, or of a game's package or Unity build |
| `STORY_SPEED` | `1` | every pause and wait is multiplied by it: `0.05` to test a story quickly |
| `STORY_MEMLIMIT` | from the cgroup: half its limit, leaving at least 128MiB, at most `512MiB` and at least `32MiB` (or the cgroup's limit, if lower); `512MiB` with no limit | the engine's memory limit (Go's soft limit). Unset, it comes from the lowest `MemoryHigh` or `MemoryMax` of the engine's systemd unit and the slices above it, or a container's `mem_limit`: `150MiB` under `MemoryHigh=300M`, `200MiB` under `400M`. The log says at start which limit is used and where it came from, and warns, once, if the stories read and the engines built take more than 0.8 of it, checking when the stories are read and as each story's engine is built when it is first played, naming the setting to raise. After the stories are read, and after each engine is built, it hands the memory freed back to the system. Set it to override the cgroup |
| `STORY_RATE` | `40` | the posts a minute signalbot lets the engine make in a chat: no higher than the addon block's `rate` `per_minute` |
| `STORY_BURST` | `10` | how many of them at once: no higher than its `burst` |
| `STORY_KEYBOARD` | `outgoing` | on Telegram, which menus use the reply keyboard in place of buttons: `outgoing`, those whose every choice is a spoken line of the reader's; `on`, ordinary menus too; `off`, none ([Choices](playing.md#choices-and-typed-answers)) |
| `STORY_TRANSLATIONS` | none | an `https` address to fetch translation and corrections files from, for the game packages read ([details](fix-files.md#downloaded-fix-files)); empty, nothing is fetched |
| `STORY_MEDIA` | `on` | whether the videos a game's app downloads later are downloaded from the game's own servers when they aren't there ([details](formats/unity-chat-nodes.md#downloaded-videos)); `off`, never |
