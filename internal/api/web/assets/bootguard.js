// Boot guard: the one failure nothing else on the page can see.
//
// The application is a single module graph. If any module in it fails to
// load — a 429 mid page load, a 404 after a botched deploy — the import
// rejects, app.js never evaluates, and nothing left on the page can say so:
// the hud that would show the error is itself part of the dead graph. A
// failure with no message reads as an empty map, and an empty map reads as
// "there is nothing here", which is the worst of all the ways it can be
// wrong.
//
// So the guard is a separate module entry with its own <script> tag, which
// survives whatever killed app.js. It waits for the mark app.js leaves the
// moment its graph has loaded, and when the mark does not arrive it says so
// in the same two channels the app uses for its own errors: the visible hud
// line and the screen reader's announce.
//
// Eight seconds is generous — the modules are served by the same origin that
// just served the page — and short enough that a visitor is told what
// happened before giving up and closing the tab.

const BOOT_TIMEOUT_MS = 8000;

const count = document.getElementById("hudCount");
const live = document.getElementById("announce");

const MESSAGE = "The map could not start. Reload the page.";

setTimeout(() => {
	if (window.museumAppBooted) return;

	// hud.js has not run, so the line is written the way hud.failed() writes
	// it: a span with the app's own "hud__bad" class, which app.css colours
	// without needing any of the dead graph. Writing into #hudCount is what
	// unhides the hud panel; writing into the panel itself would leave it
	// hidden by its :has(:empty) rule.
	const span = document.createElement("span");
	span.className = "hud__bad";
	span.textContent = MESSAGE;
	count.append(span);
	live.textContent = MESSAGE;
}, BOOT_TIMEOUT_MS);