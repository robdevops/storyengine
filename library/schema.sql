-- The stories library's database (Cloudflare D1). Times are in milliseconds.
-- One made before there was "app": ALTER TABLE stories ADD COLUMN app TEXT; ALTER TABLE uploads ADD COLUMN app TEXT;
-- One made before there was "unlisted": ALTER TABLE stories ADD COLUMN unlisted INTEGER NOT NULL DEFAULT 0; ALTER TABLE uploads ADD COLUMN unlisted INTEGER NOT NULL DEFAULT 0;
-- One made before there was "support": ALTER TABLE stories ADD COLUMN support TEXT; ALTER TABLE uploads ADD COLUMN support TEXT;
-- One made before there was "adult": ALTER TABLE stories ADD COLUMN adult INTEGER NOT NULL DEFAULT 0;
-- One made before there was "words": ALTER TABLE stories ADD COLUMN words TEXT NOT NULL DEFAULT ''; UPDATE stories SET words = LOWER(title || char(10) || tags);
-- One whose "boxes" were made before they had "app": ALTER TABLE boxes ADD COLUMN app INTEGER NOT NULL DEFAULT 0;
-- One whose "boxes" were made before they had "name": ALTER TABLE boxes ADD COLUMN name TEXT NOT NULL DEFAULT '';
-- One whose "boxes" and "lent" were made before they had "synced" and "maker": ALTER TABLE boxes ADD COLUMN synced INTEGER NOT NULL DEFAULT 0; ALTER TABLE lent ADD COLUMN maker TEXT NOT NULL DEFAULT '';
-- One whose "keys" were made before they had "name": ALTER TABLE keys ADD COLUMN name TEXT NOT NULL DEFAULT '';
-- One whose "keys" were made before they had "links": ALTER TABLE keys ADD COLUMN links TEXT; ALTER TABLE keys ADD COLUMN support TEXT; and each key needs its name in "names" (library/README.md).
-- One whose "keys" were made before they had "alone": ALTER TABLE keys ADD COLUMN alone INTEGER NOT NULL DEFAULT 0;
-- One made before there was "others": ALTER TABLE uploads ADD COLUMN others TEXT;
-- One made before there was "ends": ALTER TABLE stories ADD COLUMN ends INTEGER NOT NULL DEFAULT 0; then the table and the index of that name.
-- One made before there was "apps": that table, then INSERT OR IGNORE INTO apps SELECT app ->> 'id', id, key FROM stories WHERE app IS NOT NULL ORDER BY changed DESC;
-- One made before there was "versions": first that table, then the new worker.js, then the trigger, as an older worker.js deletes the files it would name.
CREATE TABLE IF NOT EXISTS stories (
  id TEXT PRIMARY KEY,
  key TEXT NOT NULL,                 -- SHA-256 of the author's public key
  status TEXT NOT NULL,              -- wait (nothing uploaded yet), live, hidden, deleted
  listed INTEGER NOT NULL DEFAULT 0, -- shown in the index: 1 the owner has approved this version, 2 they haven't seen it yet (AUTO_APPROVE), 0 no, -1 no, as they or its readers' reports took it down
  title TEXT NOT NULL DEFAULT '', author TEXT NOT NULL DEFAULT '', about TEXT NOT NULL DEFAULT '', langs TEXT NOT NULL DEFAULT '',
  genre TEXT NOT NULL DEFAULT '', tags TEXT NOT NULL DEFAULT '', -- one of the genres in site/library.js; the tags with commas between them
  sha TEXT NOT NULL DEFAULT '', file INTEGER NOT NULL DEFAULT 0, size INTEGER NOT NULL DEFAULT 0, cover BLOB,
  made INTEGER NOT NULL, changed INTEGER NOT NULL,
  -- file: the zip is ID/file in the bucket. It is the time of the request that sent it, so that no two versions share one
  signed INTEGER NOT NULL,           -- the time in the last signed request: an older one is refused
  app TEXT,                          -- JSON: the Android app its author made of it (site/apk.js), all but the app itself
  unlisted INTEGER NOT NULL DEFAULT 0, -- its author wants it found by its link alone: never in the index, approved or not
  support TEXT,                      -- JSON: where its author takes donations, a list of {label, to}, or the only one, "to" an https link or a wallet's address
  adult INTEGER NOT NULL DEFAULT 0,  -- the owner marked it as adult: its genre stays that, whatever an update says
  words TEXT NOT NULL DEFAULT '',    -- the title and the tags as they are searched: small letters, no accents
  ends INTEGER NOT NULL DEFAULT 0    -- how often readers got to an ending that isn't an early one: what Top goes by (ending, in worker.js)
);
CREATE UNIQUE INDEX IF NOT EXISTS stories_once ON stories (key, made);
CREATE INDEX IF NOT EXISTS stories_index ON stories (listed, status, changed);
CREATE INDEX IF NOT EXISTS stories_top ON stories (ends, changed, id);
-- counters of the endings that readers of a story got to, by how many choices they had made
CREATE TABLE IF NOT EXISTS ends (story TEXT NOT NULL, picks INTEGER NOT NULL, n INTEGER NOT NULL, PRIMARY KEY (story, picks)) WITHOUT ROWID;
-- which story each published Android app holds, by the app's id, and that story's author: what the app tells of its endings counts for it
CREATE TABLE IF NOT EXISTS apps (app TEXT PRIMARY KEY, story TEXT NOT NULL, key TEXT NOT NULL) WITHOUT ROWID;
-- who else made a story, as its author says: nth is their place in the list. -1 once the author took them off. yes 0: they were asked, and nobody else sees it until they accept and it is 1. Below 0, they said no, and aren't asked again
CREATE TABLE IF NOT EXISTS coauthors (story TEXT NOT NULL, key TEXT NOT NULL, nth INTEGER NOT NULL, yes INTEGER NOT NULL DEFAULT 0, made INTEGER NOT NULL, PRIMARY KEY (story, key)) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS coauthors_key ON coauthors (key);
-- How a story was before, for its author to go back to (sift, in worker.js, says which are kept). file: in the bucket like that of a story,
-- and one file can be in several of these, as new words alone make one too. since, until: when it was what readers saw
CREATE TABLE IF NOT EXISTS versions (
  id TEXT NOT NULL, until INTEGER NOT NULL, since INTEGER NOT NULL, file INTEGER NOT NULL, sha TEXT NOT NULL, size INTEGER NOT NULL,
  title TEXT NOT NULL, author TEXT NOT NULL, about TEXT NOT NULL, langs TEXT NOT NULL, genre TEXT NOT NULL, tags TEXT NOT NULL, words TEXT NOT NULL, cover BLOB, app TEXT, unlisted INTEGER NOT NULL, support TEXT, status TEXT NOT NULL, -- status: live, or hidden by the owner or by reports
  PRIMARY KEY (id, until)
);
CREATE TRIGGER IF NOT EXISTS stories_versions AFTER UPDATE ON stories WHEN OLD.file > 0 AND NEW.changed <> OLD.changed BEGIN
  INSERT OR REPLACE INTO versions (id, until, since, file, sha, size, title, author, about, langs, genre, tags, words, cover, app, unlisted, support, status)
  VALUES (OLD.id, NEW.changed, OLD.changed, OLD.file, OLD.sha, OLD.size, OLD.title, OLD.author, OLD.about, OLD.langs, OLD.genre, OLD.tags, OLD.words, OLD.cover, OLD.app, OLD.unlisted, OLD.support, OLD.status);
