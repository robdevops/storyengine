/* Puts the phone of web/phone.html into a cut player (scripts/storyonly.js), for a story that is hosted: on a wide
   screen the player is then shown in it. */
"use strict";
const fs = require("fs"), path = require("path"), { strip } = require("./strip.js");

function inPhone(player, from = path.join(__dirname, "../web/phone.html")) {
  const at = "\n<script>\n", n = player.lastIndexOf(at), phone = strip(fs.readFileSync(from, "utf8")).replace(/^\n/, "");
  if (n < 0 || !player.includes("campfirePhone")) throw new Error("web/player.html's code is not where it was");
  return player.slice(0, n + 1) + phone + player.slice(n + 1);
}

module.exports = { inPhone };
