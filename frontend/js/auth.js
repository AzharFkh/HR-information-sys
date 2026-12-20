if (getToken()) {
  window.location.href = "dashboard.html";
}

const tabLoginBtn = document.getElementById("tabLoginBtn");
const tabRegisterBtn = document.getElementById("tabRegisterBtn");
const loginForm = document.getElementById("loginForm");
const registerForm = document.getElementById("registerForm");
const authAlert = document.getElementById("authAlert");

function showAuthAlert(message, type = "error") {
  authAlert.textContent = message;
  authAlert.className = `alert alert-${type}`;
}

function hideAuthAlert() {
  authAlert.className = "alert hidden";
}

function switchTab(tab) {
  hideAuthAlert();
  if (tab === "login") {
    tabLoginBtn.classList.add("active");
    tabRegisterBtn.classList.remove("active");
    loginForm.classList.remove("hidden");
    registerForm.classList.add("hidden");
  } else {
    tabRegisterBtn.classList.add("active");
    tabLoginBtn.classList.remove("active");
    registerForm.classList.remove("hidden");
    loginForm.classList.add("hidden");
  }
}

tabLoginBtn.addEventListener("click", () => switchTab("login"));
tabRegisterBtn.addEventListener("click", () => switchTab("register"));

loginForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  hideAuthAlert();
  const btn = document.getElementById("loginSubmitBtn");
  btn.disabled = true;

  try {
    const res = await apiFetch("/login", {
      method: "POST",
      body: JSON.stringify({
        name: document.getElementById("loginName").value.trim(),
        password: document.getElementById("loginPassword").value,
      }),
    });
    setToken(res.token);
    window.location.href = "dashboard.html";
  } catch (err) {
    showAuthAlert(err.message, "error");
  } finally {
    btn.disabled = false;
  }
});

registerForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  hideAuthAlert();
  const btn = document.getElementById("regSubmitBtn");
  btn.disabled = true;

  try {
    await apiFetch("/register", {
      method: "POST",
      body: JSON.stringify({
        name: document.getElementById("regName").value.trim(),
        password: document.getElementById("regPassword").value,
        redeem_code: document.getElementById("regRedeemCode").value.trim(),
      }),
    });
    registerForm.reset();
    switchTab("login");
    showAuthAlert("Registrasi berhasil, silakan login.", "success");
  } catch (err) {
    showAuthAlert(err.message, "error");
  } finally {
    btn.disabled = false;
  }
});
