
const Auth = {
    getToken() {
        return localStorage.getItem("auth_token");
    },

    setToken(token) {
        localStorage.setItem("auth_token", token);
    },

    removeToken() {
        localStorage.removeItem("auth_token");
    },

    authHeaders() {
        const token = this.getToken();

        if (!token) {
            return {};
        }

        return { Authorization: "Bearer " + token };
    },

    async logout() {
        try {
            await fetch("/api/logout", { method: "POST" });
        } catch (err) {
            // ignore logout API errors
        }

        this.removeToken();
        window.location.href = "/login";
    },
};
