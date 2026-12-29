(() => {
  const grid = document.getElementById("flexible-panels");
  if (!grid) return;

  const REORDER_URL = "/flexible-index/reorder";
  let draggedPanel = null;
  let dragStartPoint = null;

  const getPanels = () => Array.from(grid.querySelectorAll(".flex-panel"));

  const getOrder = () =>
    getPanels()
      .map((el) => el.dataset.panelKey)
      .filter(Boolean);

  const postOrder = async (order) => {
    if (!Array.isArray(order) || order.length === 0) return false;

    try {
      const resp = await fetch(REORDER_URL, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ order }),
      });
      if (!resp.ok) {
        console.error("Failed to persist panel order:", resp.status);
        return false;
      }
      return true;
    } catch (err) {
      console.error("Error persisting panel order:", err);
      return false;
    }
  };

  const clearDropTargets = () => {
    getPanels().forEach((el) => el.classList.remove("is-drop-target"));
  };

  // Prevent browser ghost-drag on links inside panels while keeping normal clicks intact.
  grid.querySelectorAll("a").forEach((link) => {
    link.setAttribute("draggable", "false");
  });

  grid.addEventListener("pointerdown", (e) => {
    if (e.target.closest(".flex-remove-btn, button, select, input, textarea")) {
      dragStartPoint = null;
      return;
    }
    dragStartPoint = { x: e.clientX, y: e.clientY };
  });

  grid.addEventListener("dragstart", (e) => {
    if (e.target.closest(".flex-remove-btn, button, select, input, textarea")) {
      e.preventDefault();
      return;
    }

    const panel = e.target.closest(".flex-panel");
    if (!panel) return;

    // If the user is on a link and barely moved, let it behave like a click.
    if (e.target.closest("a") && dragStartPoint) {
      const dx = Math.abs(e.clientX - dragStartPoint.x);
      const dy = Math.abs(e.clientY - dragStartPoint.y);
      if (dx < 4 && dy < 4) {
        e.preventDefault();
        return;
      }
    }

    draggedPanel = panel;
    panel.classList.add("is-dragging");

    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = "move";
      e.dataTransfer.setData("text/plain", panel.dataset.panelKey || "");
    }
  });

  grid.addEventListener("dragover", (e) => {
    if (!draggedPanel) return;

    const target = e.target.closest(".flex-panel");
    if (!target || target === draggedPanel) return;

    e.preventDefault();
    clearDropTargets();
    target.classList.add("is-drop-target");

    if (e.dataTransfer) {
      e.dataTransfer.dropEffect = "move";
    }
  });

  grid.addEventListener("drop", async (e) => {
    if (!draggedPanel) return;
    e.preventDefault();

    const target = e.target.closest(".flex-panel");
    if (target && target !== draggedPanel) {
      const rect = target.getBoundingClientRect();
      const before = e.clientY < rect.top + rect.height / 2;
      grid.insertBefore(draggedPanel, before ? target : target.nextSibling);
      await postOrder(getOrder());
    }

    clearDropTargets();
  });

  grid.addEventListener("dragend", () => {
    if (draggedPanel) {
      draggedPanel.classList.remove("is-dragging");
      draggedPanel = null;
    }
    dragStartPoint = null;
    clearDropTargets();
  });

  // Remove panel and persist updated order
  grid.addEventListener("click", async (e) => {
    const btn = e.target.closest(".flex-remove-btn");
    if (!btn) return;

    const panel = btn.closest(".flex-panel");
    if (!panel) return;

    panel.remove();
    await postOrder(getOrder());
  });

  // Add panel (deduped by data-panel-key) and reload so the server renders its partial
  const addBtn = document.getElementById("add-panel-btn");
  const addSelect = document.getElementById("add-panel-select");

  if (addBtn && addSelect) {
    addBtn.addEventListener("click", async () => {
      const key = addSelect.value;
      if (!key) return;

      const existing = getOrder();
      if (existing.includes(key)) return;

      const ok = await postOrder([...existing, key]);
      if (ok) {
        window.location.reload();
      }
    });
  }
})();