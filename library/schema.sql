-- The stories library's database (Cloudflare D1). Times are in milliseconds.
-- One made before there was "app": ALTER TABLE stories ADD COLUMN app TEXT; ALTER TABLE uploads ADD COLUMN app TEXT;
CREATE TABLE IF NOT EXISTS stories (
  id TEXT PRIMARY KEY,
  key TEXT NOT NULL,                 -- SHA-256 of the author's public key
  status TEXT NOT NULL,              -- wait (nothing uploaded yet), live, hidden, deleted
  listed INTEGER NOT NULL DEFAULT 0, -- shown in the index: the owner has approved this version
  title TEXT NOT NULL DEFAULT '', author TEXT NOT NULL DEFAULT '', about TEXT NOT NULL DEFAULT '', langs TEXT NOT NULL DEFAULT '',
  genre TEXT NOT NULL DEFAULT '', tags TEXT NOT NULL DEFAULT '', -- one of the genres in site/library.js; the tags with commas between them
  sha TEXT NOT NULL DEFAULT '', file INTEGER NOT NULL DEFAULT 0, size INTEGER NOT NULL DEFAULT 0, cover BLOB,
  made INTEGER NOT NULL, changed INTEGER NOT NULL,
  -- file: the zip is ID/file in the bucket. It is the time of the request that sent it, so that no two versions share one
  signed INTEGER NOT NULL,           -- the time in the last signed request: an older one is refused
  app TEXT                           -- JSON: the Android app its author made of it (site/apk.js), all but the app itself
);
CREATE UNIQUE INDEX IF NOT EXISTS stories_once ON stories (key, made);
CREATE INDEX IF NOT EXISTS stories_index ON stories (listed, status, changed);
-- what can be uploaded: made by a signed request, used up by the upload
CREATE TABLE IF NOT EXISTS uploads (
  id TEXT PRIMARY KEY, sha TEXT NOT NULL, size INTEGER NOT NULL, signed INTEGER NOT NULL, tries INTEGER NOT NULL DEFAULT 0,
  title TEXT NOT NULL, author TEXT NOT NULL, about TEXT NOT NULL, langs TEXT NOT NULL, genre TEXT NOT NULL, tags TEXT NOT NULL, cover BLOB, app TEXT
);
CREATE TABLE IF NOT EXISTS keys (key TEXT PRIMARY KEY, blocked INTEGER NOT NULL DEFAULT 0, trusted INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS reports (id TEXT NOT NULL, who TEXT NOT NULL, reason TEXT NOT NULL, words TEXT NOT NULL, at INTEGER NOT NULL, PRIMARY KEY (id, who));
-- how often an address did something today (who: a salted hash that changes every day)
CREATE TABLE IF NOT EXISTS hits (day INTEGER NOT NULL, who TEXT NOT NULL, what TEXT NOT NULL, n INTEGER NOT NULL, PRIMARY KEY (day, who, what));
