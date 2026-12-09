
const registerForm = document.getElementById("registerForm");
const message = document.getElementById("message");
const registerBtn = document.getElementById("registerBtn");

if (registerForm && message) {

    registerForm.addEventListener("submit", async function (event) {

        event.preventDefault();

        const name = document.getElementById("name").value.trim();
        const email = document.getElementById("email").value.trim();
        const password = document.getElementById("password").value;

        if (!name || !email || !password) {
            message.textContent = "All fields are required.";
            message.style.color = "red";
            return;
        }

        registerBtn.disabled = true;
        message.textContent = "Registering...";
        message.style.color = "#243b55";

        try {
            const response = await fetch("/api/register", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ name, email, password }),
            });

            const data = await response.json();

            if (!response.ok) {
                message.textContent = data.error || "Registration failed.";
                message.style.color = "red";
                registerBtn.disabled = false;
                return;
            }

            message.textContent = "Account created successfully!";
            message.style.color = "green";

            setTimeout(() => {
                window.location.href = "/login";
            }, 1000);
        } catch (err) {
            message.textContent = "Registration failed. Please try again.";
            message.style.color = "red";
            registerBtn.disabled = false;
        }
    });
}
