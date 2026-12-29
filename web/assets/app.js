/* GeM Seller Kit — the local interface.
 *
 * Every rule and every amount is worked out by the Go package behind /api.
 * This file only reads the answers and draws them, so there is no second copy
 * of a limit or a rate to drift out of step with the tested one.
 *
 * Everything is built with createElement and textContent, never innerHTML:
 * a bid title or a note is whatever was typed, and goes in as text. */
(function () {
  "use strict";

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }
  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }
  function byId(id) { return document.getElementById(id); }
  function val(id) { return byId(id).value; }
  function set(id, v) { byId(id).value = v === undefined || v === null ? "" : v; }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
    if (message && level === "bad") box.scrollIntoView({ block: "nearest" });
  }

  function api(method, path, body) {
    var options = { method: method, headers: {} };
    if (body !== undefined) {
      options.headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
    return fetch(path, options).then(function (response) {
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool answered " + response.status));
        return payload;
      }, function () { throw new Error("the tool answered " + response.status + " with something that is not JSON"); });
    });
  }
  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  function option(value, label) {
    var o = el("option", null, label);
    o.value = value;
    return o;
  }
  function fillSelect(select, blankLabel, items) {
    var keep = select.value;
    clear(select);
    if (blankLabel !== null) select.appendChild(option("", blankLabel));
    items.forEach(function (it) { select.appendChild(option(it.code, it.label)); });
    select.value = keep;
    if (select.value !== keep) select.value = "";
  }
  function chip(kind, text) { return el("span", "chip " + kind, text); }

  /* yes / no / not answered, everywhere the same three values */
  Array.prototype.forEach.call(document.querySelectorAll("select[data-yn]"), function (s) {
    s.appendChild(option("", "Not answered"));
    s.appendChild(option("yes", "Yes"));
    s.appendChild(option("no", "No"));
  });

  var state = null;

  /* ---------- tabs ---------- */
  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));
  function show(name) {
    tabs.forEach(function (b) {
      var on = b.getAttribute("data-tab") === name;
      b.setAttribute("aria-pressed", on ? "true" : "false");
      byId("panel-" + b.getAttribute("data-tab")).hidden = !on;
    });
    flash("");
    // "Now" is taken afresh each time a section is opened, never kept from page load.
    load().then(function () { if (name === "elig") drawMap(); });
  }
  tabs.forEach(function (b) { b.addEventListener("click", function () { show(b.getAttribute("data-tab")); }); });

  function load() {
    return api("GET", "api/state").then(function (s) { state = s; render(); }).catch(fail);
  }

  function render() {
    byId("now-line").textContent = "Judged at " + state.now + ". Opening this section again judges at the time you open it.";
    byId("data-file").textContent = state.dataFile;
    byId("listing-notice").textContent = state.listingNotice;
    fillSelect(byId("b-buyertype"), "Not answered", state.buyerTypes);
    fillSelect(byId("b-status"), null, state.statuses);
    if (!byId("b-id").value && !byId("b-status").value) byId("b-status").value = "watching";
    fillSelect(byId("pf-entity"), "Not answered", state.entities);
    var cats = state.categories.map(function (c) { return { code: c.id, label: c.name }; });
    fillSelect(byId("pr-category"), "Choose a category", cats);
    var dl = byId("cat-names");
    clear(dl);
    state.categories.forEach(function (c) { dl.appendChild(option(c.name, c.name)); });
    var bids = state.watchlist.map(function (r) { return { code: r.bid.id, label: r.bid.number + (r.bid.title ? " · " + r.bid.title : "") }; });
    fillSelect(byId("elig-bid"), "No particular bid (general)", bids);
    renderWatch();
    fillProfile();
    renderCatalog();
    renderParams();
    renderRules();
  }

  /* ---------- watchlist ---------- */
  var urgencyText = {
    missed: ["red", "Missed: bid end passed, not submitted"],
    "due-soon": ["amber", "Due soon"],
    open: ["green", "Open"],
    submitted: ["grey", "Submitted, awaiting result"],
    "no-result": ["amber", "Submitted over a month ago: no result recorded"],
    closed: ["grey", "Closed"]
  };

  function renderWatch() {
    var c = state.counts, box = byId("watch-counts");
    clear(box);
    [["red", c.missed, "Missed"], ["amber", c.dueSoon, "Due soon"], ["green", c.open, "Open"], ["grey", c.submitted, "Submitted"], ["grey", c.closed, "Closed"]].forEach(function (x) {
      var d = el("div", "c " + x[0]);
      d.appendChild(el("div", "n", x[1]));
      d.appendChild(el("div", "l", x[2]));
      box.appendChild(d);
    });
    var list = byId("watch-list");
    clear(list);
    byId("watch-empty").hidden = state.watchlist.length > 0;
    state.watchlist.forEach(function (row) {
      var b = row.bid, u = urgencyText[row.urgency] || ["grey", row.urgency];
      var card = el("article", "rec " + u[0]);
      var head = el("div", "rec-head");
      head.appendChild(el("strong", "mono", b.number));
      head.appendChild(chip(u[0], u[1]));
      card.appendChild(head);
      if (b.title) card.appendChild(el("p", "rec-title", b.title));
      var dl = el("dl", "facts");
      function fact(k, v) { if (v === "" || v === null || v === undefined) return; dl.appendChild(el("dt", null, k)); dl.appendChild(el("dd", null, v)); }
      fact("Bid end", row.deadlineText + " (" + row.left + ")");
      fact("Status", row.statusLabel);
      fact("Buyer", [b.buyer, row.bid.tender.buyerType ? labelOf(state.buyerTypes, row.bid.tender.buyerType) : ""].filter(Boolean).join(" · "));
      fact("Quantity", b.quantity);
      if (row.charge) fact("If won, GeM charge", row.charge.explain + " Charge " + rupees(row.charge.chargePaise) + "; you keep " + rupees(row.charge.netPaise) + ".");
      if (b.category) {
        fact("Category", row.categoryMatch
          ? b.category + " — matches your catalog category “" + row.categoryMatch + "”, " + row.readyListings + " listing(s) ready"
          : b.category + " — not in your catalog (case, spaces and punctuation ignored)");
      }
      fact("TReDS", row.treds);
      fact("Notes", b.notes);
      card.appendChild(dl);
      var hist = el("details", "history");
      hist.appendChild(el("summary", null, "History (" + b.history.length + ")"));
      var ul = el("ul");
      b.history.forEach(function (e) { ul.appendChild(el("li", null, whenText(e.at) + " — " + e.what)); });
      hist.appendChild(ul);
      card.appendChild(hist);
      var btns = el("div", "btnrow");
      var edit = el("button", "btn ghost", "Edit");
      edit.type = "button";
      edit.addEventListener("click", function () { fillBid(row.form); });
      var check = el("button", "btn ghost", "Check preferences for this bid");
      check.type = "button";
      check.addEventListener("click", function () { byId("elig-bid").value = b.id; show("elig"); });
      var del = el("button", "btn ghost", "Delete");
      del.type = "button";
      del.addEventListener("click", function () {
        if (!window.confirm("Delete bid " + b.number + " and its history from the watchlist?")) return;
        api("DELETE", "api/bid?id=" + encodeURIComponent(b.id)).then(function (s) { state = s; render(); flash("Bid deleted.", "ok"); }).catch(fail);
      });
      btns.appendChild(edit); btns.appendChild(check); btns.appendChild(del);
      card.appendChild(btns);
      list.appendChild(card);
    });
  }

  function labelOf(list, code) {
    for (var i = 0; i < list.length; i++) if (list[i].code === code) return list[i].label;
    return code;
  }
  function whenText(iso) {
    // The server records in IST; show the stamp as it was written.
    return String(iso).replace("T", " ").replace(/:\d\d(\.\d+)?\+05:30$/, " IST");
  }
  // Display only: paise from the server, grouped the Indian way. No arithmetic beyond splitting digits.
  function rupees(paise) {
    var neg = paise < 0, p = Math.abs(paise), s = String(Math.floor(p / 100)), tail = String(p % 100);
    if (tail.length < 2) tail = "0" + tail;
    if (s.length > 3) {
      var head = s.slice(0, -3), last = s.slice(-3), parts = [];
      while (head.length > 2) { parts.unshift(head.slice(-2)); head = head.slice(0, -2); }
      parts.unshift(head);
      s = parts.join(",") + "," + last;
    }
    return (neg ? "-" : "") + "Rs " + s + "." + tail;
  }

  var bidFields = { id: "b-id", number: "b-number", title: "b-title", buyer: "b-buyer", category: "b-category", quantity: "b-quantity", value: "b-value",
    deadline: "b-deadline", status: "b-status", notes: "b-notes", buyerType: "b-buyertype", worksContract: "b-works", itemInUdyamNIC: "b-nic",
    jointBid: "b-joint", bidMSEPreference: "b-msepref", ownPrice: "b-own", l1Price: "b-l1", l1IsMSE: "b-l1mse", divisible: "b-divisible" };

  function fillBid(form) {
    Object.keys(bidFields).forEach(function (k) { set(bidFields[k], form[k]); });
    byId("bid-form-title").textContent = "Edit bid " + form.number;
    byId("bid-form").scrollIntoView({ block: "start" });
  }
  function clearBid() {
    byId("bid-form").reset();
    set("b-id", "");
    byId("b-status").value = "watching";
    byId("bid-form-title").textContent = "Add a bid";
  }
  byId("bid-clear").addEventListener("click", clearBid);
  byId("bid-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = {};
    Object.keys(bidFields).forEach(function (k) { body[k] = val(bidFields[k]); });
    api("PUT", "api/bid", body).then(function (b) {
      clearBid();
      return load().then(function () { flash("Saved bid " + b.number + ".", "ok"); });
    }).catch(fail);
  });

  /* ---------- profile and the map ---------- */
  var profileFields = { name: "pf-name", entity: "pf-entity", udyam: "pf-udyam", investment: "pf-invest", turnover: "pf-turnover", exports: "pf-exports",
    makesItself: "pf-makes", scstProprietor: "pf-scstprop", scstShare: "pf-scstshare", udyamShowsSCST: "pf-udyamscst",
    udyamShowsWomen: "pf-udyamwomen", womenLed: "pf-women", dpiit: "pf-dpiit" };
  var profileDirty = false;
  byId("profile-form").addEventListener("input", function () { profileDirty = true; });
  function fillProfile() {
    if (profileDirty) return; // do not wipe answers being typed
    Object.keys(profileFields).forEach(function (k) { set(profileFields[k], state.profile[k]); });
  }
  byId("profile-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = {};
    Object.keys(profileFields).forEach(function (k) { body[k] = val(profileFields[k]); });
    api("PUT", "api/profile", body).then(function (s) {
      profileDirty = false; state = s; render(); drawMap(); flash("Answers saved.", "ok");
    }).catch(fail);
  });
  byId("elig-bid").addEventListener("change", drawMap);
  byId("elig-print").addEventListener("click", function () { window.print(); });

  var standingText = {
    "conditions-met": ["green", "Every stated condition met on your answers"],
    "not-met": ["red", "A condition is not met"],
    incomplete: ["amber", "Not yet known: answer the open questions"],
    information: ["grey", "For information"]
  };
  var condText = { met: ["ok", "met"], failed: ["bad", "not met"], unanswered: ["open", "unanswered"] };

  function drawMap() {
    var id = val("elig-bid");
    api("GET", "api/eligibility" + (id ? "?bid=" + encodeURIComponent(id) : "")).then(function (m) {
      var body = byId("elig-body");
      clear(body);
      var who = state.profile.name ? state.profile.name + " · " : "";
      body.appendChild(el("p", "note", who + "Worked out at " + state.now + " from the answers saved above."));
      if (m.draft) {
        body.appendChild(el("p", "draft", "DRAFT — some rows rely on rules this tool could not verify against an official source. They are marked; check those rules before you rely on them."));
      }
      if (!m.forBid) body.appendChild(el("p", "note", "No bid chosen: conditions about the buyer, the item and the prices stay unanswered. Choose a bid above to fill them from its record."));
      m.items.forEach(function (it) {
        var s = standingText[it.standing] || ["grey", it.standing];
        var card = el("article", "rec " + s[0]);
        var head = el("div", "rec-head");
        head.appendChild(el("strong", null, it.title));
        head.appendChild(chip(s[0], s[1]));
        if (it.unverified) head.appendChild(chip("amber", "unverified: check current rules"));
        card.appendChild(head);
        card.appendChild(el("p", null, it.gives));
        var ul = el("ul", "conds");
        it.conditions.forEach(function (c) {
          var t = condText[c.state] || ["open", c.state];
          var li = el("li", t[0]);
          li.appendChild(el("span", "cstate", t[1]));
          li.appendChild(document.createTextNode(" " + c.text));
          ul.appendChild(li);
        });
        card.appendChild(ul);
        if (it.outcome) card.appendChild(el("p", "outcome", it.outcome));
        if (it.needs && it.needs.length) {
          card.appendChild(el("p", "needs-h", "Needs"));
          var nl = el("ul", "needs");
          it.needs.forEach(function (n) { nl.appendChild(el("li", null, n)); });
          card.appendChild(nl);
        }
        card.appendChild(el("p", "rulerefs", "Rules: " + it.rules.join(", ") + " (listed below the map)"));
        body.appendChild(card);
      });
      body.appendChild(el("h3", "sub", "Rules behind this map"));
      m.rulesUsed.forEach(function (r) { body.appendChild(ruleCard(r)); });
    }).catch(fail);
  }

  function ruleCard(r) {
    var d = el("div", "rule");
    var h = el("div", "rec-head");
    h.appendChild(el("strong", "mono", r.id));
    h.appendChild(r.verified ? chip("green", "sourced") : chip("amber", "unverified: check current rules"));
    d.appendChild(h);
    d.appendChild(el("p", null, r.says));
    d.appendChild(el("p", "src", r.source + (r.url ? " — " + r.url : "") + (r.checked ? " (checked " + r.checked + ")" : "")));
    return d;
  }
  function renderRules() {
    var box = byId("rules-body");
    clear(box);
    state.rules.forEach(function (r) { box.appendChild(ruleCard(r)); });
  }

  /* ---------- figures ---------- */
  function renderParams() {
    var box = byId("params-body");
    if (box.contains(document.activeElement)) return;
    clear(box);
    state.params.forEach(function (p) {
      var f = el("div", "field param");
      var id = "pm-" + p.field;
      var lab = el("label", null, p.label + " ");
      lab.htmlFor = id;
      lab.appendChild(el("span", "hint", p.unit === "paise" ? "rupees" : p.unit === "bp" ? "per cent" : "hours"));
      f.appendChild(lab);
      var inp = el("div", "inp");
      var input = el("input");
      input.type = "text"; input.id = id; input.value = p.text; input.setAttribute("data-field", p.field); input.inputMode = "decimal";
      inp.appendChild(input);
      f.appendChild(inp);
      var meta = el("p", "src", (p.changed ? "Changed by you; shipped figure " + p.defaultShow + ". " : "Shipped figure. ") + p.source + (p.url ? " — " + p.url : ""));
      f.appendChild(meta);
      if (!p.verified) f.appendChild(chip("amber", p.field === "dueSoonHours" ? "this tool's convention, not a rule" : "unverified: check current rules"));
      if (p.changed) f.appendChild(chip("amber", "changed by you"));
      box.appendChild(f);
    });
  }
  byId("params-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = {};
    Array.prototype.forEach.call(document.querySelectorAll("#params-body input[data-field]"), function (i) { body[i.getAttribute("data-field")] = i.value; });
    document.activeElement.blur();
    api("PUT", "api/params", body).then(function (s) { state = s; render(); flash("Figures saved.", "ok"); }).catch(fail);
  });
  byId("params-reset").addEventListener("click", function () {
    if (!window.confirm("Put every figure back to the shipped one?")) return;
    api("POST", "api/params/reset").then(function (s) { state = s; render(); flash("Shipped figures restored.", "ok"); }).catch(fail);
  });

  /* ---------- catalog ---------- */
  function categoryById(id) {
    for (var i = 0; i < state.categories.length; i++) if (state.categories[i].id === id) return state.categories[i];
    return null;
  }

  function renderCatalog() {
    var list = byId("product-list");
    clear(list);
    byId("product-empty").hidden = state.products.length > 0;
    state.products.forEach(function (row) {
      var p = row.product;
      var card = el("article", "rec " + (row.ready ? "green" : "red"));
      var head = el("div", "rec-head");
      head.appendChild(el("strong", null, p.title));
      head.appendChild(row.ready ? chip("green", "Ready to copy into GeM") : chip("red", "NOT READY"));
      card.appendChild(head);
      var dl = el("dl", "facts");
      function fact(k, v) { if (!v) return; dl.appendChild(el("dt", null, k)); dl.appendChild(el("dd", null, v)); }
      fact("Category", row.category || "(category deleted)");
      fact("HSN", p.hsn);
      fact("MRP / offer", (p.mrpPaise ? rupees(p.mrpPaise) : "—") + " / " + (p.offerPaise ? rupees(p.offerPaise) : "—") + (p.unit ? " per " + p.unit : ""));
      fact("Stock", p.stock ? String(p.stock) : "");
      fact("Origin, local content", [p.origin, row.form.localContent ? row.form.localContent + "%" : ""].filter(Boolean).join(", "));
      fact("Specifications", row.specs.join("; "));
      card.appendChild(dl);
      if (row.issues.length) {
        var ul = el("ul", "conds");
        row.issues.forEach(function (i) {
          var li = el("li", i.blocks ? "bad" : "open");
          li.appendChild(el("span", "cstate", i.blocks ? "to fix" : "check"));
          li.appendChild(document.createTextNode(" " + i.message));
          ul.appendChild(li);
        });
        card.appendChild(ul);
      }
      var btns = el("div", "btnrow");
      var edit = el("button", "btn ghost", "Edit"); edit.type = "button";
      edit.addEventListener("click", function () { fillProduct(row.form); });
      var del = el("button", "btn ghost", "Delete"); del.type = "button";
      del.addEventListener("click", function () {
        if (!window.confirm("Delete " + p.title + "?")) return;
        api("DELETE", "api/product?id=" + encodeURIComponent(p.id)).then(function (s) { state = s; render(); flash("Product deleted.", "ok"); }).catch(fail);
      });
      btns.appendChild(edit); btns.appendChild(del);
      card.appendChild(btns);
      list.appendChild(card);
    });

    var cl = byId("category-list");
    clear(cl);
    byId("category-empty").hidden = state.categories.length > 0;
    state.categories.forEach(function (c) {
      var card = el("article", "rec grey");
      var head = el("div", "rec-head");
      head.appendChild(el("strong", null, c.name));
      head.appendChild(chip("grey", c.craft));
      if (!c.params.length) head.appendChild(chip("red", "no parameters loaded"));
      card.appendChild(head);
      card.appendChild(el("p", "src", c.source ? "Copied from: " + c.source : "Source not recorded"));
      var ul = el("ul", "plist");
      c.params.forEach(function (p) {
        var t = p.name + " — " + p.kind + (p.unit ? " in " + p.unit : "") + (p.choices && p.choices.length ? ": " + p.choices.join(", ") : "") + (p.mandatory ? " (mandatory)" : "");
        ul.appendChild(el("li", null, t));
      });
      card.appendChild(ul);
      var btns = el("div", "btnrow");
      var edit = el("button", "btn ghost", "Edit"); edit.type = "button";
      edit.addEventListener("click", function () { fillCategory(c); });
      var del = el("button", "btn ghost", "Delete"); del.type = "button";
      del.addEventListener("click", function () {
        if (!window.confirm("Delete the category " + c.name + "?")) return;
        api("DELETE", "api/category?id=" + encodeURIComponent(c.id)).then(function (s) { state = s; render(); flash("Category deleted.", "ok"); }).catch(fail);
      });
      btns.appendChild(edit); btns.appendChild(del);
      card.appendChild(btns);
      cl.appendChild(card);
    });
  }

  /* product form: the specification fields follow the chosen category */
  function buildSpecs(values) {
    var box = byId("pr-specs");
    clear(box);
    var c = categoryById(val("pr-category"));
    if (!c) return;
    if (!c.params.length) {
      box.appendChild(el("p", "draft", "This category has no specification parameters loaded, so no product in it can be checked or called ready. Add its parameters under Categories below."));
      return;
    }
    box.appendChild(el("h3", "sub", "Specifications for " + c.name));
    c.params.forEach(function (p, i) {
      var id = "spec-" + i;
      var f = el("div", "field");
      var lab = el("label", null, p.name + " ");
      lab.htmlFor = id;
      if (p.mandatory) lab.appendChild(el("span", "hint", "mandatory"));
      f.appendChild(lab);
      var current = values && values[p.name] !== undefined ? values[p.name] : "";
      var input;
      if (p.kind === "choice") {
        input = el("select");
        input.appendChild(option("", "Not chosen"));
        var known = false;
        p.choices.forEach(function (ch) { input.appendChild(option(ch, ch)); if (ch === current) known = true; });
        if (current && !known) input.appendChild(option(current, current + " (typed earlier; not an allowed value now)"));
        input.value = current;
        f.appendChild(input);
      } else {
        var wrap = el("div", p.unit ? "inp has-suf" : "inp");
        input = el("input");
        input.type = "text";
        input.value = current;
        if (p.kind === "number") input.inputMode = "decimal";
        wrap.appendChild(input);
        if (p.unit) wrap.appendChild(el("span", "suf", p.unit));
        f.appendChild(wrap);
      }
      input.id = id;
      input.setAttribute("data-param", p.name);
      box.appendChild(f);
    });
  }
  // A new category means new parameters: values typed for the old one are cleared, not carried over.
  byId("pr-category").addEventListener("change", function () { buildSpecs({}); });

  var productFields = { id: "pr-id", categoryId: "pr-category", title: "pr-title", hsn: "pr-hsn", mrp: "pr-mrp", offer: "pr-offer",
    unit: "pr-unit", stock: "pr-stock", origin: "pr-origin", localContent: "pr-local" };
  function fillProduct(form) {
    Object.keys(productFields).forEach(function (k) { set(productFields[k], form[k]); });
    buildSpecs(form.values);
    byId("product-form-title").textContent = "Edit " + form.title;
    byId("product-form").scrollIntoView({ block: "start" });
  }
  function clearProduct() {
    byId("product-form").reset();
    set("pr-id", "");
    buildSpecs({});
    byId("product-form-title").textContent = "Add a product";
  }
  byId("product-clear").addEventListener("click", clearProduct);
  byId("product-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = { values: {} };
    Object.keys(productFields).forEach(function (k) { body[k] = val(productFields[k]); });
    Array.prototype.forEach.call(document.querySelectorAll("#pr-specs [data-param]"), function (i) { body.values[i.getAttribute("data-param")] = i.value; });
    api("PUT", "api/product", body).then(function (r) {
      clearProduct();
      return load().then(function () {
        flash(r.ready ? "Saved " + r.product.title + ": ready to copy into GeM." : "Saved " + r.product.title + ", NOT READY: " + r.issues.filter(function (i) { return i.blocks; }).length + " thing(s) to fix, listed on the product.", r.ready ? "ok" : "bad");
      });
    }).catch(fail);
  });
  byId("catalog-print").addEventListener("click", function () { window.print(); });

  /* category form */
  var confirmedImpact = false, paramSeq = 0;
  function paramRow(p) {
    var row = el("fieldset", "group prow");
    var n = ++paramSeq;
    row.appendChild(el("legend", null, "Parameter"));
    function field(label, node, cls) {
      var f = el("div", "field" + (cls ? " " + cls : ""));
      var id = "cp-" + n + "-" + label.replace(/\W+/g, "").toLowerCase();
      var l = el("label", null, label);
      l.htmlFor = id;
      node.id = id;
      f.appendChild(l);
      if (node.tagName === "INPUT") { var w = el("div", "inp"); w.appendChild(node); f.appendChild(w); } else f.appendChild(node);
      return f;
    }
    var name = el("input"); name.type = "text"; name.value = p.name || ""; name.className = "p-name";
    var kind = el("select"); kind.className = "p-kind";
    kind.appendChild(option("text", "Text"));
    kind.appendChild(option("number", "Number"));
    kind.appendChild(option("choice", "Choice from a list"));
    kind.value = p.kind || "text";
    var unit = el("input"); unit.type = "text"; unit.value = p.unit || ""; unit.className = "p-unit"; unit.placeholder = "cm";
    var choices = el("textarea"); choices.rows = 3; choices.className = "p-choices"; choices.value = (p.choices || []).join("\n");
    var mand = el("input"); mand.type = "checkbox"; mand.className = "p-mand"; mand.checked = !!p.mandatory;
    var r2 = el("div", "row2");
    r2.appendChild(field("Name as on GeM", name));
    r2.appendChild(field("Kind", kind));
    row.appendChild(r2);
    var unitF = field("Unit (numbers)", unit);
    var choiceF = field("Allowed values, one per line, as GeM lists them", choices);
    row.appendChild(unitF);
    row.appendChild(choiceF);
    var ml = el("label", "check");
    ml.appendChild(mand);
    ml.appendChild(document.createTextNode(" Mandatory on GeM"));
    row.appendChild(ml);
    function sync() { unitF.hidden = kind.value !== "number"; choiceF.hidden = kind.value !== "choice"; }
    kind.addEventListener("change", sync);
    sync();
    var rm = el("button", "btn ghost", "Remove this parameter"); rm.type = "button";
    rm.addEventListener("click", function () { row.remove(); resetImpact(); });
    row.appendChild(rm);
    byId("c-params").appendChild(row);
  }
  function resetImpact() { confirmedImpact = false; clear(byId("c-impact")); byId("c-save").textContent = "Save this category"; }
  byId("category-form").addEventListener("input", resetImpact);
  byId("c-add-param").addEventListener("click", function () { paramRow({}); resetImpact(); });
  function fillCategory(c) {
    clearCategory();
    set("c-id", c.id); set("c-name", c.name); set("c-craft", c.craft); set("c-source", c.source);
    c.params.forEach(paramRow);
    byId("category-form-title").textContent = "Edit " + c.name;
    byId("category-form").scrollIntoView({ block: "start" });
  }
  function clearCategory() {
    byId("category-form").reset();
    set("c-id", "");
    clear(byId("c-params"));
    resetImpact();
    byId("category-form-title").textContent = "Add a category";
  }
  byId("category-clear").addEventListener("click", clearCategory);
  function categoryBody() {
    var params = [];
    Array.prototype.forEach.call(byId("c-params").children, function (row) {
      params.push({
        name: row.querySelector(".p-name").value,
        kind: row.querySelector(".p-kind").value,
        unit: row.querySelector(".p-kind").value === "number" ? row.querySelector(".p-unit").value : "",
        choices: row.querySelector(".p-kind").value === "choice" ? row.querySelector(".p-choices").value.split("\n") : [],
        mandatory: row.querySelector(".p-mand").checked
      });
    });
    return { id: val("c-id"), name: val("c-name"), craft: val("c-craft"), source: val("c-source"), params: params };
  }
  byId("category-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = categoryBody();
    var save = function () {
      return api("PUT", "api/category", body).then(function (r) {
        clearCategory();
        return load().then(function () { flash("Saved category " + r.category.name + (r.impact.length ? "; " + r.impact.length + " product(s) changed standing, see the list above." : "."), "ok"); });
      });
    };
    if (!body.id || confirmedImpact) { save().catch(fail); return; }
    // Editing: show what the change does to products already in it before saving.
    api("PUT", "api/category?dryRun=1", body).then(function (r) {
      if (!r.impact.length) return save();
      var box = byId("c-impact");
      clear(box);
      box.appendChild(el("p", "draft", "Saving this change affects " + r.impact.length + " product(s). Nothing is saved yet."));
      var ul = el("ul", "conds");
      r.impact.forEach(function (im) {
        var parts = [];
        if (im.wasReady && !im.nowReady) parts.push("was ready, would no longer be");
        if (!im.wasReady && im.nowReady) parts.push("would become ready");
        if (im.lostValues.length) parts.push("values left behind for " + im.lostValues.join(", "));
        im.newProblems.forEach(function (p) { parts.push(p); });
        var li = el("li", "open");
        li.appendChild(el("strong", null, im.product));
        li.appendChild(document.createTextNode(": " + parts.join("; ")));
        ul.appendChild(li);
      });
      box.appendChild(ul);
      confirmedImpact = true;
      byId("c-save").textContent = "Save anyway";
    }).catch(fail);
  });

  /* charge helper */
  byId("charge-run").addEventListener("click", function () {
    api("GET", "api/charge?value=" + encodeURIComponent(val("charge-value"))).then(function (c) {
      var box = byId("charge-body");
      clear(box);
      var r = el("div", "result-primary");
      r.appendChild(el("div", "k", "GeM transaction charge"));
      r.appendChild(el("div", "v", rupees(c.chargePaise)));
      r.appendChild(el("div", "sub", "On an order of " + rupees(c.orderPaise) + " you keep " + rupees(c.netPaise) + " before GST and your own costs."));
      box.appendChild(r);
      box.appendChild(el("p", "note", c.explain + " The release does not say whether the value includes GST; this works on the value you typed."));
    }).catch(fail);
  });

  load();
})();
