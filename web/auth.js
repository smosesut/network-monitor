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
      toggleViews(true);
    } else {
      output.innerText = `Error: ${data.message}`;
    }
  } catch (err) {
    output.innerText = 'Server Connection Failed';
  }
}

function logout() {
  // TODO: cant clear HTTPOnly cookie
  output.innerText = 'Logged Out';
  toggleViews(false);
}

function toggleViews(isLoggedIn) {
  document.getElementById('login-form').style.display = isLoggedIn ? 'none' : 'block';
  document.getElementById('logged-in-view').style.display = isLoggedIn ? 'block' : 'none';
}

if (localStorage.getItem('token')) toggleViews(true);
