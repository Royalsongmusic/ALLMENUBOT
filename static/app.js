const tg = window.Telegram.WebApp;
let chat_id;
tg.ready();

window.onload = async () => {
  const urlParams = new URLSearchParams(window.location.search);
  const queryChatId = urlParams.get("chat_id");

  if (!tg || !tg.initDataUnsafe || !tg.initDataUnsafe.user || !tg.initDataUnsafe.user.id) {
    if (queryChatId && /^-?\d+$/.test(queryChatId)) {
      chat_id = parseInt(queryChatId, 10);
      try {
        await Promise.all([
          loadBioMode(),
          loadEchoSettings(),
          loadLinkFilter(),
          loadGroupSettings()
        ]);
        document.getElementById("loading").style.display = "none";
        document.getElementById("main-content").style.display = "block";
        return;
      } catch (e) {
        // Fall through to public dashboard
      }
    }
    await loadPublicDashboard();
    return;
  }

  const initData = tg.initDataUnsafe;
  const user = initData.user;
  const startParam = initData.start_param || queryChatId;

  if (!startParam || !/^-?\d+$/.test(startParam)) {
    await loadPublicDashboard();
    return;
  }

  chat_id = parseInt(startParam, 10);

  try {
    const admin = await isAdmin();
    if (!admin) {
      showErrorPage("You are not an admin of this group.", {
        title: "Access Denied",
        message: "Only group admins can configure these settings.",
        showRetry: false,
        noError: true
      });
      return;
    }
  } catch (err) {
    showErrorPage(err?.message ?? err, {
      title: "Admin Check Failed",
      message: "Could not verify your admin status.",
      noError: true
    });
    return;
  }

  tg.expand();
  tg.enableClosingConfirmation();

  try {
    await Promise.all([
      loadBioMode(),
      loadEchoSettings(),
      loadLinkFilter(),
      loadGroupSettings()
    ]);

    document.getElementById("loading").style.display = "none";
    document.getElementById("main-content").style.display = "block";

  } catch (e) {
    showErrorPage(e?.message ?? e, {
      title: "Settings Unavailable",
      message: "Unable to connect to the Backend API"
    });
  }
};


async function isAdmin() {
  try {
    const user_id = tg.initDataUnsafe.user.id;

    const res = await fetch(`/api/is-admin?chat_id=${chat_id}&user_id=${user_id}`);
    if (!res.ok) throw new Error("API not available");

    const result = await res.json();

    if (result.error) {
      throw new Error(result.error);
    }

    return result.isAdmin;
  } catch (e) {
    throw new Error("Could not determine admin status: " + e.message);
  }
}


// ----------------------- Validation Functions -----------------------
function extractHostname(input) {
  input = input.trim();
  if (!input.startsWith("http://") && !input.startsWith("https://")) {
    input = "http://" + input;
  }

  try {
    const urlObj = new URL(input);
    return urlObj.hostname.toLowerCase();
  } catch {
    return "";
  }
}

