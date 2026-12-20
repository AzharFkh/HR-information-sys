const token = getToken();
if (!token) {
  window.location.href = "index.html";
}

const claims = parseJwtPayload(token);
if (!claims || (claims.exp && claims.exp * 1000 < Date.now())) {
  clearToken();
  window.location.href = "index.html";
}

const userRole = (claims?.role || "employee").toLowerCase();
const isHR = userRole === "hr";

const dashAlert = document.getElementById("dashAlert");
const userRoleBadge = document.getElementById("userRoleBadge");
const hrTabBtn = document.getElementById("hrTabBtn");
const quotaStats = document.getElementById("quotaStats");
const navTabs = document.querySelectorAll(".nav-tab");
const sections = document.querySelectorAll(".dashboard-section");

userRoleBadge.textContent = userRole;
if (isHR) {
  hrTabBtn.classList.remove("hidden");
}

function activateTab(sectionId) {
  hideDashAlert();
  navTabs.forEach((t) => {
    t.classList.toggle("active", t.getAttribute("data-section") === sectionId);
  });
  sections.forEach((sec) => {
    sec.classList.toggle("hidden", sec.id !== sectionId);
  });
  quotaStats.classList.toggle("hidden", sectionId === "hrSection");

  if (sectionId === "hrSection" && isHR) {
    loadPendingLeaves();
  } else if (sectionId === "historySection") {
    loadMyLeaves();
    loadBalance();
  }
}

function showDashAlert(message, type = "error") {
  dashAlert.textContent = message;
  dashAlert.className = `alert alert-${type}`;
}

function hideDashAlert() {
  dashAlert.className = "alert hidden";
}

function statusBadge(status) {
  const s = String(status || "").toUpperCase();
  if (s === "APPROVED") return `<span class="badge badge-approved">APPROVED</span>`;
  if (s === "REJECTED") return `<span class="badge badge-rejected">REJECTED</span>`;
  return `<span class="badge badge-pending">PENDING</span>`;
}

navTabs.forEach((btn) => {
  btn.addEventListener("click", () => {
    activateTab(btn.getAttribute("data-section"));
  });
});

document.getElementById("logoutBtn").addEventListener("click", () => {
  clearToken();
  window.location.href = "index.html";
});

async function loadBalance() {
  try {
    const res = await apiFetch("/leaves/balance");
    const b = res.data || {};
    document.getElementById("quotaTotal").textContent = b.quota ?? "-";
    document.getElementById("quotaUsed").textContent = b.used ?? "-";
    document.getElementById("quotaRemaining").textContent = b.remaining ?? "-";
  } catch (err) {
    showDashAlert(err.message, "error");
  }
}

async function loadLeaveTypes() {
  const select = document.getElementById("leaveTypeId");
  try {
    const res = await apiFetch("/leave-types");
    const types = res.data || [];
    if (types.length === 0) {
      select.innerHTML = `<option value="">Tidak ada jenis cuti</option>`;
      return;
    }
    select.innerHTML = types
      .map((t) => {
        const label = t.is_deduct_quota ? `${t.name} (potong kuota)` : `${t.name} (non-kuota)`;
        return `<option value="${t.id}">${escapeHtml(label)}</option>`;
      })
      .join("");
  } catch (err) {
    select.innerHTML = `<option value="">Gagal memuat jenis cuti</option>`;
    showDashAlert(err.message, "error");
  }
}

async function loadMyLeaves() {
  const tbody = document.getElementById("myLeavesBody");
  try {
    const res = await apiFetch("/leaves");
    const leaves = res.data || [];
    if (leaves.length === 0) {
      tbody.innerHTML = `<tr><td colspan="4" class="empty-cell">Belum ada pengajuan cuti.</td></tr>`;
      return;
    }
    tbody.innerHTML = leaves
      .map(
        (item) => `
      <tr>
        <td>${escapeHtml(item.leave_type?.name || "-")}</td>
        <td>${escapeHtml(item.start_date)} s/d ${escapeHtml(item.end_date)}</td>
        <td>${escapeHtml(item.reason)}</td>
        <td>${statusBadge(item.status)}</td>
      </tr>`
      )
      .join("");
  } catch (err) {
    tbody.innerHTML = `<tr><td colspan="4" class="empty-cell">Gagal memuat data.</td></tr>`;
    showDashAlert(err.message, "error");
  }
}

async function loadPendingLeaves() {
  if (!isHR) return;
  const tbody = document.getElementById("hrPendingBody");
  try {
    const res = await apiFetch("/hr/pending");
    const leaves = res.data || [];
    if (leaves.length === 0) {
      tbody.innerHTML = `<tr><td colspan="6" class="empty-cell">Tidak ada antrean pengajuan cuti.</td></tr>`;
      return;
    }
    tbody.innerHTML = leaves
      .map(
        (item) => `
      <tr>
        <td>#${item.id}</td>
        <td>${escapeHtml(item.user?.name || "-")}</td>
        <td>${escapeHtml(item.leave_type?.name || "-")}</td>
        <td>${escapeHtml(item.start_date)} s/d ${escapeHtml(item.end_date)}</td>
        <td>${escapeHtml(item.reason)}</td>
        <td>
          <div class="action-group">
            <button type="button" class="btn btn-success btn-sm" onclick="handleUpdateStatus(${item.id}, 'APPROVED')">Approve</button>
            <button type="button" class="btn btn-danger btn-sm" onclick="handleUpdateStatus(${item.id}, 'REJECTED')">Reject</button>
          </div>
        </td>
      </tr>`
      )
      .join("");
  } catch (err) {
    tbody.innerHTML = `<tr><td colspan="6" class="empty-cell">Gagal memuat antrean.</td></tr>`;
    showDashAlert(err.message, "error");
  }
}

window.handleUpdateStatus = async function (leaveId, status) {
  hideDashAlert();
  try {
    const res = await apiFetch(`/hr/update-status/${leaveId}`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    });
    showDashAlert(res.message || `Pengajuan #${leaveId} berhasil diperbarui`, "success");
    await Promise.all([loadPendingLeaves(), loadBalance(), loadMyLeaves()]);
  } catch (err) {
    showDashAlert(err.message, "error");
    await loadPendingLeaves();
  }
};

document.getElementById("leaveForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  hideDashAlert();
  const btn = document.getElementById("submitLeaveBtn");
  btn.disabled = true;

  try {
    await apiFetch("/leaves", {
      method: "POST",
      body: JSON.stringify({
        leave_type_id: Number(document.getElementById("leaveTypeId").value),
        start_date: document.getElementById("startDate").value,
        end_date: document.getElementById("endDate").value,
        reason: document.getElementById("reason").value.trim(),
      }),
    });
    e.target.reset();
    showDashAlert("Pengajuan cuti berhasil dikirim.", "success");
    await Promise.all([loadMyLeaves(), loadBalance()]);
  } catch (err) {
    showDashAlert(err.message, "error");
  } finally {
    btn.disabled = false;
  }
});

document.getElementById("refreshMyLeavesBtn").addEventListener("click", () => {
  loadMyLeaves();
  loadBalance();
});

document.getElementById("refreshPendingBtn").addEventListener("click", () => {
  loadPendingLeaves();
});

activateTab(isHR ? "hrSection" : "requestSection");
loadLeaveTypes();
loadBalance();
loadMyLeaves();
