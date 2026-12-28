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
      Each STORY_FILE can instead be an app's package: an .apk, or a
      zip of APKs (its base.apk, a bundle's splits/base-master.apk, or
      its only other .apk). It is read in memory, never unpacked: from each
      compiled ink JSON in its assets/, every text token, learnt as a
      line of a story is and also whole, as a choice is, and the names
      of its knots, stitches, variables and lists, learnt as a passage's
      name is and also as the words they join (a_b as "a b"); from each
      string table (a flat JSON object of 50 or more strings), every
      value, learnt as a line of a story is. An entry over 64 MB is
      skipped, and counted.
      Words are runs of letters, digits and apostrophes in any script,
      so Cyrillic and accented text are learnt too. Each text is also
      learnt as the older ASCII-only words, and check looks for both,
      so a guard built before keeps working.
  scripts/textguard.py selftest
      Check that build and check work, on an invented package, with a
      guard file of their own.
  scripts/textguard.py title TITLE...
      Let these game titles appear in GAMES.md, the list of supported
      games, GAMES-CAVEATS.md, the notes on them, and series.go, their built-in headings and dates, and
      nowhere else. Each is still refused in every other file
      and in commit messages, and nothing else from a game is let through.
      The one other file let through is the font licence, web/OFL.txt,
      and only as the exact text whose checksum is below; web/player.html
      carries that same text, and only those lines of it are let through.
  scripts/textguard.py check [MESSAGE_FILE]
      Check what is staged (or a commit message file). Exits 1, naming
      each line that matches.

The guard file is $STORYENGINE_TEXTGUARD, else
~/.config/storyengine/textguard.json. Without one, check passes.
Turn the hooks on with: git config core.hooksPath .githooks
"""
import contextlib, hashlib, io, json, os, re, subprocess, sys, tempfile, unicodedata, zipfile

RUN = 5  # words in a run of story text that may not be repeated
TITLE_FILES = {"GAMES.md", "GAMES-CAVEATS.md", "series.go"}  # the only files that can hold a game's title: the list of games, the notes on them, and the built-in headings and dates (the owner's exception)
LICENCES = {"web/OFL.txt": "dce72de979588d992f65e4a21d3474b07c7422c88da7562dbe2507686905888f"}  # the published font licence, let through as this exact file only, by its SHA-256 (the owner's exception)
LICENCE_IN = {"web/player.html": "web/OFL.txt"}  # a file that carries a file of LICENCES inside it, word for word (the owner's exception)
KINDS = ("single", "phrases", "runs", "titles")
TABLE = 50  # strings a flat JSON object holds, at least, to be read as a string table
MAX_ENTRY = 64 << 20  # the largest JSON entry of a package read, in bytes (package.go: maxEntry)
PREFIX = re.compile(r"^\s*[^\W\d_]+\s*=\s*")  # a speaker's prefix, "Name = ", on a line of ink


def guard_path():
    return os.environ.get("STORYENGINE_TEXTGUARD") or os.path.join(
        os.environ.get("XDG_CONFIG_HOME") or os.path.expanduser("~/.config"), "storyengine", "textguard.json")


WORD = re.compile(r"(?:[^\W_]|')+")  # a word: letters and digits of any script, and apostrophes
OLD_WORD = re.compile(r"[a-z0-9']+")  # a word as guards built before WORD learnt it: ASCII only


def words(s):
    """The words of s, in any script, lower-cased."""
    return WORD.findall(unicodedata.normalize("NFC", s).lower().replace("’", "'"))


def old_words(s):
    """The words of s as guards built before words() was Unicode found
    them: ASCII letters, digits and apostrophes only."""
    return OLD_WORD.findall(s.lower().replace("’", "'"))


def tokenings(s):
    """The ways s is split into words, words() and old_words(), each
    once: a guard holds the hashes of both, and check tries both."""
    new, old = words(s), old_words(s)
    return [new] if new == old else [new, old]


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
        for ws in tokenings(n):
            if ws:
                (single if len(ws) == 1 else phrases).add(h(ws))
    for f in files:
        if zipfile.is_zipfile(f):
            try:
                with zipfile.ZipFile(f) as z:
                    p = package_texts(z)
            except (zipfile.BadZipFile, zipfile.LargeZipFile, OSError, EOFError, NotImplementedError) as e:
                sys.exit(f"textguard: {f}: {e}")
            if p is None:
                sys.exit(f"textguard: {f}: no assets/ in it, and no base.apk or other .apk with one")
            print(f"textguard: {f}: {p['inks']} ink files, {p['tables']} string tables, {p['big']} entries over the limit skipped")
            for t, choice in p["lines"]:
                learn_line(t, single, phrases, runs, choice)
            for t in p["values"]:
                learn_runs(t, runs)
            for name in p["ids"]:
                learn_id(name, single, phrases)
            continue
        text = open(f, encoding="utf-8", errors="replace").read()
        for name in re.findall(r"(?m)^::\s*([^\[{\n]+)", text):
            learn_name(name, single)
        for link in re.findall(r"\[\[(.*?)\]\]", text):
            label = re.split(r"\||->", link)[0]
            learn_phrase(label, phrases)
        for line in text.splitlines():
            learn_runs(line, runs)
    path = guard_path()
    data = save({"single": single, "phrases": phrases, "runs": runs})
    print(f"textguard: {len(data['single'])} names, {len(data['phrases'])} choices, {len(data['runs'])} runs in {path}")


def learn_name(name, single):
    """Learns a passage's name, if it is long or has an underscore."""
    name = name.strip()
    if ("_" in name or len(name) >= 11) and not name.startswith("Story"):  # Story…: Twine's own
        for ws in tokenings(name.replace("_", "")):
            if ws:
                single.add(h(ws))