END;
-- what can be uploaded: made by a signed request, used up by the upload
CREATE TABLE IF NOT EXISTS uploads (
  id TEXT PRIMARY KEY, sha TEXT NOT NULL, size INTEGER NOT NULL, signed INTEGER NOT NULL, tries INTEGER NOT NULL DEFAULT 0,
  title TEXT NOT NULL, author TEXT NOT NULL, about TEXT NOT NULL, langs TEXT NOT NULL, genre TEXT NOT NULL, tags TEXT NOT NULL, cover BLOB, app TEXT,
  unlisted INTEGER NOT NULL DEFAULT 0, support TEXT, others TEXT
);
-- blocked: by the owner. name: what its author is called, on all their stories. links and support, as JSON lists of {label, to}: their page's links, and where they take donations for any story without its own
CREATE TABLE IF NOT EXISTS keys (key TEXT PRIMARY KEY, blocked INTEGER NOT NULL DEFAULT 0, trusted INTEGER NOT NULL DEFAULT 0, name TEXT NOT NULL DEFAULT '', links TEXT, support TEXT, alone INTEGER NOT NULL DEFAULT 0);
-- the names authors have and had, each by its mark (markOf, in worker.js), so that no two have the same one, and links to an old one still work
CREATE TABLE IF NOT EXISTS names (name TEXT PRIMARY KEY, key TEXT NOT NULL, made INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS names_key ON names (key);
-- what an author's browser locked (site/passkey.js), which nobody here can open. app 0: the author's key, locked by a passkey of theirs, whose secret
-- id is made of. app 1: the key of an Android app of theirs, locked by the author's key. name: the device a passkey was made on, locked the same way
CREATE TABLE IF NOT EXISTS boxes (id TEXT PRIMARY KEY, key TEXT NOT NULL, box TEXT NOT NULL, made INTEGER NOT NULL, app INTEGER NOT NULL DEFAULT 0, name TEXT NOT NULL DEFAULT '',
  synced INTEGER NOT NULL DEFAULT 0); -- synced: the author's iCloud or Google account, say, keeps this passkey, so that it outlives the device
CREATE INDEX IF NOT EXISTS boxes_key ON boxes (key);
-- an author's key on its way to another device of theirs, locked by what is in the link: one at a time, for ten minutes, and gone once it is fetched
CREATE TABLE IF NOT EXISTS lent (key TEXT PRIMARY KEY, id TEXT NOT NULL UNIQUE, box TEXT NOT NULL, made INTEGER NOT NULL, maker TEXT NOT NULL DEFAULT ''); -- maker: a mark of the passkey that made it
-- the stories in an author's editor (site/drafts.js), which only they can read: all but the sizes and times is locked by their key. id: made in the editor, the same on all
-- their devices. rev: one more at each change, so that a device which didn't know of the last one replaces nothing. head: its title and such. files: the names of its files, as JSON.
-- gone: when its author deleted it. It can be brought back for 30 days; then only this row stays, so that no device sends it again
CREATE TABLE IF NOT EXISTS drafts (key TEXT NOT NULL, id TEXT NOT NULL, rev INTEGER NOT NULL, changed INTEGER NOT NULL, gone INTEGER NOT NULL DEFAULT 0, head TEXT NOT NULL, files TEXT NOT NULL, PRIMARY KEY (key, id));
-- those files. Their name is the SHA-256 of what is in them, and several drafts of an author can have the same one. ready 0: it is still on its way. In the bucket: drafts/KEY/NAME.MADE
CREATE TABLE IF NOT EXISTS bits (key TEXT NOT NULL, name TEXT NOT NULL, size INTEGER NOT NULL, made INTEGER NOT NULL, ready INTEGER NOT NULL DEFAULT 0, tries INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (key, name));
-- Test mode: the links an author gave to test readers of a story. id: what is in the link, a secret that nobody guesses. ended: when its author turned it off
CREATE TABLE IF NOT EXISTS testers (id TEXT PRIMARY KEY, story TEXT NOT NULL, key TEXT NOT NULL, name TEXT NOT NULL, made INTEGER NOT NULL, ended INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS testers_story ON testers (story);
CREATE INDEX IF NOT EXISTS testers_key ON testers (key);
-- the notes that came by them. id: made by the player. body: JSON, the note and the message it is on. done: when the author was done with it; a month later it goes
CREATE TABLE IF NOT EXISTS jots (tester TEXT NOT NULL, id TEXT NOT NULL, body TEXT NOT NULL, made INTEGER NOT NULL, changed INTEGER NOT NULL, done INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (tester, id));
CREATE TABLE IF NOT EXISTS reports (id TEXT NOT NULL, who TEXT NOT NULL, reason TEXT NOT NULL, words TEXT NOT NULL, at INTEGER NOT NULL, PRIMARY KEY (id, who));
-- how often an address did something today; "end ID": the most choices it made on the way to an ending of that story (who: a salted hash that changes every day)
CREATE TABLE IF NOT EXISTS hits (day INTEGER NOT NULL, who TEXT NOT NULL, what TEXT NOT NULL, n INTEGER NOT NULL, PRIMARY KEY (day, who, what));