function isValidDomain(hostname) {
  if (!hostname) return false;

  const ipv4Pattern = /^(?:\d{1,3}\.){3}\d{1,3}$/;
  const ipv6Pattern = /^\[?[a-fA-F0-9:]+\]?$/;
  const domainPattern = /^[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/;

  return (
    ipv4Pattern.test(hostname) ||
    ipv6Pattern.test(hostname) ||
    domainPattern.test(hostname)
  );
}

function validateLongLimit(value) {
  const num = parseInt(value, 10);
  return !isNaN(num) && num >= 200 && num <= 4000;
}

// ----------------------- Section Toggle Functionality -----------------------
function toggleSection(sectionId) {
  const content = document.getElementById(`${sectionId}-content`);
  const icon = document.getElementById(`${sectionId}-icon`);

  /* // Close all other sections
  const allSections = ['biomode', 'echo', 'linkfilter'];
  allSections.forEach(id => {
    if (id !== sectionId) {
      const otherContent = document.getElementById(`${id}-content`);
      const otherIcon = document.getElementById(`${id}-icon`);
      otherContent.classList.remove('expanded');
      otherIcon.classList.remove('expanded');
    }
  });*/

  // Toggle current section
  content.classList.toggle('expanded');
  icon.classList.toggle('expanded');
}

// ----------------------- Public Web Dashboard -----------------------
async function loadPublicDashboard() {
  try {
    const res = await fetch("/api/info");
    if (!res.ok) throw new Error("API unavailable");
    const info = await res.json();

    document.getElementById("dash-bot-name").textContent = `🤖 ${info.bot_name || "MeowGuardians"}`;
    document.getElementById("dash-stats").textContent =
      `🟢 Online • Uptime: ${info.uptime || "0s"} • ${info.total_modules || 0} Modules • ${info.total_commands || 0} Commands`;

    if (info.bot_username) {
      document.getElementById("dash-tg-link").href = `https://t.me/${info.bot_username}`;
    }

    const modulesList = info.modules || [];
    const renderModules = (filter = "") => {
      const container = document.getElementById("dash-modules");
      const q = filter.trim().toLowerCase();
      container.innerHTML = "";
      modulesList.forEach(mod => {
        const cmds = (mod.commands || []).filter(c => !q || c.toLowerCase().includes(q) || mod.name.toLowerCase().includes(q));
        if (q && cmds.length === 0 && !mod.name.toLowerCase().includes(q)) return;

        const card = document.createElement("div");
        card.style.cssText = "padding: 12px; border-radius: 10px; border: 1px solid rgba(128,128,128,0.25); background: rgba(128,128,128,0.06);";
        const title = document.createElement("div");
        title.style.cssText = "font-weight: 600; margin-bottom: 8px;";
        title.textContent = mod.name;
        card.appendChild(title);

        const chips = document.createElement("div");
        chips.style.cssText = "display: flex; flex-wrap: wrap; gap: 6px;";
        (cmds.length > 0 ? cmds : (mod.commands || [])).forEach(cmd => {
          const badge = document.createElement("sl-badge");
          badge.variant = "primary";
          badge.textContent = cmd;
          chips.appendChild(badge);
        });
        card.appendChild(chips);
        container.appendChild(card);
      });
    };

    renderModules();
    const searchEl = document.getElementById("dash-search");
    if (searchEl) {
      searchEl.addEventListener("sl-input", (e) => renderModules(e.target.value || ""));
    }

    document.getElementById("loading").style.display = "none";
    document.getElementById("web-dashboard").style.display = "block";
  } catch (err) {
    showErrorPage(err?.message ?? err, {
      title: "Dashboard Unavailable",
      message: "Unable to connect to the Bot API."
    });
  }
}

// ----------------------- Group Protections -----------------------
async function loadGroupSettings() {
  try {
    const res = await fetch(`/api/group-settings?chat_id=${chat_id}`);
    if (!res.ok) return;
    const data = await res.json();
    const keys = ["nsfw_scan", "nsfw_notify", "nsfw_admins", "noforward", "nophone", "nohashtags", "nopromo"];
    keys.forEach(key => {
      const el = document.getElementById(`gs-${key}`);
      if (!el) return;
      el.checked = !!data[key];
      el.addEventListener("sl-change", async () => {
        try {
          const r = await fetch(`/api/group-settings?chat_id=${chat_id}`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ key, value: el.checked })
          });
          if (!r.ok) throw new Error("Save failed");
          showToast("✅ Setting updated!", "success");
        } catch (err) {
          showToast(`❌ Failed to update ${key}`, "error");
        }
      });
    });
  } catch (e) {
    console.warn("Group settings load skipped:", e);
  }
}

// ----------------------- Error Handling -----------------------
function showErrorPage(error, options = {}) {
  const {
    title = "Something Went Wrong",
    message = "An unexpected error occurred.",
    showRetry = true,
    noError = false
  } = options;

  document.getElementById("loading")?.remove();
  document.body.innerHTML = `
    <div class="error-container">
      <div class="error-card">
        <div class="error-icon">⚠️</div>
        <h2 class="error-title">${title}</h2>
        <p class="error-message">${message}</p>
        ${
          !noError
            ? `<div class="error-details">
                 <p><strong>Error:</strong> ${error ?? "Unknown error"}</p>
               </div>`
            : ""
        }
        ${
          showRetry
            ? `<div class="error-actions">
                 <button onclick="location.reload()" class="retry-btn">🔄 Retry</button>
               </div>`
            : ""
        }
      </div>
    </div>
  `;
}