def learn_id(name, single, phrases):
    """Learns a knot's, stitch's, variable's or list's name from a
    package: as a passage's name, and, if it joins 2 to 13 words and has
    8 characters, as those words (north_road as "north road"), the way
    code and prose write it."""
    learn_name(name, single)
    for ws in tokenings(name):
        if "_" in name and 2 <= len(ws) <= 13 and len(name.strip()) >= 8:
            phrases.add(h(ws))


def learn_phrase(label, phrases):
    """Learns a choice's label, if it has 2 words or more and 10 characters."""
    for ws in tokenings(label):
        if len(ws) >= 2 and len(label.strip()) >= 10:
            phrases.add(h(ws))


def learn_runs(line, runs):
    for ws in tokenings(re.sub(r"<<.*?>>|\[\[.*?\]\]", " ", line)):
        for i in range(len(ws) - RUN + 1):
            runs.add(h(ws[i:i + RUN]))


def learn_line(text, single, phrases, runs, choice=False):
    """Learns a text from a package: each of its lines as a story's line,
    and, if it is a choice's label, whole, with and without a speaker's
    prefix, as a choice (hits finds a phrase of up to 13 words; a longer
    one is in runs). Other short lines are left out of the phrases, as a
    Twee story's are: whole, they are too often ordinary words."""
    for line in text.splitlines():
        learn_runs(line, runs)
        if not choice:
            continue
        for whole in {line, PREFIX.sub("", line, count=1)}:
            if len(words(whole)) <= 13 or len(old_words(whole)) <= 13:
                learn_phrase(whole, phrases)


def is_ink(b):
    """Reports whether b is compiled ink JSON, by its first bytes."""
    return re.match(rb'(\xef\xbb\xbf)?\s*\{\s*"inkVersion"', b) is not None


