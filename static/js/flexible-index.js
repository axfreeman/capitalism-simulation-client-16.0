(() => {
  const canvas = document.getElementById("flexible-panels");
  if (!canvas) return;

  const panels = Array.from(canvas.querySelectorAll(".flex-panel"));
  if (!panels.length) return;

  let topZ = 10;
  let hasInitializedLayout = false;

  function setPanelPos(panel, x, y) {
    panel.dataset.x = String(x);
    panel.dataset.y = String(y);
    panel.style.transform = `translate3d(${x}px, ${y}px, 0)`;
  }

  function updateCanvasBounds(panelsList) {
    let maxBottom = 0;

    panelsList.forEach((panel) => {
      const y = Number(panel.dataset.y || 0);
      const height = panel.offsetHeight || 0;
      maxBottom = Math.max(maxBottom, y + height);
    });

    canvas.style.minHeight = `${Math.max(480, maxBottom + 32)}px`;
  }

  function layoutInitialPanels(container, panelList) {
    const gap = 14;
    const canvasWidth = container.clientWidth || 960;
    const fullPanels = panelList.filter((p) => p.classList.contains("flex-panel--full"));
    const regularPanels = panelList.filter((p) => !p.classList.contains("flex-panel--full"));

    // Measure while still in normal flow so auto-fit card dimensions are accurate.
// Measure shrink-wrapped content widths while still in normal flow.
    const sizes = new Map();
    panelList.forEach((panel) => {
      const prevWidth = panel.style.width;
      const prevMaxWidth = panel.style.maxWidth;
      panel.style.width = "max-content";
      panel.style.maxWidth = `${canvasWidth}px`;

      const rect = panel.getBoundingClientRect();
      sizes.set(panel, {
        width: Math.ceil(rect.width || panel.offsetWidth || 320),
        height: Math.ceil(rect.height || panel.offsetHeight || 180),
      });

      panel.style.width = prevWidth;
      panel.style.maxWidth = prevMaxWidth;
    });
    // Group regular panels into rows that fit inside canvasWidth.
const maxPerRow = 3;
const rows = [];
let currentRow = [];
let currentWidth = 0;

regularPanels.forEach((panel) => {
  const { width, height } = sizes.get(panel);
  const nextWidth = currentRow.length === 0 ? width : currentWidth + gap + width;

  if (
    currentRow.length > 0 &&
    (currentRow.length >= maxPerRow || nextWidth > canvasWidth)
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
    let y = 0;
    let maxBottom = 0;

rows.forEach((row, rowIndex) => {
  const rowWidth = row.reduce((sum, item, idx) => sum + item.width + (idx > 0 ? gap : 0), 0);
  const rowHeight = row.reduce((max, item) => Math.max(max, item.height), 0);
  const startX = Math.max(0, Math.floor((canvasWidth - rowWidth) / 2));

  console.debug("flex-pack row", {
    rowIndex,
    canvasWidth,
    rowWidth,
    startX,
    widths: row.map((item) => item.width),
  });

      let x = startX;
      row.forEach(({ panel, width }) => {
        setPanelPos(panel, x, y);
        x += width + gap;
      });

      y += rowHeight + gap;
      maxBottom = Math.max(maxBottom, y - gap);
    });

    fullPanels.forEach((panel) => {
      const { height } = sizes.get(panel);
      panel.style.boxSizing = "border-box";
      panel.style.width = "100%";
      setPanelPos(panel, 0, y);
      y += height + gap;
      maxBottom = Math.max(maxBottom, y - gap);
    });

    container.style.minHeight = `${Math.max(480, maxBottom + 32)}px`;
  }

  function runInitialLayout() {
    if (hasInitializedLayout) return;
    hasInitializedLayout = true;

    // 1. Measure & pack before switching to position: absolute.
    layoutInitialPanels(canvas, panels);

    // 2. Enable freeform canvas mode.
    canvas.classList.remove("flex-grid");
    canvas.classList.add("flex-canvas--freeform");
  }

  if (document.readyState === "complete") {
    runInitialLayout();
  } else {
    window.addEventListener("load", runInitialLayout, { once: true });
  }

  // 3. Generic pointer-event drag (allows overlap and preserves links/controls).
  canvas.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 && e.pointerType === "mouse") return;

    const panel = e.target.closest(".flex-panel");
    if (!panel || !canvas.contains(panel)) return;
    if (e.target.closest("a, button, input, select, textarea, label")) return;

    e.preventDefault();

    panel.style.zIndex = String(++topZ);

    const startX = e.clientX;
    const startY = e.clientY;
    const origX = Number(panel.dataset.x || 0);
    const origY = Number(panel.dataset.y || 0);

    try {
      panel.setPointerCapture(e.pointerId);
    } catch (_) {
      // Ignore if synthetic/unsupported pointer id.
    }
    panel.classList.add("is-dragging");

    const onMove = (moveEvent) => {
      if (moveEvent.pointerId !== e.pointerId) return;
      const nextX = Math.max(0, origX + (moveEvent.clientX - startX));
      const nextY = Math.max(0, origY + (moveEvent.clientY - startY));
      setPanelPos(panel, nextX, nextY);
    };

    const finish = (endEvent) => {
      if (endEvent.pointerId !== e.pointerId) return;
      panel.classList.remove("is-dragging");
      try {
        if (panel.hasPointerCapture(e.pointerId)) {
          panel.releasePointerCapture(e.pointerId);
        }
      } catch (_) {
        // Ignore if already released.
      }
      canvas.removeEventListener("pointermove", onMove);
      canvas.removeEventListener("pointerup", finish);
      canvas.removeEventListener("pointercancel", finish);
      panel.removeEventListener("pointermove", onMove);
      panel.removeEventListener("pointerup", finish);
      panel.removeEventListener("pointercancel", finish);
      updateCanvasBounds(panels);
    };

    panel.addEventListener("pointermove", onMove);
    panel.addEventListener("pointerup", finish);
    panel.addEventListener("pointercancel", finish);
  });
})();