// ----------------------- BioMode -----------------------
async function loadBioMode() {
  try {
    const res = await fetch(`/api/biomode?chat_id=${chat_id}`);
    if (!res.ok) throw new Error("API not available");
    const enabled = await res.json();
    const switchEl = document.getElementById('biomode-switch');
    switchEl.checked = !!enabled;

    // Add live update event listener
    switchEl.addEventListener('sl-change', () => {
      saveBioMode().catch(err => {
        showToast(`❌ Failed to update BioMode:  ${err?.message || err || "Unknown error"}`, "error");
      });
    });
  } catch (e) {
    // Fallback to demo mode
    document.getElementById('biomode-switch').checked = false;
    throw new Error("Could not load BioMode - API endpoint not found");
  }
}

function saveBioMode() {
  const enabled = document.getElementById('biomode-switch').checked;
  return fetch(`/api/biomode?chat_id=${chat_id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(enabled),
  });
}

// ----------------------- Echo Settings -----------------------
async function loadEchoSettings() {
  try {
    const res = await fetch(`/api/echo?chat_id=${chat_id}`);
    if (!res.ok) throw new Error("API not available");
    const data = await res.json();

    const selectEl = document.getElementById('longmode-select');
    const inputEl = document.getElementById('longlimit-input');
    const saveBtn = document.getElementById('save-echo-btn');

    selectEl.value = data?.long_mode ?? 'automatic';
    inputEl.value = data?.long_limit ?? 800;

    // ✅ Live update for select
    selectEl.addEventListener('sl-change', () => {
      saveLongModeOnly().catch(err => {
        showToast(`❌ Failed to update mode: ${err?.message || err || "Unknown error"}`, "error");
      });
    });

    // ✅ Real-time validation for input
    inputEl.addEventListener('sl-input', () => {
      const value = parseInt(inputEl.value, 10);
      const warningEl = document.getElementById('longlimit-warning');

      if (inputEl.value && (isNaN(value) || value < 200 || value > 4000)) {
        if (!warningEl) {
          const warning = document.createElement('small');
          warning.id = 'longlimit-warning';
          warning.style.color = 'var(--tg-theme-destructive-text-color)';
          warning.style.fontSize = '0.8rem';
          warning.textContent = '⚠️ Value must be between 200 and 4000';
          inputEl.parentNode.appendChild(warning);
        }
      } else {
        if (warningEl) {
          warningEl.remove();
        }
      }
    });

    // ✅ Set click event on save button
    saveBtn.addEventListener('click', () => {
      if (!validateLongLimit(inputEl.value)) {
        showToast("⚠️ Long limit must be between 200 and 4000", "warning");
        inputEl.value = data?.long_limit ?? 800;
        return;
      }

      saveEchoSettings().then(() => {
        showToast("✅ Your settings have been updated successfully!", "success");
      }).catch(err => {
        showToast(`❌ Failed to save echo settings: ${err?.message || err || "Unknown error"}`, "error");
      });
    });

  } catch (e) {
    document.getElementById('longmode-select').value = 'automatic';
    document.getElementById('longlimit-input').value = 800;
    throw new Error("Could not load Echo Settings - API endpoint not found");
  }
}

function saveLongModeOnly() {
  const long_mode = document.getElementById('longmode-select').value;
  const current_limit = parseInt(document.getElementById('longlimit-input').value, 10) || 800;

  return fetch(`/api/echo?chat_id=${chat_id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      long_mode, 
      long_limit: current_limit
    }),
  });
}