def ink_texts(node, texts, ids):
    """Adds to texts each run of text tokens ("^…") in the ink content
    node, as (text, choice), choice when it is built as a string ("str"
    to "/str"), as a choice's label is; and to ids the names of its
    containers and variables."""
    if isinstance(node, list):
        run, in_str = [], False
        for item in node:
            if isinstance(item, str) and item.startswith("^"):
                run.append(item[1:])
                continue
            if run:
                texts.append(("".join(run), in_str))
                run = []
            if item == "str":
                in_str = True
            elif item == "/str":
                in_str = False
            ink_texts(item, texts, ids)
        if run:
            texts.append(("".join(run), in_str))
        if node and isinstance(node[-1], dict):  # a container's named content
            ids.update(k for k, v in node[-1].items() if not k.startswith("#") and isinstance(v, list))
    elif isinstance(node, dict):
        for k, v in node.items():
            if k in ("VAR=", "VAR?", "temp=") and isinstance(v, str):
                ids.add(v)
            ink_texts(v, texts, ids)


def main_apk(z):
    """The APK in z that holds its app: base.apk, a bundle's
    splits/base-master.apk, or its only other top-level .apk but a
    config split's (as package.go's mainAPK)."""
    apks = []
    for n in z.namelist():
        if n.lower() in ("base.apk", "splits/base-master.apk"):
            return n
        lower = n.lower()
        split = (lower.startswith("config.") or lower.startswith("split_config.")) and lower.count(".") > 1
        if "/" not in n and lower.endswith(".apk") and not split:
            apks.append(n)
    return apks[0] if len(apks) == 1 else None


def package_texts(z):
    """The texts of a package zip's compiled ink and string tables in its
    assets/, or, if it has none, its main APK's (main_apk), read in
    memory, the APK as a stream: a dict of the ink's lines, the tables'
    values, the ink's names (ids), and the counts of ink files, string
    tables and entries skipped as over MAX_ENTRY; or None if it has no
    assets/ or APK."""
    if not any(n.startswith("assets/") for n in z.namelist()):
        apk = main_apk(z)
        if apk is None:
            return None
        z = zipfile.ZipFile(z.open(apk))
    lines, values, ids, inks, tables, big = [], [], set(), 0, 0, 0
    for info in z.infolist():
        if info.is_dir() or not info.filename.startswith("assets/") or not info.filename.lower().endswith(".json"):
            continue
        if info.file_size > MAX_ENTRY:
            big += 1
            continue
        b = z.read(info)
        try:
            doc = json.loads(b.decode("utf-8-sig", errors="replace"))
        except ValueError:
            continue
        if is_ink(b):
            inks += 1
            ink_texts(doc, lines, ids)
            lists = doc.get("listDefs") if isinstance(doc, dict) else None
            for name, items in (lists.items() if isinstance(lists, dict) else ()):
                ids.add(name)
                if isinstance(items, dict):
                    ids.update(items)
        elif isinstance(doc, dict) and len(doc) >= TABLE and all(isinstance(v, str) for v in doc.values()):
            tables += 1
            values.extend(doc.values())
    return {"lines": lines, "values": values, "ids": ids, "inks": inks, "tables": tables, "big": big}


def save(add):
    """Adds the hashes in add to the guard file, keeping what it held."""
    path = guard_path()
    os.makedirs(os.path.dirname(path), mode=0o700, exist_ok=True)
    old = json.load(open(path)) if os.path.exists(path) else {}
    data = {k: sorted(set(old.get(k, [])) | add.get(k, set())) for k in KINDS}
    with open(path, "w") as out:
        json.dump(data, out)
    os.chmod(path, 0o600)
    return data


def title(args):
    data = save({"titles": {h(ws) for t in args for ws in tokenings(t) if ws}})
    where = " and ".join(sorted(TITLE_FILES))
    print(f"textguard: {len(data['titles'])} titles allowed in {where}")


def hits(line, g, titles=False):
    """Reports whether line holds private text, split into words either
    way (tokenings); with titles, a game title the guard allows (and the
    words in it) is not counted."""
    return any(hits_words(ws, g, titles) for ws in tokenings(line))


