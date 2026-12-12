(() => {
  "use strict";

  const I18N = {
    es: {
      brand_sub: "QNAP / NAS Treemap",
      btn_browse: "Explorar…",
      btn_scan: "Escanear",
      btn_stop: "Detener",
      btn_up: "↑ Subir",
      btn_root: "Raíz",
      btn_cushion: "3D Acolchado",
      btn_labels: "Etiquetas",
      btn_hide_hidden: "Sin ocultas",
      btn_settings: "Ajustes",
      scanning_title: "Escaneando disco…",
      empty_title: "Visualiza tu disco por categorías",
      empty_desc: "Selecciona un volumen de tu NAS arriba y pulsa <strong>Escanear</strong> para generar el mapa interactivo de bloques estilo GrandPerspective.",
      btn_scan_now: "Iniciar escaneo ahora",
      hover_hint: "Pasa el cursor sobre un bloque para ver ruta y tamaño · Clic en una carpeta para acercar · Clic derecho para subir",
      disk_usage_title: "Uso del Volumen",
      categories_title: "Por Categoría",
      cat_show_all: "Ver todas",
      top_files_title: "Archivos Más Pesados",
      search_ph: "Buscar archivo o extensión (.mkv, .zip)…",
      browse_title: "Seleccionar carpeta para escanear",
      btn_open: "Ir",
      btn_cancel: "Cancelar",
      btn_scan_folder: "Escanear esta carpeta",
      settings_title: "Ajustes de DiskMap Web",
      cfg_scan_title: "Opciones de Escaneo",
      cfg_exclude_sys: "Omitir carpetas internas del sistema QNAP / OS (@Recycle, .@__thumb, .qpkg, .Trash)",
      cfg_exclude_hidden: "Omitir todas las carpetas y archivos ocultos que empiezan por . o @ (.swap, .antivirus, .qulog)",
      cfg_depth: "Profundidad visible en el Treemap",
      cfg_theme_title: "Apariencia",
      theme_system: "Sistema ({mode})",
      theme_dark: "Oscuro",
      theme_light: "Claro",
      btn_done: "Listo",
      used_lbl: "Usado: {v}",
      free_lbl: "Libre: {v}",
      files_fmt: "{n} archivos",
      folder_summary: "{size} · {files} archivos",
      no_files: "Sin archivos para mostrar",
      dir_tag: "Carpeta",
      scan_done_announce: "Escaneo finalizado",
    },
    en: {
      brand_sub: "QNAP / NAS Treemap",
      btn_browse: "Browse…",
      btn_scan: "Scan",
      btn_stop: "Stop",
      btn_up: "↑ Up",
      btn_root: "Root",
      btn_cushion: "3D Cushion",
      btn_labels: "Labels",
      btn_hide_hidden: "Hide hidden",
      btn_settings: "Settings",
      scanning_title: "Scanning disk…",
      empty_title: "Visualize your disk by categories",
      empty_desc: "Choose a NAS volume above and click <strong>Scan</strong> to generate an interactive GrandPerspective-style cushion treemap.",
      btn_scan_now: "Start scan now",
      hover_hint: "Hover a block to inspect path & size · Click a folder to drill down · Right-click to zoom out",
      disk_usage_title: "Volume Usage",
      categories_title: "By Category",
      cat_show_all: "Show all",
      top_files_title: "Largest Files",
      search_ph: "Search filename or extension (.mkv, .zip)…",
      browse_title: "Choose folder to scan",
      btn_open: "Go",
      btn_cancel: "Cancel",
      btn_scan_folder: "Scan this folder",
      settings_title: "DiskMap Web Settings",
      cfg_scan_title: "Scan Options",
      cfg_exclude_sys: "Skip internal QNAP / OS system folders (@Recycle, .@__thumb, .qpkg, .Trash)",
      cfg_exclude_hidden: "Skip all hidden folders & files starting with . or @ (.swap, .antivirus, .qulog)",
      cfg_depth: "Treemap nesting depth",
      cfg_theme_title: "Appearance",
      theme_system: "System ({mode})",
      theme_dark: "Dark",
      theme_light: "Light",
      btn_done: "Done",
      used_lbl: "Used: {v}",
      free_lbl: "Free: {v}",
      files_fmt: "{n} files",
      folder_summary: "{size} · {files} files",
      no_files: "No files to display",
      dir_tag: "Folder",
      scan_done_announce: "Scan complete",
    },
  };

  let lang = (() => {
    try {
      const s = localStorage.getItem("diskmap-lang");
      if (s === "en" || s === "es") return s;
    } catch {}
    return "es";
  })();

  function t(key, vars = null) {
    let s = (I18N[lang] && I18N[lang][key]) || I18N.es[key] || key;
    if (vars) {
      for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, String(v));
    }
    return s;
  }

  function escapeHtml(str) {
    return String(str ?? "")
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function formatBytes(bytes) {
    const b = Number(bytes || 0);
    if (b < 1024) return `${b} B`;
    const units = ["KB", "MB", "GB", "TB", "PB"];
    let val = b / 1024;
    let u = 0;
    while (val >= 1024 && u < units.length - 1) {
      val /= 1024;
      u++;
    }
    return `${val >= 100 ? val.toFixed(0) : val >= 10 ? val.toFixed(1) : val.toFixed(2)} ${units[u]}`;
  }

  function formatCount(n) {
    return Number(n || 0).toLocaleString();
  }

  function hexToRgb(hex) {
    const h = hex.replace("#", "");
    return {
      r: parseInt(h.slice(0, 2), 16) || 100,
      g: parseInt(h.slice(2, 4), 16) || 116,
      b: parseInt(h.slice(4, 6), 16) || 139,
    };
  }

  function clampByte(v) {
    return Math.max(0, Math.min(255, Math.round(v)));
  }

  const state = {
    roots: [],
    categories: [],
    catMap: new Map(),
    running: false,
    hasSnapshot: false,
    currentPath: "",
    rootPath: "",
    activeCategory: "all",
    cushion3D: true,
    showLabels: true,
    excludeSystem: true,
    excludeHidden: true,
    maxDepth: 3,
    treeData: null,
    breadcrumbs: [],
    topFiles: [],
    searchQuery: "",
    rects: [], // laid-out treemap tiles for hit-testing
    hoveredRect: null,
    highlightedPath: null,
  };

  // DOM refs
  const rootSelect = document.getElementById("root-select");
  const btnBrowse = document.getElementById("btn-browse");
  const btnScan = document.getElementById("btn-scan");
  const btnScanLabel = document.getElementById("btn-scan-label");
  const btnEmptyScan = document.getElementById("btn-empty-scan");
  const btnUp = document.getElementById("btn-up");
  const btnRoot = document.getElementById("btn-root");
  const btnCushion = document.getElementById("btn-cushion");
  const btnLabels = document.getElementById("btn-labels");
  const btnHideHidden = document.getElementById("btn-hide-hidden");
  const liveStatus = document.getElementById("live-status");
  const scanBanner = document.getElementById("scan-banner");
  const scanBannerPct = document.getElementById("scan-banner-pct");
  const scanBannerStats = document.getElementById("scan-banner-stats");
  const scanBannerPath = document.getElementById("scan-banner-path");
  const scanProgressBar = document.getElementById("scan-progressbar");
  const scanProgressFill = document.getElementById("scan-progress-fill");
  const breadcrumbList = document.getElementById("breadcrumb-list");
  const folderSummary = document.getElementById("folder-summary");
  const activeFilterChip = document.getElementById("active-filter-chip");
  const activeFilterDot = document.getElementById("active-filter-dot");
  const activeFilterText = document.getElementById("active-filter-text");
  const btnClearCat = document.getElementById("btn-clear-cat");
  const canvasStage = document.getElementById("canvas-stage");
  const canvas = document.getElementById("treemap-canvas");
  const ctx = canvas.getContext("2d");
  const emptyOverlay = document.getElementById("empty-overlay");
  const tooltip = document.getElementById("treemap-tooltip");
  const hoverCatDot = document.getElementById("hover-cat-dot");
  const hoverSize = document.getElementById("hover-size");
  const hoverPath = document.getElementById("hover-path");
  const hoverPct = document.getElementById("hover-pct");
  const diskPct = document.getElementById("disk-pct");
  const diskBarFill = document.getElementById("disk-bar-fill");
  const diskUsedLbl = document.getElementById("disk-used-lbl");
  const diskFreeLbl = document.getElementById("disk-free-lbl");
  const categoriesList = document.getElementById("categories-list");
  const btnCatAll = document.getElementById("btn-cat-all");
  const topFilesList = document.getElementById("top-files-list");
  const filesCountBadge = document.getElementById("files-count-badge");
  const fileSearch = document.getElementById("file-search");
  const browseDialog = document.getElementById("browse-dialog");
  const browsePathInput = document.getElementById("browse-path-input");
  const browseList = document.getElementById("browse-list");
  const btnBrowseUp = document.getElementById("btn-browse-up");
  const btnBrowseGo = document.getElementById("btn-browse-go");
  const btnBrowseSelect = document.getElementById("btn-browse-select");
  const optExcludeSystem = document.getElementById("opt-exclude-system");
  const optExcludeHidden = document.getElementById("opt-exclude-hidden");
  const optDepth = document.getElementById("opt-depth");
  const themeSystemLbl = document.getElementById("theme-system-lbl");

  // Fallbacks for Safari (closedby="any" & commandfor)
  if (!("closedBy" in HTMLDialogElement.prototype)) {
    const outside = (e, d) => {
      const r = d.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    for (const d of document.querySelectorAll('dialog[closedby="any"]')) {
      let downOut = false;
      d.addEventListener("pointerdown", (e) => { downOut = outside(e, d); });
      d.addEventListener("pointerup", (e) => { if (downOut && outside(e, d)) d.close(); });
    }
  }
  if (!("commandForElement" in HTMLButtonElement.prototype)) {
    document.querySelectorAll("button[commandfor][command]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const target = document.getElementById(btn.getAttribute("commandfor"));
        const cmd = btn.getAttribute("command");
        if (!target) return;
        if (cmd === "show-modal") target.showModal();
        else if (cmd === "close") target.close();
      });
    });
  }

  // Toolbar roving tabindex fallback when focusgroup is unsupported
  (function initToolbarFallback() {
    const bar = document.getElementById("main-toolbar");
    if (!bar || "focusGroup" in HTMLElement.prototype) return;
    const items = () => [...bar.querySelectorAll("button, select")];
    items().forEach((el, i) => (el.tabIndex = i === 0 ? 0 : -1));
    bar.addEventListener("focusin", ({ target }) => {
      const list = items();
      if (list.includes(target)) list.forEach((el) => (el.tabIndex = el === target ? 0 : -1));
    });
    bar.addEventListener("keydown", (e) => {
      if (e.target.tagName === "SELECT") return;
      const list = items();
      const idx = list.indexOf(document.activeElement);
      if (idx === -1) return;
      let next = -1;
      if (e.key === "ArrowRight") next = (idx + 1) % list.length;
      else if (e.key === "ArrowLeft") next = (idx - 1 + list.length) % list.length;
      else if (e.key === "Home") next = 0;
      else if (e.key === "End") next = list.length - 1;
      if (next !== -1) {
        e.preventDefault();
        list[next].focus();
      }
    });
  })();

  // Dark Mode 3-state (Modern Web Guidance dark-mode-toggle)
  const colorSchemeMeta = document.querySelector('meta[name="color-scheme"]');
  const osDark = window.matchMedia("(prefers-color-scheme: dark)");

  function syncThemeUI() {
    let stored = null;
    try { stored = localStorage.getItem("color-scheme"); } catch {}
    const mode = stored === "light" || stored === "dark" ? stored : "system";
    if (colorSchemeMeta) colorSchemeMeta.content = mode === "system" ? "light dark" : mode;
    if (themeSystemLbl) {
      themeSystemLbl.textContent = t("theme_system", { mode: osDark.matches ? t("theme_dark") : t("theme_light") });
    }
    document.querySelectorAll('input[name="theme-mode"]').forEach((r) => {
      r.checked = r.value === mode;
    });
  }

  document.querySelectorAll('input[name="theme-mode"]').forEach((r) => {
    r.addEventListener("change", () => {
      try {
        if (r.value === "system") localStorage.removeItem("color-scheme");
        else localStorage.setItem("color-scheme", r.value);
      } catch {}
      syncThemeUI();
    });
  });
  osDark.addEventListener("change", syncThemeUI);
  window.addEventListener("storage", (e) => {
    if (e.key === "color-scheme") syncThemeUI();
  });

  function catLabel(catId) {
    const def = state.catMap.get(catId);
    if (!def) return catId || "Other";
    return lang === "es" ? def.label_es : def.label_en;
  }

  function catColor(catId) {
    const def = state.catMap.get(catId);
    return def ? def.color : "#64748b";
  }

  function applyLanguage(nextLang) {
    lang = nextLang === "en" ? "en" : "es";
    try { localStorage.setItem("diskmap-lang", lang); } catch {}
    document.documentElement.lang = lang;
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.dataset.i18n;
      if (k === "empty_desc") el.innerHTML = t(k);
      else el.textContent = t(k);
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      el.placeholder = t(el.dataset.i18nPlaceholder);
    });
    document.querySelectorAll(".lang-btn").forEach((b) => {
      b.setAttribute("aria-pressed", String(b.dataset.setLang === lang));
    });
    btnScanLabel.textContent = state.running ? t("btn_stop") : t("btn_scan");
    syncThemeUI();
    if (state.treeData) {
      renderCategories();
      renderTopFiles(state.topFiles);
      renderSubbar();
    }
  }

  document.querySelectorAll(".lang-btn").forEach((btn) => {
    btn.addEventListener("click", () => applyLanguage(btn.dataset.setLang));
  });

  // =========================================================================
  // Squarified Cushion Treemap Layout & Canvas 2D Renderer
  // =========================================================================
  function squarify(items, x, y, w, h) {
    const out = [];
    if (!items.length || w <= 1 || h <= 1) return out;
    const total = items.reduce((acc, it) => acc + it.value, 0);
    if (total <= 0) return out;

    const areaScale = (w * h) / total;
    const scaled = items.map((it) => ({ ...it, area: it.value * areaScale }));

    let rx = x;
    let ry = y;
    let rw = w;
    let rh = h;
    let idx = 0;

    function worstAspect(row, sideLen) {
      if (!row.length || sideLen <= 0) return Infinity;
      let sum = 0;
      let maxA = 0;
      let minA = Infinity;
      for (const r of row) {
        sum += r.area;
        if (r.area > maxA) maxA = r.area;
        if (r.area < minA) minA = r.area;
      }
      if (minA <= 0) return Infinity;
      const s2 = sum * sum;
      const side2 = sideLen * sideLen;
      return Math.max((side2 * maxA) / s2, s2 / (side2 * minA));
    }

    while (idx < scaled.length && rw > 0.5 && rh > 0.5) {
      const horizontal = rw >= rh;
      const side = horizontal ? rh : rw;
      const row = [scaled[idx++]];

      while (idx < scaled.length) {
        const next = scaled[idx];
        const curWorst = worstAspect(row, side);
        const nextWorst = worstAspect([...row, next], side);
        if (nextWorst <= curWorst) {
          row.push(next);
          idx++;
        } else {
          break;
        }
      }

      const rowArea = row.reduce((a, r) => a + r.area, 0);
      const thick = side > 0 ? rowArea / side : 0;

      let offset = 0;
      for (const r of row) {
        const len = thick > 0 ? r.area / thick : 0;
        if (horizontal) {
          out.push({ node: r.node, x: rx, y: ry + offset, w: thick, h: len });
        } else {
          out.push({ node: r.node, x: rx + offset, y: ry, w: len, h: thick });
        }
        offset += len;
      }

      if (horizontal) {
        rx += thick;
        rw -= thick;
      } else {
        ry += thick;
        rh -= thick;
      }
    }
    return out;
  }

  function dominantCategory(node) {
    if (!node.is_dir) return node.category || "other";
    if (state.activeCategory !== "all") return state.activeCategory;
    let bestCat = "other";
    let bestSize = -1;
    const stats = node.cat_stats || {};
    for (const [k, st] of Object.entries(stats)) {
      if (st.size > bestSize) {
        bestSize = st.size;
        bestCat = k;
      }
    }
    return bestCat;
  }

  function computeLayout(rootNode, width, height) {
    const tiles = [];
    const folders = [];

    function layoutNode(node, x, y, w, h, depth) {
      if (!node || w < 2 || h < 2) return;
      const children = (node.children || []).filter((c) => c.size > 0);
      if (!node.is_dir || children.length === 0) {
        tiles.push({
          node,
          parentPath: node.is_dir ? node.path : dirOf(node.path),
          x,
          y,
          w,
          h,
          depth,
          cat: dominantCategory(node),
        });
        return;
      }

      let pad = 0;
      let headerH = 0;
      if (depth > 0 && w > 42 && h > 34) {
        pad = 2;
        headerH = state.showLabels && depth <= 2 && h > 48 && w > 72 ? 17 : 2;
        folders.push({ node, x, y, w, h, depth, headerH });
      }

      const ix = x + pad;
      const iy = y + headerH;
      const iw = Math.max(0, w - pad * 2);
      const ih = Math.max(0, h - headerH - pad);
      if (iw < 2 || ih < 2) {
        tiles.push({ node, parentPath: node.path, x, y, w, h, depth, cat: dominantCategory(node) });
        return;
      }

      const laid = squarify(
        children.map((c) => ({ node: c, value: c.size })),
        ix,
        iy,
        iw,
        ih
      );
      for (const item of laid) {
        if (item.node.is_dir && item.node.children && item.node.children.length > 0 && item.w > 10 && item.h > 10) {
          layoutNode(item.node, item.x, item.y, item.w, item.h, depth + 1);
        } else {
          tiles.push({
            node: item.node,
            parentPath: item.node.is_dir ? item.node.path : node.path,
            x: item.x,
            y: item.y,
            w: item.w,
            h: item.h,
            depth: depth + 1,
            cat: dominantCategory(item.node),
          });
        }
      }
    }

    layoutNode(rootNode, 4, 4, width - 8, height - 8, 0);
    return { tiles, folders };
  }

  function dirOf(p) {
    const i = Math.max(p.lastIndexOf("/"), p.lastIndexOf("\\"));
    return i > 0 ? p.slice(0, i) : p;
  }

  function hashOffset(str) {
    let h = 0;
    for (let i = 0; i < str.length; i++) h = (h * 31 + str.charCodeAt(i)) | 0;
    return ((Math.abs(h) % 21) - 10) * 1.4; // -14..+14 subtle shade variation
  }

  function drawCushionTile(tile, isHover, isHighlight) {
    const { x, y, w, h, cat, node } = tile;
    if (w < 0.7 || h < 0.7) return;

    const base = hexToRgb(catColor(cat));
    const delta = hashOffset(node.name || "");
    const r = clampByte(base.r + delta);
    const g = clampByte(base.g + delta);
    const b = clampByte(base.b + delta);

    if (state.cushion3D && w >= 4 && h >= 4) {
      // GrandPerspective-style luminous 3D cushion gradient (top-left light source)
      const cx = x + w * 0.34;
      const cy = y + h * 0.32;
      const rad = Math.max(w, h) * 0.85;
      const grad = ctx.createRadialGradient(cx, cy, Math.min(w, h) * 0.04, x + w * 0.52, y + h * 0.52, rad);
      grad.addColorStop(0, `rgb(${clampByte(r + 68)}, ${clampByte(g + 68)}, ${clampByte(b + 68)})`);
      grad.addColorStop(0.52, `rgb(${r}, ${g}, ${b})`);
      grad.addColorStop(1, `rgb(${clampByte(r * 0.42)}, ${clampByte(g * 0.42)}, ${clampByte(b * 0.42)})`);
      ctx.fillStyle = grad;
      ctx.fillRect(x, y, w, h);

      // Subtle top/left highlight & bottom/right shadow bevel
      ctx.strokeStyle = "rgba(0, 0, 0, 0.38)";
      ctx.lineWidth = 1;
      ctx.strokeRect(x + 0.5, y + 0.5, Math.max(0, w - 1), Math.max(0, h - 1));
    } else {
      ctx.fillStyle = `rgb(${r}, ${g}, ${b})`;
      ctx.fillRect(x, y, w, h);
      if (w >= 3 && h >= 3) {
        ctx.strokeStyle = "rgba(0, 0, 0, 0.25)";
        ctx.lineWidth = 0.8;
        ctx.strokeRect(x + 0.4, y + 0.4, w - 0.8, h - 0.8);
      }
    }

    if (isHover || isHighlight) {
      ctx.save();
      ctx.fillStyle = isHighlight ? "rgba(255, 255, 255, 0.24)" : "rgba(255, 255, 255, 0.16)";
      ctx.fillRect(x, y, w, h);
      ctx.strokeStyle = "#ffffff";
      ctx.lineWidth = isHighlight ? 2.6 : 1.8;
      ctx.strokeRect(x + 1, y + 1, Math.max(0, w - 2), Math.max(0, h - 2));
      ctx.restore();
    }

    if (state.showLabels && w >= 66 && h >= 26) {
      ctx.save();
      ctx.beginPath();
      ctx.rect(x + 3, y + 2, w - 6, h - 4);
      ctx.clip();
      ctx.font = "600 11px -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif";
      ctx.fillStyle = "rgba(0, 0, 0, 0.55)";
      ctx.fillText(node.name, x + 6, y + 15);
      ctx.fillStyle = "#ffffff";
      ctx.fillText(node.name, x + 5, y + 14);
      if (h >= 38) {
        ctx.font = "500 10px ui-monospace, SF Mono, monospace";
        ctx.fillStyle = "rgba(255, 255, 255, 0.88)";
        ctx.fillText(formatBytes(node.size), x + 5, y + 27);
      }
      ctx.restore();
    }
  }

  let layoutCache = { tiles: [], folders: [] };

  function renderTreemap(recompute = true) {
    const rect = canvasStage.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    if (canvas.width !== Math.round(rect.width * dpr) || canvas.height !== Math.round(rect.height * dpr)) {
      canvas.width = Math.round(rect.width * dpr);
      canvas.height = Math.round(rect.height * dpr);
      recompute = true;
    }

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.fillStyle = "#11131a";
    ctx.fillRect(0, 0, rect.width, rect.height);

    if (!state.treeData || !state.treeData.tree || state.treeData.tree.size <= 0) {
      emptyOverlay.hidden = false;
      state.rects = [];
      return;
    }
    emptyOverlay.hidden = true;

    if (recompute) {
      layoutCache = computeLayout(state.treeData.tree, rect.width, rect.height);
      state.rects = layoutCache.tiles;
    }

    // Draw folder frames first
    for (const f of layoutCache.folders) {
      ctx.fillStyle = "rgba(255, 255, 255, 0.06)";
      ctx.fillRect(f.x, f.y, f.w, f.h);
      ctx.strokeStyle = "rgba(255, 255, 255, 0.28)";
      ctx.lineWidth = 1;
      ctx.strokeRect(f.x + 0.5, f.y + 0.5, f.w - 1, f.h - 1);
      if (f.headerH > 10 && f.w > 64) {
        ctx.save();
        ctx.beginPath();
        ctx.rect(f.x + 4, f.y + 1, f.w - 8, f.headerH);
        ctx.clip();
        ctx.font = "700 10.5px -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif";
        ctx.fillStyle = "#e2e8f0";
        ctx.fillText(`${f.node.name} (${formatBytes(f.node.size)})`, f.x + 5, f.y + 12.5);
        ctx.restore();
      }
    }

    // Draw file/leaf tiles
    for (const tile of layoutCache.tiles) {
      const isHover = state.hoveredRect === tile;
      const isHighlight = state.highlightedPath && tile.node.path === state.highlightedPath;
      drawCushionTile(tile, isHover, isHighlight);
    }
  }

  function hitTest(clientX, clientY) {
    const r = canvas.getBoundingClientRect();
    const x = clientX - r.left;
    const y = clientY - r.top;
    for (let i = state.rects.length - 1; i >= 0; i--) {
      const tRect = state.rects[i];
      if (x >= tRect.x && x <= tRect.x + tRect.w && y >= tRect.y && y <= tRect.y + tRect.h) {
        return { tile: tRect, lx: x, ly: y, stageW: r.width, stageH: r.height };
      }
    }
    return null;
  }

  canvas.addEventListener("mousemove", (e) => {
    const hit = hitTest(e.clientX, e.clientY);
    const prev = state.hoveredRect;
    state.hoveredRect = hit ? hit.tile : null;
    if (prev !== state.hoveredRect) renderTreemap(false);

    if (!hit) {
      tooltip.hidden = true;
      return;
    }
    const { tile, lx, ly, stageW, stageH } = hit;
    const total = (state.treeData && state.treeData.tree && state.treeData.tree.size) || 1;
    const pct = ((tile.node.size / total) * 100).toFixed(1);
    const col = catColor(tile.cat);

    hoverCatDot.style.background = col;
    hoverSize.textContent = formatBytes(tile.node.size);
    hoverPath.textContent = tile.node.path;
    hoverPct.textContent = `${pct}% · ${tile.node.is_dir ? t("dir_tag") : catLabel(tile.cat)}`;

    tooltip.hidden = false;
    tooltip.innerHTML = `
      <div class="tt-name">${escapeHtml(tile.node.name)}</div>
      <div class="tt-meta">${formatBytes(tile.node.size)} (${pct}%) · ${escapeHtml(tile.node.is_dir ? t("dir_tag") : catLabel(tile.cat))}</div>
    `;
    const tx = Math.min(stageW - tooltip.offsetWidth - 12, lx + 14);
    const ty = Math.min(stageH - tooltip.offsetHeight - 12, ly + 14);
    tooltip.style.left = `${Math.max(8, tx)}px`;
    tooltip.style.top = `${Math.max(8, ty)}px`;
  });

  canvas.addEventListener("mouseleave", () => {
    state.hoveredRect = null;
    tooltip.hidden = true;
    renderTreemap(false);
  });

  canvas.addEventListener("click", (e) => {
    const hit = hitTest(e.clientX, e.clientY);
    if (!hit) return;
    const { tile } = hit;
    const targetDir = tile.node.is_dir ? tile.node.path : tile.parentPath;
    if (targetDir && targetDir !== state.currentPath) {
      loadTree(targetDir);
    }
  });

  canvas.addEventListener("contextmenu", (e) => {
    e.preventDefault();
    goUpOneLevel();
  });

  // =========================================================================
  // UI Rendering (Breadcrumbs, Disk Bar, Categories, Top Files)
  // =========================================================================
  function renderSubbar() {
    breadcrumbList.innerHTML = (state.breadcrumbs || [])
      .map((c, idx, arr) => {
        const isCurrent = idx === arr.length - 1;
        return `<li><a href="#${encodeURIComponent(c.path)}" data-crumb-path="${escapeHtml(c.path)}"${isCurrent ? ' aria-current="page"' : ""}>${escapeHtml(c.name)}</a></li>`;
      })
      .join("");

    breadcrumbList.querySelectorAll("a[data-crumb-path]").forEach((a) => {
      a.addEventListener("click", (e) => {
        e.preventDefault();
        loadTree(a.dataset.crumbPath);
      });
    });

    const atRoot = !state.breadcrumbs || state.breadcrumbs.length <= 1;
    btnUp.setAttribute("aria-disabled", String(atRoot));
    btnRoot.setAttribute("aria-disabled", String(atRoot));

    if (state.treeData && state.treeData.tree) {
      folderSummary.textContent = t("folder_summary", {
        size: formatBytes(state.treeData.tree.size),
        files: formatCount(state.treeData.tree.files_count),
      });
    } else {
      folderSummary.textContent = "";
    }

    if (state.activeCategory !== "all") {
      activeFilterChip.hidden = false;
      activeFilterDot.style.background = catColor(state.activeCategory);
      activeFilterText.textContent = catLabel(state.activeCategory);
    } else {
      activeFilterChip.hidden = true;
    }
  }

  function renderDiskUsage(disk) {
    if (!disk || !disk.total_bytes) {
      diskPct.textContent = "—";
      diskBarFill.style.width = "0%";
      diskUsedLbl.textContent = "—";
      diskFreeLbl.textContent = "—";
      return;
    }
    const pct = Math.min(100, (disk.used_bytes / disk.total_bytes) * 100);
    diskPct.textContent = `${pct.toFixed(1)}%`;
    diskBarFill.style.width = `${pct.toFixed(1)}%`;
    diskUsedLbl.textContent = t("used_lbl", { v: formatBytes(disk.used_bytes) });
    diskFreeLbl.textContent = t("free_lbl", { v: formatBytes(disk.free_bytes) });
  }

  function renderCategories() {
    const stats = (state.treeData && state.treeData.cat_stats) || {};
    const total = (state.treeData && state.treeData.total_size) || 0;

    const rows = state.categories
      .map((c) => {
        const st = stats[c.id] || { size: 0, count: 0 };
        return { def: c, size: st.size, count: st.count };
      })
      .sort((a, b) => b.size - a.size);

    categoriesList.innerHTML = rows
      .map(({ def, size, count }) => {
        const pct = total > 0 ? (size / total) * 100 : 0;
        const pressed = state.activeCategory === def.id;
        return `
          <button type="button" class="cat-row" data-cat-id="${escapeHtml(def.id)}" aria-pressed="${pressed}">
            <div class="cat-row-top">
              <span class="cat-row-label">
                <span class="cat-dot" style="background:${escapeHtml(def.color)}"></span>
                <span>${escapeHtml(catLabel(def.id))}</span>
              </span>
              <span class="mono">${formatBytes(size)} <span class="muted">(${pct.toFixed(0)}%)</span></span>
            </div>
            <div class="cat-bar-track">
              <div class="cat-bar-fill" style="width:${Math.max(size > 0 ? 2 : 0, pct).toFixed(1)}%;background:${escapeHtml(def.color)}"></div>
            </div>
          </button>
        `;
      })
      .join("");

    categoriesList.querySelectorAll(".cat-row").forEach((btn) => {
      btn.addEventListener("click", () => {
        const cid = btn.dataset.catId;
        state.activeCategory = state.activeCategory === cid ? "all" : cid;
        loadTree(state.currentPath);
      });
    });
  }

  function renderTopFiles(files) {
    const list = files || [];
    filesCountBadge.textContent = String(list.length);
    if (list.length === 0) {
      topFilesList.innerHTML = `<p class="muted" style="text-align:center;margin:14px 0;">${escapeHtml(t("no_files"))}</p>`;
      return;
    }
    topFilesList.innerHTML = list
      .map((f) => {
        const col = catColor(f.category);
        const parent = dirOf(f.path);
        return `
          <button type="button" class="file-row" data-file-path="${escapeHtml(f.path)}" data-file-dir="${escapeHtml(parent)}">
            <div class="file-row-left">
              <span class="cat-dot" style="background:${escapeHtml(col)}"></span>
              <div class="file-row-text">
                <div class="file-row-name" title="${escapeHtml(f.name)}">${escapeHtml(f.name)}</div>
                <div class="file-row-dir mono" title="${escapeHtml(parent)}">${escapeHtml(parent)}</div>
              </div>
            </div>
            <span class="file-row-size mono">${formatBytes(f.size)}</span>
          </button>
        `;
      })
      .join("");

    topFilesList.querySelectorAll(".file-row").forEach((btn) => {
      btn.addEventListener("mouseenter", () => {
        state.highlightedPath = btn.dataset.filePath;
        renderTreemap(false);
      });
      btn.addEventListener("mouseleave", () => {
        state.highlightedPath = null;
        renderTreemap(false);
      });
      btn.addEventListener("click", () => {
        const dir = btn.dataset.fileDir;
        state.highlightedPath = btn.dataset.filePath;
        if (dir && dir !== state.currentPath) {
          loadTree(dir);
        } else {
          renderTreemap(false);
        }
      });
    });
  }

  // =========================================================================
  // Data Fetching, Search & SSE Live Scan Progress
  // =========================================================================
  async function loadTree(targetPath = "") {
    const params = new URLSearchParams();
    if (targetPath) params.set("path", targetPath);
    if (state.activeCategory !== "all") params.set("category", state.activeCategory);
    if (state.excludeHidden) params.set("exclude_hidden", "true");
    params.set("max_depth", String(state.maxDepth));

    const res = await fetch(`/api/tree?${params.toString()}`);
    if (!res.ok) return;
    const data = await res.json();
    state.hasSnapshot = Boolean(data.has_snapshot);
    if (!data.has_snapshot || !data.tree) {
      state.treeData = null;
      renderTreemap(true);
      return;
    }

    state.treeData = data;
    state.rootPath = data.root_path || "";
    state.currentPath = data.tree.path || "";
    state.breadcrumbs = data.breadcrumbs || [];
    state.topFiles = data.top_files || [];

    renderSubbar();
    renderDiskUsage(data.disk);
    renderCategories();
    if (state.searchQuery) {
      runSearch();
    } else {
      renderTopFiles(state.topFiles);
    }
    renderTreemap(true);
  }

  let searchTimer = null;
  async function runSearch() {
    const q = state.searchQuery.trim();
    if (!q) {
      renderTopFiles(state.topFiles);
      return;
    }
    const params = new URLSearchParams({ q });
    if (state.currentPath) params.set("path", state.currentPath);
    if (state.activeCategory !== "all") params.set("category", state.activeCategory);
    if (state.excludeHidden) params.set("exclude_hidden", "true");
    const res = await fetch(`/api/search?${params.toString()}`);
    if (!res.ok) return;
    const data = await res.json();
    renderTopFiles(data.results || []);
  }

  fileSearch.addEventListener("input", () => {
    state.searchQuery = fileSearch.value;
    clearTimeout(searchTimer);
    searchTimer = setTimeout(runSearch, 200);
  });

  function goUpOneLevel() {
    if (!state.breadcrumbs || state.breadcrumbs.length <= 1) return;
    const parent = state.breadcrumbs[state.breadcrumbs.length - 2];
    if (parent) loadTree(parent.path);
  }

  btnUp.addEventListener("click", () => {
    if (btnUp.getAttribute("aria-disabled") === "true") return;
    goUpOneLevel();
  });

  btnRoot.addEventListener("click", () => {
    if (btnRoot.getAttribute("aria-disabled") === "true") return;
    loadTree(state.rootPath);
  });

  btnCushion.addEventListener("click", () => {
    state.cushion3D = !state.cushion3D;
    btnCushion.setAttribute("aria-pressed", String(state.cushion3D));
    renderTreemap(false);
  });

  btnLabels.addEventListener("click", () => {
    state.showLabels = !state.showLabels;
    btnLabels.setAttribute("aria-pressed", String(state.showLabels));
    renderTreemap(true);
  });

  function setExcludeHidden(val) {
    state.excludeHidden = Boolean(val);
    if (btnHideHidden) btnHideHidden.setAttribute("aria-pressed", String(state.excludeHidden));
    if (optExcludeHidden) optExcludeHidden.checked = state.excludeHidden;
    if (state.hasSnapshot) loadTree(state.currentPath);
  }

  if (btnHideHidden) {
    btnHideHidden.addEventListener("click", () => setExcludeHidden(!state.excludeHidden));
  }
  if (optExcludeHidden) {
    optExcludeHidden.addEventListener("change", () => setExcludeHidden(optExcludeHidden.checked));
  }

  btnCatAll.addEventListener("click", () => {
    state.activeCategory = "all";
    loadTree(state.currentPath);
  });

  btnClearCat.addEventListener("click", () => {
    state.activeCategory = "all";
    loadTree(state.currentPath);
  });

  optExcludeSystem.addEventListener("change", () => {
    state.excludeSystem = optExcludeSystem.checked;
  });

  optDepth.addEventListener("change", () => {
    state.maxDepth = Number(optDepth.value) || 3;
    if (state.hasSnapshot) loadTree(state.currentPath);
  });

  async function startOrStopScan(customPath = null) {
    if (state.running && !customPath) {
      await fetch("/api/scan/stop", { method: "POST" });
      return;
    }
    const target = customPath || rootSelect.value;
    if (!target) return;
    const res = await fetch("/api/scan/start", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        path: target,
        exclude_system: state.excludeSystem,
        exclude_hidden: state.excludeHidden,
      }),
    });
    if (res.ok) {
      updateScanStatus(await res.json());
    }
  }

  btnScan.addEventListener("click", () => startOrStopScan());
  btnEmptyScan.addEventListener("click", () => startOrStopScan());

  function updateScanStatus(st) {
    const wasRunning = state.running;
    state.running = Boolean(st.running);
    btnScan.classList.toggle("scanning", state.running);
    btnScanLabel.textContent = state.running ? t("btn_stop") : t("btn_scan");
    scanBanner.hidden = !state.running;

    if (state.running) {
      const pct = Math.max(0, Math.min(99, Number(st.progress_pct || 0)));
      const pctLabel = `${Math.round(pct)}%`;
      if (scanBannerPct) scanBannerPct.textContent = pctLabel;
      if (scanProgressFill) scanProgressFill.style.width = `${pct.toFixed(1)}%`;
      if (scanProgressBar) scanProgressBar.setAttribute("aria-valuenow", String(Math.round(pct)));
      const estPart = st.estimated_bytes > 0 ? ` / ${formatBytes(st.estimated_bytes)}` : "";
      scanBannerStats.textContent = `${formatCount(st.files_scanned)} · ${formatBytes(st.bytes_scanned)}${estPart} · ${Number(st.elapsed_sec || 0).toFixed(1)}s`;
      scanBannerPath.textContent = st.current_path || st.root_path || "";
    }

    if (wasRunning && !state.running && st.has_snapshot) {
      state.activeCategory = "all";
      liveStatus.textContent = t("scan_done_announce");
      loadTree("");
    }
  }

  function connectEvents() {
    const es = new EventSource("/api/events");
    es.onmessage = (evt) => {
      try {
        updateScanStatus(JSON.parse(evt.data));
      } catch {}
    };
    es.onerror = () => {
      es.close();
      setTimeout(connectEvents, 3000);
    };
  }

  // Folder Browser Modal
  let browseParent = "/";
  async function loadBrowseDir(path) {
    const res = await fetch(`/api/browse?path=${encodeURIComponent(path || "")}`);
    if (!res.ok) return;
    const data = await res.json();
    browsePathInput.value = data.path;
    browseParent = data.parent || "/";
    browseList.innerHTML = (data.dirs || [])
      .map((d) => `<button type="button" class="browse-item" data-bpath="${escapeHtml(d.path)}">📁 ${escapeHtml(d.name)}</button>`)
      .join("") || `<div class="muted" style="padding:12px;">—</div>`;
    browseList.querySelectorAll(".browse-item").forEach((btn) => {
      btn.addEventListener("click", () => loadBrowseDir(btn.dataset.bpath));
    });
  }

  btnBrowse.addEventListener("click", () => {
    loadBrowseDir(rootSelect.value || "/");
    browseDialog.showModal();
  });
  btnBrowseUp.addEventListener("click", () => loadBrowseDir(browseParent));
  btnBrowseGo.addEventListener("click", () => loadBrowseDir(browsePathInput.value));
  btnBrowseSelect.addEventListener("click", () => {
    const chosen = browsePathInput.value.trim();
    browseDialog.close();
    if (!chosen) return;
    if (![...rootSelect.options].some((o) => o.value === chosen)) {
      const opt = document.createElement("option");
      opt.value = chosen;
      opt.textContent = chosen;
      rootSelect.appendChild(opt);
    }
    rootSelect.value = chosen;
    startOrStopScan(chosen);
  });

  // Resize observer for crisp HiDPI Canvas redraw
  new ResizeObserver(() => renderTreemap(true)).observe(canvasStage);

  async function bootstrap() {
    applyLanguage(lang);
    const res = await fetch("/api/bootstrap");
    const data = await res.json();
    state.roots = data.roots || [];
    state.categories = data.categories || [];
    state.catMap = new Map(state.categories.map((c) => [c.id, c]));

    rootSelect.innerHTML = state.roots
      .map((r) => `<option value="${escapeHtml(r.path)}">${escapeHtml(r.name)} (${escapeHtml(r.path)})</option>`)
      .join("");

    if (data.status) {
      updateScanStatus(data.status);
      if (data.status.root_path && [...rootSelect.options].some((o) => o.value === data.status.root_path)) {
        rootSelect.value = data.status.root_path;
      }
      if (data.status.has_snapshot) {
        await loadTree("");
      } else if (state.roots.length > 0) {
        renderDiskUsage(state.roots[0]);
      }
    }
    connectEvents();
  }

  bootstrap();
})();