function saveEchoSettings() {
  const long_mode = document.getElementById('longmode-select').value;
  let long_limit = parseInt(document.getElementById('longlimit-input').value,
    10);
  if (isNaN(long_limit) || long_limit < 200 || long_limit > 4000) {
    showToast("⚠️ Long limit must be between 200 and 4000", "warning");
    return Promise.reject("Invalid long limit");
  }

  return fetch(`/api/echo?chat_id=${chat_id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      long_mode, long_limit
    }),
  });
}

// ----------------------- Link Filter -----------------------
async function loadLinkFilter() {
  try {
    const res = await fetch(`/api/linkfilter?chat_id=${chat_id}`);
    if (!res.ok) throw new Error("API not available");
    const data = await res.json();

    const switchEl = document.getElementById('linkfilter-switch');
    switchEl.checked = !!data?.enabled;
    const domains = data?.allowed_domains ?? [];

    const listEl = document.getElementById('allowed-links-list');
    listEl.innerHTML = '';
    domains.forEach(domain => addDomainItem(domain));

    // Add live update event listener for switch
    switchEl.addEventListener('sl-change', () => {
      saveLinkFilterState().catch(err => {
        showToast(`❌ Failed to update link filter:  ${err?.message || err || "Unknown error"}`, "error");
      });
    });
  } catch (e) {
    // Fallback to demo mode
    document.getElementById('linkfilter-switch').checked = false;
    const listEl = document.getElementById('allowed-links-list');
    listEl.innerHTML = '';
    throw new Error("Could not load LinkFilter - API endpoint not found");
  }
}

function addDomainItem(domain) {
  const listEl = document.getElementById('allowed-links-list');
  if ([...listEl.children].some(item => item.querySelector('.domain-name').textContent === domain)) return;

  const item = document.createElement('div');
  item.className = 'domain-item';
  item.innerHTML = `
    <span class="domain-name">${domain}</span>
    <button class="remove-btn" aria-label="Remove domain">🗑️</button>
  `;

  const removeBtn = item.querySelector('button');
  removeBtn.onclick = (e) => {
    e.preventDefault();
    e.stopPropagation();
    item.remove();
    saveDomainRemove(domain).catch(err => {
      showToast(`❌ Failed to remove domain: ${err?.message || err || "Unknown error"}`, "error");
      // Re-add the item if API call fails
      listEl.insertBefore(item, listEl.firstChild);
    });
  };
  listEl.insertBefore(item, listEl.firstChild);
}

document.getElementById('allow-btn').onclick = () => {
  const input = document.getElementById('allow-domain-input');
  const rawValue = input?.value ?? '';
  const hostname = extractHostname(rawValue); // extract and normalize

  if (hostname && isValidDomain(hostname)) {
    addDomainItem(hostname);
    input.value = '';
    saveDomainAdd(hostname)
    .then(() => {
      showToast("✅ Domain added successfully!", "success");
    })
    .catch(err => {
      showToast(`❌ Failed to add domain:  ${err?.message || err || "Unknown error"}`, "error");
    });
  } else {
    showToast("⚠️ Please enter a valid domain (e.g., example.com)", "warning");
  }
};

// Add enter key support for domain input
document.getElementById('allow-domain-input').addEventListener('keypress', (e) => {
  if (e.key === 'Enter') {
    document.getElementById('allow-btn').click();
  }
});

// Simplified functions for live updating
async function saveLinkFilterState() {
  const enabled = document.getElementById('linkfilter-switch').checked;
  const res = await fetch(`/api/linkfilter?chat_id=${chat_id}`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        enabled
      }),
    });
  if (!res.ok) throw new Error("Failed to update LinkFilter state");
}

async function saveDomainAdd(domain) {
  const res = await fetch(`/api/linkfilter/allow?chat_id=${chat_id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      domain
    }),
  });
  if (!res.ok) throw new Error("Failed to add domain");
}

async function saveDomainRemove(domain) {
  const res = await fetch(`/api/linkfilter/remove?chat_id=${chat_id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      domain
    }),
  });
  if (!res.ok) throw new Error("Failed to remove domain");
}

// ----------------------- Toast Notifications -----------------------
function showToast(message, type = "info") {
  // Create toast element
  const toast = document.createElement('div');
  toast.className = `toast toast-${type}`;
  toast.textContent = message;

  // Style the toast
  toast.style.cssText = `
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  background: ${type === 'success' ? '#48bb78': type === 'warning' ? '#ed8936': type === 'error' ? '#e53e3e': '#4299e1'};
  color: white;
  padding: 12px 20px;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  z-index: 1000;
  font-weight: 500;
  opacity: 0;
  transition: opacity 0.3s ease;
  `;

  document.body.appendChild(toast);

  // Animate in
  setTimeout(() => toast.style.opacity = '1', 100);

  // Remove after 3 seconds
  setTimeout(() => {
    toast.style.opacity = '0';
    setTimeout(() => document.body.removeChild(toast), 300);
  }, 3000);
}