def hits_words(ws, g, titles):
    """Reports whether the words ws hold private text (hits)."""
    skip = [False] * len(ws)
    if titles:
        for start in range(len(ws)):
            for end in range(start + 1, min(start + 13, len(ws)) + 1):
                if h(ws[start:end]) in g["titles"]:
                    skip[start:end] = [True] * (end - start)
    for start in range(len(ws)):
        if not skip[start] and h(ws[start:start + 1]) in g["single"]:
            return True
        run = slice(start, start + RUN)
        if start + RUN <= len(ws) and not all(skip[run]) and h(ws[run]) in g["runs"]:
            return True
        for end in range(start + 2, min(start + 13, len(ws)) + 1):
            if not all(skip[start:end]) and h(ws[start:end]) in g["phrases"]:
                return True
    return False


def is_licence(name, blob):
    """Reports whether blob, staged as name, is exactly a file of LICENCES."""
    return name in LICENCES and hashlib.sha256(blob).hexdigest() == LICENCES[name]


def staged(name):
    """The staged bytes of name, empty without one."""
    return subprocess.run(["git", "cat-file", "blob", ":" + name], capture_output=True).stdout


def licence_lines(name, blob, licence):
    """The numbers of the lines licence fills in blob, a staged page
    that LICENCE_IN names; none unless it is there whole."""
    before, found, _ = blob.partition(b"\n" + licence)
    if not found or not is_licence(LICENCE_IN.get(name), licence):
        return range(0)
    skip = len(before.split(b"\n"))
    return range(skip + 1, skip + len(licence.split(b"\n")))


def check(args):
    path = guard_path()
    if not os.path.exists(path):
        return 0
    g = {k: set(v) for k, v in json.load(open(path)).items()}
    g.setdefault("titles", set())
    found = []
    if args:  # a commit message
        for n, line in enumerate(open(args[0], encoding="utf-8", errors="replace"), 1):
            if not line.startswith("#") and hits(line, g):
                found.append(f"commit message line {n}")
    else:
        diff = subprocess.run(["git", "diff", "--cached", "-U0", "--no-color"], capture_output=True, text=True, check=True).stdout
        name, n, licence, inside = "", 0, False, range(0)
        for line in diff.splitlines():
            if line.startswith("+++ "):
                name = line[6:] if line.startswith("+++ b/") else line[4:]
                licence = name in LICENCES and is_licence(name, staged(name))
                inside = licence_lines(name, staged(name), staged(LICENCE_IN[name])) if name in LICENCE_IN else range(0)
            elif line.startswith("@@"):
                m = re.search(r"\+(\d+)", line)
                n = int(m.group(1)) if m else 0
            elif line.startswith("+"):
                if not licence and n not in inside and hits(line[1:], g, name in TITLE_FILES):
                    found.append(f"{name}:{n}")
                n += 1
    if found:
        print("textguard: private story text, refused:\n  " + "\n  ".join(found), file=sys.stderr)
        print("Replace it with invented text. Never commit past this with --no-verify.", file=sys.stderr)
        return 1
    return 0


