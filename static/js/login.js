
const loginForm = document.getElementById("loginForm");
const message = document.getElementById("message");
const loginBtn = document.getElementById("loginBtn");

if (loginForm && message) {

    loginForm.addEventListener("submit", async function (event) {

        event.preventDefault();

        const email = document.getElementById("email").value.trim();
        const password = document.getElementById("password").value;

        if (!email || !password) {
            message.textContent = "Please enter email and password.";
            message.style.color = "red";
            return;
        }

        loginBtn.disabled = true;
        message.textContent = "Logging in...";
        message.style.color = "#243b55";

        try {
            const response = await fetch("/api/login", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ email, password }),
            });

            const data = await response.json();

            if (!response.ok) {
                message.textContent = data.error || "Invalid email or password.";
                message.style.color = "red";
                loginBtn.disabled = false;
                return;
            }

            Auth.setToken(data.token);

            message.textContent = "Login successful!";
            message.style.color = "green";

            setTimeout(() => {
                window.location.href = "/profile";
            }, 800);
        } catch (err) {
            message.textContent = "Login failed. Please try again.";
            message.style.color = "red";
            loginBtn.disabled = false;
        }
    });
}
