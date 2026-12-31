// Put at the end of app.js for the test in the simulator: a picture for the story's notifications, an orange square. The app
// has none otherwise, as an app made for one story shows its icon on them anyway.
(() => {
  const c = document.createElement("canvas"), g = c.getContext("2d");
  c.width = c.height = 168;
  g.fillStyle = "#ff9d4d";
  g.fillRect(0, 0, 168, 168);
  window.STORY_APP.picture(c.toDataURL());
  window.STORY_APP.picture = () => {}; // (the player says it has none, as it starts)
})();