def selftest():
    """Builds a guard from an invented package, as a zip and as a zip
    holding its APK, and checks what it refuses. Uses a guard file of its
    own, in a folder it removes."""
    ink = {"inkVersion": 21, "root": [[
        "ev", "str", "^Alice = ", "^Pickled kites ahoy", "/str", "/ev", {"flg": 20, "*": ".^.c"},
        "^Alice = Fine thanks", "\n",
        "^Bob = The lanterns in the orchard are lit", "\n",
        "^Bob = Фонари в старом саду горят всю ночь", "\n",
        "ev", "str", "^Alice = Über die Brücke zum Bäcker", "/str", "/ev", {"flg": 20, "*": ".^.c"},
        {"VAR?": "lantern_count"}, "done",
        {"orchard_gate": [["^Alice = Meet me at the old mill", "\n", None]], "#f": 1}],
        "done", None], "listDefs": {"Kite_colours": {"sky_blue_tail": 1, "red": 2}}}
    table = {f"key{i}": f"Entry number {i}" for i in range(TABLE - 1)} | {"away": "Alice is out walking her kite"}
    small = {f"small{i}": "Bob paints a blue boat today" for i in range(TABLE - 1)}
    mixed = {f"mixed{i}": "Bob paints a red boat today" for i in range(TABLE)} | {"n": 3}
    plain = {"root": ["^Bob sings by the quiet river"]}

    def assets(z):
        z.writestr("assets/story.json", b"\xef\xbb\xbf \n" + json.dumps(ink).encode())
        z.writestr("assets/strings.json", json.dumps(table))
        z.writestr("assets/small.json", json.dumps(small))
        z.writestr("assets/mixed.json", json.dumps(mixed))
        z.writestr("assets/plain.json", json.dumps(plain))
        z.writestr("assets/broken.json", "{not json")

    cases = {
        "She said pickled kites ahoy to me": True,  # a choice's label, whole, without its prefix
        "Alice = Pickled kites ahoy": True,
        "Fine thanks": False,  # a short line that is not a choice: not a phrase
        "Goodbye": False,
        "the lanterns in the orchard are lit tonight": True,  # a run of 5
        "Alice said meet me at the old mill": True,  # a run in a knot
        "orchardgate": True,  # a knot's name
        "orchard_gate": True,  # as code writes it
        "-> orchard_gate": True,
        "lanterncount": True,  # a variable's name
        "lantern_count": True,
        "kite_colours": True,  # a list's name
        "kitecolours": True,
        "sky_blue_tail": True,  # a list's item
        "Alice is out walking her kite": True,  # a string table's value, a run of 5
        "Entry number 7": False,  # a short table value: not a phrase
        "Bob = Entry number 7": False,
        "Bob paints a blue boat today": False,  # under 50 strings: no table
        "Bob paints a red boat today": False,  # not all strings: no table
        "Bob sings by the quiet river": False,  # no inkVersion: not ink
        "Все знают: фонари в старом саду горят": True,  # a run of 5 in Cyrillic
        "ФОНАРИ В СТАРОМ САДУ ГОРЯТ": True,
        "Фонари горят": False,  # under 5 words, not a choice
        "Собака спит в старом доме у реки": False,  # other Cyrillic words
        "Sie rief: über die Brücke zum Bäcker!": True,  # an accented choice, whole
        "ÜBER DIE BRÜCKE ZUM BÄCKER": True,
        unicodedata.normalize("NFD", "über die Brücke zum Bäcker"): True,  # accents as combining marks
        "über den Fluss zum Bäcker": False,
        "Зоряна машет": True,  # a --word in Cyrillic
    }
    saved = os.environ.get("STORYENGINE_TEXTGUARD")
    failed = []
    with tempfile.TemporaryDirectory() as tmp:
        try:
            pkg = io.BytesIO()
            with zipfile.ZipFile(pkg, "w") as z:
                assets(z)
            bundle = io.BytesIO()
            with zipfile.ZipFile(bundle, "w") as z:
                z.writestr("config.en.apk", b"")
                z.writestr("base.apk", pkg.getvalue())
            for kind, b in (("package", pkg.getvalue()), ("zip of APKs", bundle.getvalue())):
                os.environ["STORYENGINE_TEXTGUARD"] = os.path.join(tmp, kind, "guard.json")
                path = os.path.join(tmp, kind + ".zip")
                with open(path, "wb") as out:
                    out.write(b)
                with contextlib.redirect_stdout(io.StringIO()):
                    build([path, "--word", "Zanzibarra", "--word", "Зоряна"])
                for text, refused in cases.items() | {("Zanzibarra waves", True)}:
                    msg = os.path.join(tmp, "msg")
                    with open(msg, "w") as out:
                        out.write(f"Fix the parser\n\n{text}\n")
                    with contextlib.redirect_stderr(io.StringIO()):
                        got = check([msg]) == 1
                    if got != refused:
                        failed.append(f"{kind}: {text!r} {'passed' if refused else 'refused'}")
            # A guard built before words() was Unicode holds hashes of
            # old_words() only: they still refuse what they did.
            old = os.path.join(tmp, "old", "guard.json")
            os.environ["STORYENGINE_TEXTGUARD"] = old
            line = "Bob trägt den grünen Mantel heute Abend"
            ws = old_words(line)
            save({"runs": {h(ws[i:i + RUN]) for i in range(len(ws) - RUN + 1)}, "single": {h(["zanzibarra"])}})
            for text, refused in (("Er sagt: Bob trägt den grünen Mantel heute", True), ("Zanzibarra waves", True),
                                  ("Bob trägt den roten Hut", False)):
                msg = os.path.join(tmp, "msg")
                with open(msg, "w") as out:
                    out.write(f"Fix the parser\n\n{text}\n")
                with contextlib.redirect_stderr(io.StringIO()):
                    got = check([msg]) == 1
                if got != refused:
                    failed.append(f"old guard: {text!r} {'passed' if refused else 'refused'}")
            os.environ["STORYENGINE_TEXTGUARD"] = os.path.join(tmp, "none", "guard.json")
            with zipfile.ZipFile(io.BytesIO(b"PK\x05\x06" + bytes(18))) as z:
                if package_texts(z) is not None:
                    failed.append("a zip with neither assets/ nor an APK was read")
            for name, inner in (("not a zip", b"not a zip"), ("empty", b"")):
                path = os.path.join(tmp, "bad.zip")
                with zipfile.ZipFile(path, "w") as z:
                    z.writestr("base.apk", inner)
                try:
                    with contextlib.redirect_stdout(io.StringIO()):
                        build([path])
                    failed.append(f"a base.apk that is {name} was read")
                except SystemExit as e:
                    if not str(e.code).startswith(f"textguard: {path}: "):
                        failed.append(f"a base.apk that is {name}: {e.code!r}")
            name = next(iter(LICENCES))
            blob = subprocess.run(["git", "cat-file", "blob", ":" + name], capture_output=True, check=True).stdout
            if not is_licence(name, blob) or is_licence(name, blob + b"x") or is_licence("web/other.txt", blob):
                failed.append("LICENCES: wrong file passed, or right one refused")
            page, whole = next(iter(LICENCE_IN)), b"one\ntwo\n" + blob + b"end\n"
            size = blob.count(b"\n")
            if licence_lines(page, whole, blob) != range(3, 3 + size):
                failed.append("LICENCE_IN: wrong lines passed")
            if licence_lines(page, whole.replace(b"PERMISSION", b"PERMIT", 1), blob) or licence_lines("web/other.html", whole, blob) \
                    or licence_lines(page, whole + b"x", blob + b"x"):
                failed.append("LICENCE_IN: changed words or another file passed")
            path = os.path.join(tmp, "big.zip")
            with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
                z.writestr("assets/big.json", b" " * (MAX_ENTRY + 1))
            with zipfile.ZipFile(path) as z:
                if package_texts(z)["big"] != 1:
                    failed.append("an entry over the limit was not skipped")
        finally:
            if saved is None:
                os.environ.pop("STORYENGINE_TEXTGUARD", None)
            else:
                os.environ["STORYENGINE_TEXTGUARD"] = saved
    if failed:
        print("textguard selftest failed:\n  " + "\n  ".join(failed), file=sys.stderr)
        return 1
    print("textguard selftest: ok")
    return 0


if __name__ == "__main__":
    cmd, rest = (sys.argv[1], sys.argv[2:]) if len(sys.argv) > 1 else ("", [])
    if cmd == "build" and rest:
        build(rest)
    elif cmd == "title" and rest:
        title(rest)
    elif cmd == "check":
        sys.exit(check(rest))
    elif cmd == "selftest" and not rest:
        sys.exit(selftest())
    else:
        print(__doc__, file=sys.stderr)
        sys.exit(2)
