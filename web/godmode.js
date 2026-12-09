(() => {
  const STORAGE_KEY = "islandsim_god_pass";

  const btnGod = document.getElementById("btn-god");
  const drawer = document.getElementById("god-drawer");
  const btnClose = document.getElementById("god-close");
  const btnLock = document.getElementById("btn-god-lock");
  const titleEl = document.getElementById("god-title");
  const lockedEl = document.getElementById("god-locked");
  const unlockedEl = document.getElementById("god-unlocked");
  const form = document.getElementById("god-form");
  const passInput = document.getElementById("god-pass");
  const errEl = document.getElementById("god-error");
  const runtimeErrEl = document.getElementById("god-runtime-err");
  const seedInput = document.getElementById("seed-input");
  const anomalyListEl = document.getElementById("anomaly-list");

  let adminPass = "";
  let unlocked = false;

  function esc(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
  }

  function setUnlocked(ok, pass) {
    unlocked = ok;
    adminPass = ok ? pass : "";
    if (ok) {
      sessionStorage.setItem(STORAGE_KEY, pass);
    } else {
      sessionStorage.removeItem(STORAGE_KEY);
    }

    btnGod.textContent = ok ? "🔓 God Mode" : "🔒 God Mode";
    btnGod.classList.toggle("unlocked", ok);
    titleEl.textContent = ok ? "🔓 God Mode (Admin)" : "🔒 God Mode";
    btnLock.classList.toggle("hidden", !ok);
    lockedEl.classList.toggle("hidden", ok);
    unlockedEl.classList.toggle("hidden", !ok);
    errEl.classList.add("hidden");
    runtimeErrEl.classList.add("hidden");

    if (ok && window.IslandSim) {
      renderControls(window.IslandSim.getState());
    }
  }

  async function verifyPass(pass) {
    const res = await fetch("/api/admin/verify", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ pass }),
    });
    return res.ok;
  }

  function sendAdmin(cmd) {
    if (!unlocked || !window.IslandSim) return;
    runtimeErrEl.classList.add("hidden");
    window.IslandSim.send({ ...cmd, pass: adminPass });
  }

  function renderControls(state) {
    if (!unlocked || !state) return;

    document.querySelectorAll("#speed-bar button").forEach((btn) => {
      btn.classList.toggle("active", Number(btn.dataset.speed) === state.speed);
    });

    const list = state.anomalies || [];
    if (!list.length) {
      anomalyListEl.innerHTML = `<div style="color:#64748b;font-size:11.5px">No anomalies registered.</div>`;
      return;
    }

    anomalyListEl.innerHTML = list
      .map((a) => {
        const statusText = a.active
          ? a.totalDays > 0
            ? `Active · ${a.daysLeft}d left`
            : "Active"
          : `${a.totalDays}d duration`;
        const actionBtn = a.active
          ? `<button class="btn-danger" data-stop="${esc(a.id)}">Stop</button>`
          : `<button class="accent" data-trigger="${esc(a.id)}">Trigger</button>`;
        return (
          `<div class="anom-card ${a.active ? "active " : ""}${esc(a.cat)}">` +
          `<div class="anom-head"><span class="anom-name">${esc(a.name)}</span></div>` +
          `<div class="anom-desc">${esc(a.desc)}</div>` +
          `<div class="anom-foot"><span>${statusText}</span>${actionBtn}</div>` +
          `</div>`
        );
      })
      .join("");
  }

  btnGod.addEventListener("click", () => {
    drawer.classList.toggle("hidden");
    if (!drawer.classList.contains("hidden")) {
      // Close citizen card so right-side drawers don't overlap.
      document.getElementById("citizen-card").classList.add("hidden");
      if (unlocked && window.IslandSim) {
        renderControls(window.IslandSim.getState());
      } else {
        passInput.focus();
      }
    }
  });

  btnClose.addEventListener("click", () => drawer.classList.add("hidden"));
  btnLock.addEventListener("click", () => setUnlocked(false, ""));

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const pass = passInput.value.trim();
    if (!pass) return;
    const ok = await verifyPass(pass);
    if (ok) {
      passInput.value = "";
      setUnlocked(true, pass);
    } else {
      errEl.textContent = "Invalid passphrase.";
      errEl.classList.remove("hidden");
    }
  });

  document.querySelectorAll("#speed-bar button").forEach((btn) => {
    btn.addEventListener("click", () => {
      sendAdmin({ type: "set_speed", speed: Number(btn.dataset.speed) });
    });
  });

  document.getElementById("btn-seed").addEventListener("click", () => {
    sendAdmin({ type: "new_seed", seed: Math.floor(Math.random() * 1_000_000_000) });
  });

  document.getElementById("btn-seed-apply").addEventListener("click", () => {
    const val = Number(seedInput.value);
    if (!Number.isFinite(val) || val <= 0) return;
    sendAdmin({ type: "new_seed", seed: Math.floor(val) });
  });

  anomalyListEl.addEventListener("click", (e) => {
    const trig = e.target.closest("[data-trigger]");
    if (trig) {
      sendAdmin({ type: "trigger_anomaly", anomalyId: trig.dataset.trigger });
      return;
    }
    const stop = e.target.closest("[data-stop]");
    if (stop) {
      sendAdmin({ type: "stop_anomaly", anomalyId: stop.dataset.stop });
    }
  });

  window.addEventListener("sim:tick", (e) => renderControls(e.detail));
  window.addEventListener("sim:init", (e) => {
    if (e.detail && e.detail.world) {
      seedInput.placeholder = `Current: ${e.detail.world.seed}`;
    }
    renderControls(e.detail ? e.detail.state : null);
  });
  window.addEventListener("sim:error", (e) => {
    runtimeErrEl.textContent = e.detail || "Command rejected.";
    runtimeErrEl.classList.remove("hidden");
  });

  const saveMsgEl = document.getElementById("god-save-msg");
  document.getElementById("btn-save-now").addEventListener("click", () => {
    saveMsgEl.textContent = "Saving...";
    sendAdmin({ type: "save_snapshot" });
  });
  window.addEventListener("sim:info", (e) => {
    saveMsgEl.textContent = e.detail || "";
  });
  // Restore God Mode session automatically on page refresh if still valid.
  const saved = sessionStorage.getItem(STORAGE_KEY);
  if (saved) {
    verifyPass(saved).then((ok) => {
      if (ok) setUnlocked(true, saved);
      else sessionStorage.removeItem(STORAGE_KEY);
    });
  }
})();