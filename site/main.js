// pin-go.app: pick the download for the visitor's system, and load the
// YouTube player only when asked.

(function () {
  const ua = navigator.userAgent;
  const platform = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || "";
  const arm = /arm|aarch64/i.test(ua + " " + platform);

  let os = null, label = null;
  if (/android|iphone|ipad|ipod/i.test(ua)) {
    os = null; // phones and tablets: show all desktop downloads
  } else if (/win/i.test(platform) || /windows/i.test(ua)) {
    os = arm ? "windows-arm64" : "windows-amd64"; label = "Windows";
  } else if (/mac/i.test(platform) || /mac os x/i.test(ua)) {
    os = "macos"; label = "macOS";
  } else if (/linux/i.test(platform) || /linux/i.test(ua)) {
    os = arm ? "linux-arm64" : "linux-amd64"; label = "Linux";
  }

  if (os) {
    const link = document.querySelector('.dl[data-os="' + os + '"]');
    const main = document.getElementById("dl-main");
    if (link && main) {
      link.classList.add("mine");
      main.href = link.href;
      main.textContent = "Download for " + label;
      const note = document.getElementById("dl-note");
      if (note) {
        note.innerHTML = 'Free · MIT licensed · no account, no tracking · <a href="#download">other systems</a>';
      }
    }
  }

  // Click-to-load video: nothing is fetched from YouTube until play.
  document.querySelectorAll(".video[data-id]").forEach(function (box) {
    const btn = box.querySelector(".play");
    btn.addEventListener("click", function () {
      const iframe = document.createElement("iframe");
      iframe.src = "https://www.youtube-nocookie.com/embed/" + box.dataset.id + "?autoplay=1&rel=0";
      iframe.title = "Pingo walkthrough";
      iframe.allow = "autoplay; encrypted-media; picture-in-picture; fullscreen";
      iframe.allowFullscreen = true;
      iframe.referrerPolicy = "strict-origin-when-cross-origin";
      box.replaceChildren(iframe);
    });
  });
})();
