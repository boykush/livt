// The site's search, in a window over the page. The markup is templates/_search.html's.
//
// It finds what holds every word typed, as it is written, and puts the closest first.
// What is searched is read when the box is first gone to. A guess at a misspelling is
// left out: in Japanese a word of two or three characters is another word with one of
// them changed.
(function () {
  var root = document.querySelector("[data-search]");
  var input = root.querySelector("input"), list = root.querySelector("#search-results");
  var step = 20; // Results written at a time.
  var items = null, loading = null, found = [], shown = [], at = 0, limit = step, kind = "";
  function part(name) { return root.querySelector("[data-search-" + name + "]"); }
  function show(name, on) { var el = part(name); if (el) el.hidden = !on; }

  // Letters of either width and either case are the same letter.
  function norm(s) { return (s || "").normalize("NFKC").toLowerCase(); }
  function wordsOf(q) { return norm(q).split(/\s+/).filter(Boolean); }
  function holds(text, words) { return words.every(function (w) { return text.indexOf(w) >= 0; }); }

  function search(q) {
    var words = wordsOf(q);
    if (!words.length) return [];
    return items.map(function (item) {
      var close = item.n === words.join(" ") ? 3 : holds(item.n, words) ? 2 : holds(item.n + "\n" + item.b, words) ? 1 : 0;
      return { item: item, close: close };
    }).filter(function (hit) { return hit.close; }).sort(function (a, b) { return b.close - a.close; });
  }

  // The words typed, in bold. A letter and the marks that join it are taken as
  // one, so that a position found in the text compared is one in the text shown.
  function write(el, text, words) {
    var letters = text.match(/[\s\S][\u3099\u309a\uff9e\uff9f\udc00-\udfff]*/g) || [], plain = "", from = [];
    letters.forEach(function (letter, i) {
      var n = norm(letter);
      for (var j = 0; j < n.length; j++) from.push(i);
      plain += n;
    });
    var bold = [];
    words.forEach(function (w) {
      for (var p = plain.indexOf(w); p >= 0; p = plain.indexOf(w, p + w.length))
        for (var j = p; j < p + w.length; j++) bold[from[j]] = true;
    });
    for (var i = 0; i < letters.length;) {
      var on = !!bold[i], run = "";
      for (; i < letters.length && !!bold[i] === on; i++) run += letters[i];
      var span = document.createElement(on ? "b" : "span");
      span.textContent = run;
      el.appendChild(span);
    }
  }

  // What was found only in the text is told by the line that holds it.
  function lineOf(hit, words) {
    if (hit.close > 1) return hit.item.line || "";
    var lines = (hit.item.body || "").split(/\n|(?<=。)/);
    return lines.find(function (l) { return words.some(function (w) { return norm(l).indexOf(w) >= 0; }); }) || hit.item.line || "";
  }

  function row(hit, i, words) {
    var a = document.getElementById("search-result").content.firstElementChild.cloneNode(true);
    a.id = "search-result-" + i;
    a.href = root.dataset.prefix + hit.item.url;
    var head = a.querySelector("[data-kind]");
    head.appendChild(document.querySelector('[data-search-kind-of="' + hit.item.kind + '"]').content.cloneNode(true));
    if (hit.item.in) {
      var where = document.createElement("span");
      where.className = "truncate";
      where.textContent = "・ " + hit.item.in;
      head.appendChild(where);
    }
    write(a.querySelector("[data-name]"), hit.item.name, words);
    var line = lineOf(hit, words);
    if (line) write(a.querySelector("[data-line]"), line, words);
    else a.querySelector("[data-line]").remove();
    return a;
  }

  // The list goes on as the reader nears its end.
  function grow() {
    if (shown.length <= limit) return;
    var words = wordsOf(input.value);
    shown.slice(limit, limit + step).forEach(function (hit, i) { list.appendChild(row(hit, limit + i, words)); });
    limit += step;
  }

  function choose(i) {
    if (i >= list.children.length) grow();
    at = Math.max(0, Math.min(list.children.length - 1, i));
    Array.prototype.forEach.call(list.children, function (a, j) { a.setAttribute("aria-selected", j === at); });
    var chosen = list.children[at];
    if (chosen) input.setAttribute("aria-activedescendant", chosen.id);
    else input.removeAttribute("aria-activedescendant");
    return chosen;
  }

  function draw() {
    var words = wordsOf(input.value), some = found.length > 0;
    shown = kind ? found.filter(function (hit) { return hit.item.kind === kind; }) : found;
    list.replaceChildren.apply(list, shown.slice(0, limit).map(function (hit, i) { return row(hit, i, words); }));
    list.scrollTop = 0;
    choose(at);
    input.setAttribute("aria-expanded", some);
    show("clear", input.value !== "");
    show("found", some);
    show("some", some);
    part("kinds").querySelectorAll("button").forEach(function (chip) { chip.setAttribute("aria-pressed", chip.value === kind); });
    show("none", items && words.length > 0 && !some);
    show("rest", items && words.length > 0 && !some);
    part("none-title").textContent = part("none-title").dataset.searchNoneTitle.replace("%s", function () { return input.value.trim(); });
    part("total").textContent = some ? part("total").dataset.searchTotal.replace("%d", shown.length) : "";
  }

  // The kinds there are among the results, to narrow them to one.
  function kinds() {
    var bar = part("kinds"), counts = {};
    found.forEach(function (hit) { counts[hit.item.kind] = (counts[hit.item.kind] || 0) + 1; });
    if (!counts[kind]) kind = "";
    bar.querySelectorAll("button").forEach(function (chip) { chip.remove(); });
    function add(id, label, count, look) {
      var chip = document.getElementById("search-kind").content.firstElementChild.cloneNode(true);
      chip.value = id;
      chip.className += " " + look;
      chip.textContent = label + " " + count;
      bar.appendChild(chip);
    }
    add("", bar.dataset.searchKinds, found.length, bar.dataset.chip);
    document.querySelectorAll("[data-search-kind-of]").forEach(function (t) {
      var id = t.dataset.searchKindOf;
      if (counts[id]) add(id, t.content.textContent.trim(), counts[id], t.dataset.chip);
    });
  }

  function run() {
    found = items ? search(input.value) : [];
    at = 0;
    limit = step;
    if (items) kinds();
    draw();
  }

  function load() {
    if (loading) return;
    show("failed", false);
    loading = fetch(root.dataset.index, { cache: "no-cache" }).then(function (r) {
      if (!r.ok) throw new Error(r.status);
      return r.json();
    }).then(function (read) {
      read.forEach(function (item) { item.n = norm(item.name); item.b = norm(item.body); });
      items = read;
      run();
    }).catch(function () {
      loading = null;
      show("rest", true);
      show("failed", true);
    });
  }

  // Text still being converted is no word yet, and Enter then ends the conversion.
  function converting(e) { return e.isComposing || e.keyCode === 229; }
  input.addEventListener("focus", load);
  input.addEventListener("input", function (e) { if (!e.isComposing) { load(); run(); } });
  input.addEventListener("compositionend", function () { load(); run(); });
  input.addEventListener("keydown", function (e) {
    if (converting(e)) return;
    var move = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
    if (move) {
      e.preventDefault();
      var chosen = choose(at + move);
      if (chosen) chosen.scrollIntoView({ block: "nearest" });
    }
    if (e.key === "Enter" && list.children[at]) {
      e.preventDefault();
      // A board takes a key as the reader moving it, and would stop on the way there.
      e.stopPropagation();
      list.children[at].click();
    }
  });
  part("clear").addEventListener("click", function () { input.value = ""; kind = ""; run(); input.focus(); });
  // Opened again it is another search, which a kind left chosen would hide results from.
  root.addEventListener("close", function () { if (kind) { kind = ""; run(); } });

  part("kinds").addEventListener("click", function (e) {
    var chip = e.target.closest("button");
    if (chip) { kind = chip.value; at = 0; limit = step; draw(); }
  });
  // Pressed with a pointer, a kind leaves the arrow keys with the results.
  part("kinds").addEventListener("mousedown", function (e) { e.preventDefault(); });
  list.addEventListener("scroll", function () { if (list.scrollTop + list.clientHeight > list.scrollHeight - 200) grow(); });
  // A result on this same page moves it without leaving, so the window makes way.
  list.addEventListener("click", function (e) {
    if (e.target.closest("a") && !e.metaKey && !e.ctrlKey && !e.shiftKey) root.close();
  });
  if (input.value) load();

  if (!/Mac|iPhone|iPad/.test(navigator.platform)) document.querySelectorAll("[data-search-key]").forEach(function (key) { key.textContent = "Ctrl K"; });
  // A board in the list of boards is a picture, and takes no keys.
  if (window.self === window.top) addEventListener("keydown", function (e) {
    if (e.key.toLowerCase() !== "k" || !(e.metaKey || e.ctrlKey) || e.shiftKey || e.altKey) return;
    e.preventDefault();
    if (!root.open) root.showModal();
    input.focus();
    input.select();
  });
})();
