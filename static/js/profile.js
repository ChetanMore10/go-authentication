
const profileEl = document.getElementById("profile");
const loader = document.getElementById("loader");
const errorEl = document.getElementById("error");
const logoutBtn = document.getElementById("logoutBtn");
const retryBtn = document.getElementById("retryBtn");
const avatarEl = document.getElementById("avatar");
const titleEl = document.getElementById("pageTitle");
const subtitleEl = document.getElementById("pageSubtitle");
const nameEl = document.getElementById("pName");
const emailEl = document.getElementById("pEmail");
const idEl = document.getElementById("pId");
const createdEl = document.getElementById("pCreated");

function showLoader() {
    if (loader) loader.style.display = "flex";
    if (profileEl) profileEl.style.display = "none";
    if (errorEl) errorEl.style.display = "none";
    if (logoutBtn) logoutBtn.style.display = "none";
}

function showProfile(data) {
    if (loader) loader.style.display = "none";
    if (profileEl) profileEl.style.display = "block";
    if (errorEl) errorEl.style.display = "none";
    if (logoutBtn) logoutBtn.style.display = "block";

    const initial = (data.name || data.email || "U").charAt(0).toUpperCase();
    if (avatarEl) avatarEl.textContent = initial;
    if (titleEl) titleEl.textContent = "Welcome back, " + (data.name || "User") + "!";
    if (subtitleEl) subtitleEl.textContent = "Here are your account details.";
    if (nameEl) nameEl.textContent = data.name || "-";
    if (emailEl) emailEl.textContent = data.email || "-";
    if (idEl) idEl.textContent = data.id !== undefined ? data.id : "-";
    if (createdEl && data.created_at) {
        createdEl.textContent = new Date(data.created_at).toLocaleDateString();
    } else if (createdEl) {
        createdEl.textContent = "-";
    }
}

function showError(msg) {
    if (loader) loader.style.display = "none";
    if (profileEl) profileEl.style.display = "none";
    if (errorEl) {
        errorEl.style.display = "flex";
        if (document.getElementById("errorMsg")) {
            document.getElementById("errorMsg").textContent = msg;
        }
    }
    if (logoutBtn) logoutBtn.style.display = "none";
}

if (logoutBtn) {
    logoutBtn.addEventListener("click", function (event) {
        event.preventDefault();
        Auth.logout();
    });
}

if (retryBtn) {
    retryBtn.addEventListener("click", function (event) {
        event.preventDefault();
        window.location.href = "/login";
    });
}

if (!Auth.getToken()) {
    showError("Please log in to view your profile.");
} else {
    showLoader();
    loadProfile();
}

async function loadProfile() {

    try {
        const response = await fetch("/api/profile", {
            headers: Auth.authHeaders(),
        });

        if (response.status === 401) {
            Auth.removeToken();
            window.location.href = "/login";
            return;
        }

        if (!response.ok) {
            throw new Error("Failed to load profile");
        }

        const data = await response.json();
        showProfile(data);
    } catch (err) {
        showError("Unable to load your profile. Please log in again.");
    }
}
