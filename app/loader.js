// pin-go.app/app: download Pingo's WebAssembly build, unpack it and run it.
// The app draws itself into #giowindow; this script only shows progress
// until it appears, and explains what went wrong if it cannot start.

(function () {
  const $ = (id) => document.getElementById(id);
  const loader = $("loader"), bar = $("bar"), fill = bar.firstElementChild;

  function fail(title, detail) {
    $("title").textContent = title;
    $("title").classList.add("err");
    $("detail").textContent = detail;
    bar.hidden = true;
    $("count").hidden = true;
    $("reload").hidden = false;
  }

  if (typeof WebAssembly !== "object" || typeof Go !== "function") {
    fail("This browser can't run Pingo", "It needs WebAssembly, which current Chrome, Edge, Firefox and Safari all support. The desktop app works everywhere.");
    $("reload").hidden = true;
    return;
  }

  // Pingo draws with WebGL. Without it the page would stay blank, so say so.
  const probe = document.createElement("canvas");
  if (!(probe.getContext("webgl2") || probe.getContext("webgl"))) {
    fail("Pingo needs WebGL", "Your browser has WebGL turned off or blocked (often hardware acceleration is disabled in its settings). Turn it on and reload, or use the desktop app.");
    return;
  }

  // Hide the loader once the app has put its canvas on the page.
  new MutationObserver(function (_, obs) {
    if (!$("giowindow").querySelector("canvas")) return;
    obs.disconnect();
    requestAnimationFrame(() => requestAnimationFrame(() => {
      loader.classList.add("gone");
      setTimeout(() => loader.remove(), 400);
    }));
  }).observe($("giowindow"), { childList: true });

  const mb = (n) => (n / 1048576).toFixed(1) + " MB";

  async function fetchWithProgress(url) {
    const res = await fetch(url);
    if (!res.ok) throw new Error("download failed (HTTP " + res.status + ")");
    const total = Number(res.headers.get("Content-Length")) || 0;
    if (!res.body) return new Uint8Array(await res.arrayBuffer());

    const reader = res.body.getReader();
    const chunks = [];
    let got = 0;
    if (total) bar.classList.remove("busy");
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      chunks.push(value);
      got += value.length;
      // If the server compressed it again, the browser unpacks it and
      // the count outgrows Content-Length: fall back to a busy bar.
      if (total && got <= total) {
        fill.style.width = (100 * got / total).toFixed(1) + "%";
        $("count").textContent = mb(got) + " of " + mb(total);
      } else {
        bar.classList.add("busy");
        $("count").textContent = mb(got);
      }
    }
    const bytes = new Uint8Array(got);
    let off = 0;
    for (const c of chunks) { bytes.set(c, off); off += c.length; }
    return bytes;
  }

  async function gunzip(bytes) {
    // Already plain WebAssembly ("\0asm") if a server undid the gzip for us.
    if (bytes[0] === 0x00 && bytes[1] === 0x61 && bytes[2] === 0x73 && bytes[3] === 0x6d) return bytes;
    if (typeof DecompressionStream !== "function") {
      throw new Error("this browser is too old to unpack the app (no DecompressionStream)");
    }
    const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
    return new Uint8Array(await new Response(stream).arrayBuffer());
  }

  async function start() {
    $("small").hidden = true;
    bar.hidden = false;
    $("count").hidden = false;
    try {
      const packed = await fetchWithProgress("pingo.wasm.gz");
      bar.classList.add("busy");
      $("count").textContent = "Starting…";
      const wasm = await gunzip(packed);
      const go = new Go();
      const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
      await go.run(instance);
      // go.run only returns if the program exits, which Pingo never does
      // on its own: treat it as a crash.
      loader.classList.remove("gone");
      if (!document.body.contains(loader)) document.body.appendChild(loader);
      fail("Pingo stopped unexpectedly", "Reload to start it again. The browser console has the details.");
    } catch (err) {
      console.error(err);
      fail("Pingo couldn't start", String(err && err.message || err) + ". Reload to retry, or use the desktop app.");
    }
  }

  // Phones and small screens: ask before spending 6 MB of data.
  const small = window.matchMedia("(max-width: 820px), (pointer: coarse) and (max-width: 1100px)").matches;
  if (small) {
    $("title").textContent = "Pingo works best on a bigger screen";
    $("detail").textContent = "";
    bar.hidden = true;
    $("count").hidden = true;
    $("small").hidden = false;
    $("anyway").addEventListener("click", function () {
      $("title").textContent = "Loading Pingo…";
      start();
    });
  } else {
    start();
  }
})();
