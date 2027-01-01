// Put at the end of app.js for the test in the simulator: says on the page how iOS is asked to play the page's sounds.
addEventListener("load", () => {
  const p = document.body.appendChild(document.createElement("p"));
  p.style.cssText = "position:fixed;z-index:9;left:8px;top:45%;margin:0;font-size:11px;color:#f80;pointer-events:none";
  setInterval(() => { p.textContent = "sounds " + (navigator.audioSession ? navigator.audioSession.type : "unknown"); }, 1000);
});
