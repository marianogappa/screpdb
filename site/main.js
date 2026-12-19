(function () {
  "use strict";

  var LOCALE_KEY = "screpdb_site_locale";
  var SUPPORTED = ["en", "ko"];

  function normalizeLocale(value) {
    var base = String(value || "").trim().toLowerCase().split(/[-_]/)[0];
    return SUPPORTED.indexOf(base) >= 0 ? base : null;
  }

  function readStoredLocale() {
    try { return localStorage.getItem(LOCALE_KEY); } catch (e) { return null; }
  }

  function writeStoredLocale(locale) {
    try { localStorage.setItem(LOCALE_KEY, locale); } catch (e) {}
  }

  function detectLocale() {
    var fromQuery = normalizeLocale(new URLSearchParams(location.search).get("lang"));
    if (fromQuery) return fromQuery;
    var stored = normalizeLocale(readStoredLocale());
    if (stored) return stored;
    var languages = navigator.languages || [navigator.language];
    for (var i = 0; i < languages.length; i++) {
      var match = normalizeLocale(languages[i]);
      if (match) return match;
    }
    return "en";
  }

  function detectOS() {
    var ua = navigator.userAgent || "";
    var platform = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || "";
    if (/Android|iPhone|iPad|iPod/i.test(ua)) return "mobile";
    if (/Win/i.test(platform) || /Windows/i.test(ua)) return "windows";
    if (/Mac/i.test(platform) || /Mac OS X/i.test(ua)) return "macos";
    if (/Linux|X11|CrOS/i.test(platform + ua)) return "linux";
    return "unknown";
  }

  var reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var english = {};
  var englishAttr = {};
  var locale = detectLocale();
  var os = detectOS();
  var releaseTag = null;

  function t(key, params) {
    var dict = locale === "ko" ? window.SCREPDB_KO : window.SCREPDB_EN;
    var text = dict[key] || window.SCREPDB_EN[key] || english[key] || key;
    return text.replace(/\{(\w+)\}/g, function (whole, name) { return params && params[name] != null ? params[name] : whole; });
  }

  function translateAttr(attr, dataAttr) {
    document.querySelectorAll("[" + dataAttr + "]").forEach(function (el) {
      var key = el.getAttribute(dataAttr);
      if (!(key in englishAttr)) englishAttr[key] = el.getAttribute(attr);
      el.setAttribute(attr, locale === "ko" ? window.SCREPDB_KO[key] || englishAttr[key] : englishAttr[key]);
    });
  }

  function track(name, params) {
    if (typeof window.gtag === "function") window.gtag("event", name, params || {});
  }

  document.addEventListener("click", function (e) {
    var a = e.target.closest && e.target.closest("a");
    if (a && /\/releases\/latest\/download\//.test(a.href)) track("download", { file: a.href.split("/").pop() });
  });

  function markExternalLinks() {
    document.querySelectorAll('a[href^="http"]').forEach(function (a) {
      if (/\/releases\/latest\/download\//.test(a.href)) return;
      a.target = "_blank";
      a.rel = "noopener";
      a.classList.add("ext");
    });
  }

  var storyManifest = {};

  function applyVersion() {
    if (!releaseTag) return;
    document.getElementById("version-fact").textContent = t("fact.version", { v: releaseTag });
    document.querySelectorAll("[data-i18n-v]").forEach(function (el) {
      el.textContent = t(el.getAttribute("data-i18n-v"), { v: releaseTag });
    });
  }

  function placeRings() {
    document.querySelectorAll(".path-shot[data-step]").forEach(function (figure) {
      var old = figure.querySelector(".hl");
      if (old) old.remove();
      var step = figure.getAttribute("data-step");
      var entry = storyManifest[locale === "ko" ? step + ".ko" : step] || storyManifest[step];
      var hl = entry && entry.highlight;
      if (!hl) return;
      var ring = document.createElement("span");
      ring.className = "hl";
      ring.setAttribute("aria-hidden", "true");
      ring.style.left = hl.x * 100 + "%";
      ring.style.top = hl.y * 100 + "%";
      ring.style.width = hl.w * 100 + "%";
      ring.style.height = hl.h * 100 + "%";
      figure.appendChild(ring);
    });
  }

  function applyLocale() {
    document.documentElement.lang = locale;
    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      var key = el.getAttribute("data-i18n");
      if (!(key in english)) english[key] = el.innerHTML;
      el.innerHTML = locale === "ko" ? window.SCREPDB_KO[key] || english[key] : window.SCREPDB_EN[key] || english[key];
    });
    translateAttr("content", "data-i18n-content");
    document.querySelectorAll("[data-href-ko]").forEach(function (el) {
      if (!el.hasAttribute("data-href-en")) el.setAttribute("data-href-en", el.getAttribute("href"));
      el.setAttribute("href", locale === "ko" ? el.getAttribute("data-href-ko") : el.getAttribute("data-href-en"));
      var external = /^http/.test(el.getAttribute("href"));
      el.classList.toggle("ext", external);
      if (external) {
        el.target = "_blank";
        el.rel = "noopener";
      } else {
        el.removeAttribute("target");
        el.removeAttribute("rel");
      }
    });
    translateAttr("alt", "data-i18n-alt");
    translateAttr("aria-label", "data-i18n-aria");

    document.querySelectorAll('[src^="images/"], [poster^="images/"]').forEach(function (el) {
      ["src", "poster"].forEach(function (attr) {
        var value = el.getAttribute(attr);
        if (!value) return;
        var base = value.replace(/\.ko(\.\w+)$/, "$1");
        var next = locale === "ko" ? base.replace(/(\.\w+)$/, ".ko$1") : base;
        if (next !== value) {
          el.setAttribute(attr, next);
          if (el.tagName === "VIDEO" && attr === "src") el.load();
        }
      });
    });
    document.querySelectorAll(".shot-video").forEach(function (video) {
      if (reducedMotion) {
        video.removeAttribute("autoplay");
        video.pause();
      } else {
        video.play().catch(function () {});
      }
    });

    var toggle = document.getElementById("lang-toggle");
    toggle.textContent = locale === "ko" ? "English" : "한국어";
    toggle.lang = locale === "ko" ? "en" : "ko";

    markExternalLinks();
    placeRings();
    applyVersion();
    document.dispatchEvent(new Event("screpdb:locale"));
  }

  applyLocale();

  document.getElementById("lang-toggle").addEventListener("click", function () {
    locale = locale === "ko" ? "en" : "ko";
    track("language", { locale: locale });
    writeStoredLocale(locale);
    applyLocale();
  });


  var tabs = Array.prototype.slice.call(document.querySelectorAll('[role="tab"]'));
  function selectTab(tab) {
    tabs.forEach(function (tb) {
      var on = tb === tab;
      tb.setAttribute("aria-selected", on ? "true" : "false");
      tb.tabIndex = on ? 0 : -1;
      document.getElementById(tb.getAttribute("aria-controls")).hidden = !on;
    });
  }
  tabs.forEach(function (tab, i) {
    tab.addEventListener("click", function () {
      selectTab(tab);
      track("install_tab", { os: tab.id.replace("tab-", "") });
    });
    tab.addEventListener("keydown", function (e) {
      var d = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
      if (!d) return;
      var next = tabs[(i + d + tabs.length) % tabs.length];
      selectTab(next);
      next.focus();
    });
  });
  var initial = document.getElementById("tab-" + os);
  if (initial) selectTab(initial);

  document.querySelectorAll("pre.cmd").forEach(function (pre) {
    var btn = document.createElement("button");
    btn.type = "button";
    btn.className = "copy";
    btn.setAttribute("data-i18n", "copy");
    btn.textContent = t("copy");
    btn.addEventListener("click", function () {
      navigator.clipboard.writeText(pre.querySelector("code").textContent).then(function () {
        btn.textContent = t("copied");
        setTimeout(function () { btn.textContent = t("copy"); }, 1500);
      });
    });
    pre.appendChild(btn);
  });

  var facade = document.querySelector(".video-facade");
  facade.addEventListener("click", function () {
    track("video_play", { video: "live-demo" });
    var iframe = document.createElement("iframe");
    var captions = locale === "ko" ? "&cc_load_policy=1&cc_lang_pref=ko&hl=ko" : "";
    iframe.src = "https://www.youtube-nocookie.com/embed/7V2Onut1z-M?autoplay=1&rel=0" + captions;
    iframe.title = "screpdb";
    iframe.allow = "autoplay; encrypted-media; picture-in-picture; fullscreen";
    iframe.allowFullscreen = true;
    facade.replaceWith(iframe);
  });

  (function slideshow() {
    var root = document.querySelector(".slides");
    if (!root) return;
    var slides = Array.prototype.slice.call(root.querySelectorAll(".slide"));
    var dots = root.querySelector(".slide-dots");
    var current = 0;
    var manifest = {};

    var buttons = slides.map(function (slide, i) {
      var b = document.createElement("button");
      b.type = "button";
      b.setAttribute("role", "tab");
      b.addEventListener("click", function () { go(i, i > current ? 1 : -1); });
      dots.appendChild(b);
      return b;
    });

    function relabel() {
      buttons.forEach(function (b, i) { b.setAttribute("aria-label", slides[i].querySelector(".slide-kicker").textContent); });
      slides.forEach(function (slide) {
        var old = slide.querySelector(".hl");
        if (old) old.remove();
        var shot = slide.getAttribute("data-shot");
        var entry = shot && (manifest[locale === "ko" ? shot + ".ko" : shot] || manifest[shot]);
        var hl = entry && entry.highlight;
        if (!hl) return;
        var ring = document.createElement("span");
        ring.className = "hl";
        ring.setAttribute("aria-hidden", "true");
        ring.style.left = hl.x * 100 + "%";
        ring.style.top = hl.y * 100 + "%";
        ring.style.width = hl.w * 100 + "%";
        ring.style.height = hl.h * 100 + "%";
        slide.querySelector(".slide-media").appendChild(ring);
      });
    }

    function render() {
      slides.forEach(function (slide, k) {
        slide.setAttribute("aria-hidden", k === current ? "false" : "true");
        var video = slide.querySelector("video");
        if (video && !reducedMotion) { if (k === current) video.play().catch(function () {}); else video.pause(); }
      });
      buttons.forEach(function (b, k) { b.setAttribute("aria-selected", k === current ? "true" : "false"); });
      [current - 1, current + 1].forEach(function (k) {
        var img = slides[(k + slides.length) % slides.length].querySelector("img");
        if (img) img.loading = "eager";
      });
    }

    function go(next, dir) {
      next = (next + slides.length) % slides.length;
      if (next === current) return;
      var from = slides[current];
      var to = slides[next];
      to.classList.add("no-anim");
      to.classList.toggle("is-before", dir < 0);
      void to.offsetWidth;
      to.classList.remove("no-anim", "is-before");
      to.classList.add("is-active");
      from.classList.remove("is-active");
      from.classList.toggle("is-before", dir > 0);
      current = next;
      render();
      track("hero_slide", { slide: to.getAttribute("data-slide") });
    }

    root.querySelector(".slide-prev").addEventListener("click", function () { go(current - 1, -1); });
    root.querySelector(".slide-next").addEventListener("click", function () { go(current + 1, 1); });
    root.addEventListener("keydown", function (e) {
      if (e.key === "ArrowLeft") go(current - 1, -1);
      if (e.key === "ArrowRight") go(current + 1, 1);
    });
    var startX = null;
    root.addEventListener("pointerdown", function (e) { if (e.pointerType !== "mouse") startX = e.clientX; });
    root.addEventListener("pointerup", function (e) {
      if (startX === null) return;
      var dx = e.clientX - startX;
      startX = null;
      if (Math.abs(dx) > 40) go(current + (dx < 0 ? 1 : -1), dx < 0 ? 1 : -1);
    });
    document.addEventListener("screpdb:locale", relabel);

    fetch("images/slides/slides.json")
      .then(function (r) { return r.ok ? r.json() : {}; })
      .then(function (m) { manifest = m; relabel(); })
      .catch(function () {});

    relabel();
    render();
  })();

  var storyVideos = new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      if (reducedMotion) return;
      if (entry.isIntersecting) entry.target.play().catch(function () {});
      else entry.target.pause();
    });
  }, { threshold: 0.25 });
  document.querySelectorAll(".story-video").forEach(function (video) { storyVideos.observe(video); });

  var steps = Array.prototype.slice.call(document.querySelectorAll(".path-step"));
  var path = document.querySelector(".path");
  var progress = document.querySelector(".path-progress");
  function onStoryScroll() {
    var mark = window.innerHeight * 0.55;
    var top = path.getBoundingClientRect().top;
    var end = 0;
    steps.forEach(function (step) {
      var node = step.querySelector(".path-n").getBoundingClientRect();
      step.classList.toggle("seen", node.top < mark);
      end = node.top + node.height / 2 - top;
    });
    progress.style.height = Math.max(0, Math.min(end, mark - top)) + "px";
  }
  window.addEventListener("scroll", onStoryScroll, { passive: true });
  window.addEventListener("resize", onStoryScroll);
  onStoryScroll();

  fetch("images/story/story.json")
    .then(function (r) { return r.ok ? r.json() : {}; })
    .then(function (manifest) { storyManifest = manifest; placeRings(); })
    .catch(function () {});

  var nav = document.querySelector(".nav");
  function onScroll() { nav.classList.toggle("scrolled", window.scrollY > 8); }
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  fetch("https://api.github.com/repos/marianogappa/screpdb/releases/latest")
    .then(function (r) { return r.ok ? r.json() : null; })
    .then(function (rel) {
      if (!rel || !rel.tag_name) return;
      releaseTag = rel.tag_name;
      applyVersion();
    })
    .catch(function () {});
})();
