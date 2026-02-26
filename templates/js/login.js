document.getElementById("loginForm").addEventListener("submit", async function(e) {
  e.preventDefault();

  const username = document.getElementById("username").value;
  const password = document.getElementById("password").value;
  const errorMsg = document.getElementById("errorMsg");

  try {
    const res = await fetch("/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username, password })
    });

    if (!res.ok) {
      errorMsg.textContent = "Неверное имя пользователя или пароль!";
      return;
    }

    const data = await res.json();
    localStorage.setItem("role", data.role);

    if (data.role === "admin") {
      window.location.href = "templates/admin_ping.html";
    } else {
      window.location.href = "templates/ping.html";
    }

  } catch (err) {
    errorMsg.textContent = "Ошибка сервера!";
  }
});


