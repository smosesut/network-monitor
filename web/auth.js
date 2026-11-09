const output = document.getElementById('output'); // login/logout message output

async function login() {
  const username = document.getElementById('username').value;
  const password = document.getElementById('password').value;
  try {
    const res = await fetch('/api/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin', // required for browser to store/send JWT cookie
      body: JSON.stringify({ username, password })
    });
    const data = await res.json();
    if (res.ok) {
      output.innerText = 'Login Successful';
      scheduleRenewal(data.expires_at);
      window.location.href = '/index.html'; // redirect on login
    } else {
      output.innerText = `Error: ${data.message}`;
      console.warn("not logged in:", data.message);
    }
  } catch (err) {
    output.innerText = 'Server Connection Failed';
    console.error("login failed:", err);
  }
}

async function logout() {
  try {
    await fetch('/api/logout', {
      method: 'POST',
      credentials: 'same-origin'
    });
  } finally {
    output.innerText = 'Logged Out';
    console.log("Logged out");
    redirectToLogin();
  }
}

async function checkAuth() {
  try {
    const res = await fetch('/api/me', { credentials: 'same-origin' });
    const json = await res.json();
    if (!res.ok) {
      console.warn("auth check negative:", json.message);
      redirectToLogin();
    }
  } catch (err) {
    console.error("auth check failed:", err);
    redirectToLogin();
  }
}

function redirectToLogin() {
  if (window.location.pathname !== '/login.html') window.location.href = '/login.html';
}

function scheduleRenewal(expiresAt) {
  const remaining = new Date(expiresAt) - Date.now(); // ms until expiresAt
  const renewAt = remaining - 30000; // renew 30s before expiry
  setTimeout(tryRenew, Math.max(renewAt, 0))
}

async function tryRenew() {
  try {
    const res = await fetch('/api/refresh', {
      method: 'POST',
      credentials: 'same-origin'
    });
    const json = await res.json();
    if (res.ok) {
      localStorage.setItem('expires_at', json.expires_at);
      scheduleRenewal(json.expires_at);
      console.log("successful token renewal");
    } else {
      console.warn("token not renewed:", json.message);
      redirectToLogin();
    }
  } catch (err) {
    console.error("failed to renew token:", err)
  }
}

// ensure the client is logged in or redirect to login page
if (window.location.pathname !== "/login.html") checkAuth(); // TODO: check there is no infinite login page loading
