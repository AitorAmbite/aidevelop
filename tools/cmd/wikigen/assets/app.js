(function () {
  var root = document.documentElement;

  // Tema claro/oscuro
  document.getElementById("theme").addEventListener("click", function () {
    var dark = root.dataset.theme === "dark" ||
      (!root.dataset.theme && matchMedia("(prefers-color-scheme: dark)").matches);
    var next = dark ? "light" : "dark";
    root.dataset.theme = next;
    try { localStorage.setItem("wiki-theme", next); } catch (e) {}
  });

  // Menú en móvil
  document.getElementById("menu").addEventListener("click", function () {
    document.getElementById("sidebar").classList.toggle("open");
  });

  // Búsqueda sobre el índice embebido
  var q = document.getElementById("q");
  var box = document.getElementById("results");
  var index = window.WIKI_INDEX || [];

  function snippet(text, term) {
    var i = text.toLowerCase().indexOf(term);
    if (i < 0) return text.slice(0, 90);
    var start = Math.max(0, i - 30);
    return (start > 0 ? "…" : "") + text.slice(start, start + 100) + "…";
  }

  function search() {
    var term = q.value.trim().toLowerCase();
    box.innerHTML = "";
    if (!term) { box.hidden = true; return; }
    var hits = [];
    index.forEach(function (e) {
      var inTitle = e.t.toLowerCase().indexOf(term) >= 0;
      var inText = e.x.toLowerCase().indexOf(term) >= 0;
      if (inTitle || inText) hits.push({ e: e, score: inTitle ? 2 : 1 });
    });
    hits.sort(function (a, b) { return b.score - a.score; });
    hits.slice(0, 8).forEach(function (h) {
      var li = document.createElement("li");
      var a = document.createElement("a");
      a.href = window.WIKI_ROOT + h.e.u;
      var t = document.createElement("strong");
      t.textContent = h.e.t;
      var s = document.createElement("span");
      s.textContent = snippet(h.e.x, term);
      a.appendChild(t);
      a.appendChild(s);
      li.appendChild(a);
      box.appendChild(li);
    });
    if (!hits.length) {
      var li = document.createElement("li");
      li.className = "none";
      li.textContent = "Sin resultados";
      box.appendChild(li);
    }
    box.hidden = false;
  }

  q.addEventListener("input", search);
  document.addEventListener("click", function (ev) {
    if (!ev.target.closest(".search")) box.hidden = true;
  });
  document.addEventListener("keydown", function (ev) {
    if (ev.key === "/" && document.activeElement !== q) { ev.preventDefault(); q.focus(); }
    if (ev.key === "Escape") { box.hidden = true; q.blur(); }
  });

  // Resaltado del índice de la página según el scroll
  var links = document.querySelectorAll(".toc a");
  if (links.length && "IntersectionObserver" in window) {
    var map = {};
    links.forEach(function (a) { map[a.getAttribute("href").slice(1)] = a; });
    var obs = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) {
          links.forEach(function (a) { a.classList.remove("on"); });
          var a = map[en.target.id];
          if (a) a.classList.add("on");
        }
      });
    }, { rootMargin: "0px 0px -75% 0px" });
    document.querySelectorAll("article h2, article h3").forEach(function (h) { obs.observe(h); });
  }

  // Botón de copiar en bloques de código
  document.querySelectorAll(".codeblock").forEach(function (b) {
    var btn = document.createElement("button");
    btn.className = "copy";
    btn.textContent = "Copiar";
    btn.addEventListener("click", function () {
      var code = b.querySelector("code").innerText;
      if (navigator.clipboard) {
        navigator.clipboard.writeText(code).then(function () {
          btn.textContent = "Copiado";
          setTimeout(function () { btn.textContent = "Copiar"; }, 1500);
        });
      }
    });
    b.appendChild(btn);
  });
})();
