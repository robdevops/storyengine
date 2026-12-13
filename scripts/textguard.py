#!/usr/bin/env python3
"""textguard: keeps a private story's text out of this repo.

A story you play but may not publish (a commercial game's data, say)
must never reach this repo, not even a line of it in a test. textguard
remembers that story as hashes, outside the repo, and refuses a commit
that adds any of it.

  scripts/textguard.py build STORY_FILE... [--word NAME...]
      Learn the stories: hashes of their choices, of every run of 5
      words, of long passage names, and of each --word (character,
      ship or game names). The hashes go to the guard file; no text is
      kept.
  scripts/textguard.py check [MESSAGE_FILE]
      Check what is staged (or a commit message file). Exits 1, naming
      each line that matches.

The guard file is $STORYENGINE_TEXTGUARD, else
~/.config/storyengine/textguard.json. Without one, check passes.
Turn the hooks on with: git config core.hooksPath .githooks
"""
import hashlib, json, os, re, subprocess, sys

RUN = 5  # words in a run of story text that may not be repeated


def guard_path():
    return os.environ.get("STORYENGINE_TEXTGUARD") or os.path.join(
        os.environ.get("XDG_CONFIG_HOME") or os.path.expanduser("~/.config"), "storyengine", "textguard.json")


def words(s):
    return re.findall(r"[a-z0-9']+", s.lower().replace("’", "'"))


def h(ws):
    return hashlib.sha256(" ".join(ws).encode()).hexdigest()[:20]


def build(args):
    files, names = [], []
    it = iter(args)
    for a in it:
        if a == "--word":
            names.append(next(it))
        else:
            files.append(a)
    phrases, runs, single = set(), set(), set()
    for n in names:
        ws = words(n)
        (single if len(ws) == 1 else phrases).add(h(ws))
    for f in files:
        text = open(f, encoding="utf-8", errors="replace").read()
        for name in re.findall(r"(?m)^::\s*([^\[{\n]+)", text):
            name = name.strip()
            if ("_" in name or len(name) >= 11) and not name.startswith("Story"):  # Story…: Twine's own
                single.add(h(words(name.replace("_", ""))))
        for link in re.findall(r"\[\[(.*?)\]\]", text):
            label = re.split(r"\||->", link)[0]
            ws = words(label)
            if len(ws) >= 2 and len(label.strip()) >= 10:
                phrases.add(h(ws))
        for line in text.splitlines():
            ws = words(re.sub(r"<<.*?>>|\[\[.*?\]\]", " ", line))
            for i in range(len(ws) - RUN + 1):
                runs.add(h(ws[i:i + RUN]))
    path = guard_path()
    os.makedirs(os.path.dirname(path), mode=0o700, exist_ok=True)
    old = {}
    if os.path.exists(path):
        old = json.load(open(path))
    data = {k: sorted(set(old.get(k, [])) | v) for k, v in (("single", single), ("phrases", phrases), ("runs", runs))}
    with open(path, "w") as out:
        json.dump(data, out)
    os.chmod(path, 0o600)
    print(f"textguard: {len(data['single'])} names, {len(data['phrases'])} choices, {len(data['runs'])} runs in {path}")


def hits(line, g):
    ws = words(line)
    for i in range(len(ws)):
        if h(ws[i:i + 1]) in g["single"] or (i + RUN <= len(ws) and h(ws[i:i + RUN]) in g["runs"]):
            return True
        for j in range(i + 2, min(i + 13, len(ws)) + 1):
            if h(ws[i:j]) in g["phrases"]:
                return True
    return False


def check(args):
    path = guard_path()
    if not os.path.exists(path):
        return 0
    g = {k: set(v) for k, v in json.load(open(path)).items()}
    found = []
    if args:  # a commit message
        for n, line in enumerate(open(args[0], encoding="utf-8", errors="replace"), 1):
            if not line.startswith("#") and hits(line, g):
                found.append(f"commit message line {n}")
    else:
        diff = subprocess.run(["git", "diff", "--cached", "-U0", "--no-color"], capture_output=True, text=True, check=True).stdout
        name, n = "", 0
        for line in diff.splitlines():
            if line.startswith("+++ "):
                name = line[6:] if line.startswith("+++ b/") else line[4:]
            elif line.startswith("@@"):
                m = re.search(r"\+(\d+)", line)
                n = int(m.group(1)) if m else 0
            elif line.startswith("+"):
                if hits(line[1:], g):
                    found.append(f"{name}:{n}")
                n += 1
    if found:
        print("textguard: private story text, refused:\n  " + "\n  ".join(found), file=sys.stderr)
        print("Replace it with invented text. Never commit past this with --no-verify.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    cmd, rest = (sys.argv[1], sys.argv[2:]) if len(sys.argv) > 1 else ("", [])
    if cmd == "build" and rest:
        build(rest)
    elif cmd == "check":
        sys.exit(check(rest))
    else:
        print(__doc__, file=sys.stderr)
        sys.exit(2)
