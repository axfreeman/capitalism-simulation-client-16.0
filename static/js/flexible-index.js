(() => {
  const canvas = document.getElementById("flexible-panels");
  if (!canvas) return;

  const panels = Array.from(canvas.querySelectorAll(".flex-panel"));
  if (panels.length === 0) return;

  const STORAGE_KEY = canvas.dataset.storageKey || "flexible-index-layout:v1";
  const GAP = 14;
  const MAX_PER_ROW = 3;
  const BASE_Z = 10;

  let topZ = BASE_Z;
  let activeDrag = null;

  function readSavedLayout() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return null;
      const parsed = JSON.parse(raw);
      return parsed && typeof parsed === "object" ? parsed : null;
    } catch (_) {
      return null;
    }
  }

  function saveLayoutToStorage(panelsList) {
    const payload = {};
    panelsList.forEach((panel) => {
      const key = panel.dataset.panelKey;
      if (!key) return;
      payload[key] = {
        x: Number(panel.dataset.x || 0),
        y: Number(panel.dataset.y || 0),
        z: Number(panel.style.zIndex || BASE_Z),
      };
    });

    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(payload));
    } catch (_) {
      // Ignore quota or restricted storage errors.
    }
    return payload;
  }

  function setPanelPos(panel, x, y) {
    const clampedX = Math.max(0, Math.round(x));
    const clampedY = Math.max(0, Math.round(y));
    panel.dataset.x = String(clampedX);
    panel.dataset.y = String(clampedY);
    panel.style.transform = `translate3d(${clampedX}px, ${clampedY}px, 0)`;
  }

  function bringToFront(panel) {
    topZ += 1;
    panel.style.zIndex = String(topZ);
  }

  function measurePanels(panelsList) {
    const sizes = new Map();
    const prevWidth = canvas.style.width;
    canvas.style.width = "max-content";

    panelsList.forEach((panel) => {
      const rect = panel.getBoundingClientRect();
      sizes.set(panel, {
        width: Math.ceil(rect.width),
        height: Math.ceil(rect.height),
      });
    });

    canvas.style.width = prevWidth;
    return sizes;
  }

  function layoutInitialPanels(panelsList) {
    const canvasWidth = Math.max(0, canvas.clientWidth);
    const sizes = measurePanels(panelsList);

    const regularPanels = panelsList.filter(
      (panel) => panel.dataset.fullWidth !== "true" && panel.dataset.panelKey !== "commodities"
    );
    const fullPanels = panelsList.filter((panel) => !regularPanels.includes(panel));

    const rows = [];
    let currentRow = [];
    let currentWidth = 0;

    regularPanels.forEach((panel) => {
      const { width, height } = sizes.get(panel);
      const nextWidth = currentRow.length === 0 ? width : currentWidth + GAP + width;

      if (
        currentRow.length > 0 &&
        (currentRow.length >= MAX_PER_ROW || (canvasWidth > 0 && nextWidth > canvasWidth))
      ) {
        rows.push(currentRow);
        currentRow = [{ panel, width, height }];
        currentWidth = width;
      } else {
        currentRow.push({ panel, width, height });
        currentWidth = nextWidth;
      }
    });
    if (currentRow.length > 0) {
      rows.push(currentRow);
    }

    let yCursor = 0;
    rows.forEach((row) => {
      const rowWidth = row.reduce((sum, item, idx) => sum + item.width + (idx > 0 ? GAP : 0), 0);
      const rowHeight = row.reduce((max, item) => Math.max(max, item.height), 0);
      const startX = Math.max(0, (canvasWidth - rowWidth) / 2);

      let xCursor = startX;
      row.forEach(({ panel, width }) => {
        setPanelPos(panel, xCursor, yCursor);
        if (!panel.style.zIndex) {
          panel.style.zIndex = String(BASE_Z);
        }
        xCursor += width + GAP;
      });

      yCursor += rowHeight + GAP;
    });

    fullPanels.forEach((panel) => {
      const { height } = sizes.get(panel);
      panel.style.width = `${canvasWidth}px`;
      setPanelPos(panel, 0, yCursor);
      if (!panel.style.zIndex) {
        panel.style.zIndex = String(BASE_Z);
      }
      yCursor += height + GAP;
    });
  }

  function applySavedLayout(panelsList, saved) {
    if (!saved) return false;
    let appliedAny = false;
    let maxZ = topZ;

    panelsList.forEach((panel) => {
      const key = panel.dataset.panelKey;
      const entry = key ? saved[key] : null;
      if (!entry || typeof entry.x !== "number" || typeof entry.y !== "number") return;

      setPanelPos(panel, entry.x, entry.y);
      if (typeof entry.z === "number" && Number.isFinite(entry.z) && entry.z > 0) {
        panel.style.zIndex = String(entry.z);
        maxZ = Math.max(maxZ, entry.z);
      }
      appliedAny = true;
    });

    topZ = maxZ;
    return appliedAny;
  }

  function updateCanvasBounds(panelsList) {
    let maxRight = canvas.clientWidth;
    let maxBottom = 0;

    panelsList.forEach((panel) => {
      const x = Number(panel.dataset.x || 0);
      const y = Number(panel.dataset.y || 0);
      const rect = panel.getBoundingClientRect();
      maxRight = Math.max(maxRight, x + rect.width + GAP);
      maxBottom = Math.max(maxBottom, y + rect.height + GAP);
    });

    canvas.style.minHeight = `${Math.ceil(maxBottom)}px`;
    canvas.style.minWidth = `${Math.ceil(maxRight)}px`;
  }

  function attachDragHandlers(panel) {
    const handle = panel.querySelector("[data-drag-handle]") || panel;

    handle.addEventListener("pointerdown", (event) => {
      if (event.button !== 0 && event.pointerType === "mouse") return;
      if (event.target.closest("button, a, input, select, textarea")) return;

      event.preventDefault();
      bringToFront(panel);

      activeDrag = {
        panel,
        pointerId: event.pointerId,
        startClientX: event.clientX,
        startClientY: event.clientY,
        originX: Number(panel.dataset.x || 0),
        originY: Number(panel.dataset.y || 0),
      };

      panel.classList.add("is-dragging");
      handle.setPointerCapture(event.pointerId);
    });

    handle.addEventListener("pointermove", (event) => {
      if (!activeDrag || activeDrag.panel !== panel || activeDrag.pointerId !== event.pointerId) return;

      const dx = event.clientX - activeDrag.startClientX;
      const dy = event.clientY - activeDrag.startClientY;
      setPanelPos(panel, activeDrag.originX + dx, activeDrag.originY + dy);
      updateCanvasBounds(panels);
    });

    const finishDrag = (event) => {
      if (!activeDrag || activeDrag.panel !== panel || activeDrag.pointerId !== event.pointerId) return;

      if (handle.hasPointerCapture(event.pointerId)) {
        handle.releasePointerCapture(event.pointerId);
      }
      panel.classList.remove("is-dragging");
      activeDrag = null;

      updateCanvasBounds(panels);
      saveLayoutToStorage(panels);
    };

    handle.addEventListener("pointerup", finishDrag);
    handle.addEventListener("pointercancel", finishDrag);
  }

  function resetLayout() {
    try {
      localStorage.removeItem(STORAGE_KEY);
    } catch (_) {
      // Ignore storage errors.
    }
    topZ = BASE_Z;
    panels.forEach((panel) => {
      panel.style.width = "";
      panel.style.zIndex = String(BASE_Z);
    });
    layoutInitialPanels(panels);
    updateCanvasBounds(panels);
  }

  function init() {
    panels.forEach((panel, idx) => {
      panel.style.zIndex = String(BASE_Z + idx);
      attachDragHandlers(panel);
    });
    topZ = BASE_Z + panels.length;

    canvas.classList.add("flex-canvas--freeform");
    layoutInitialPanels(panels);

    const saved = readSavedLayout();
    applySavedLayout(panels, saved);

    updateCanvasBounds(panels);
    canvas.classList.add("is-ready");

    const resetBtn = document.querySelector("[data-reset-layout]");
    if (resetBtn) {
      resetBtn.addEventListener("click", resetLayout);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init, { once: true });
  } else {
    init();
  }
})();