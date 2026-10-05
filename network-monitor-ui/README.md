# NetScope UI proof of concept

This is a small React + Vite dashboard for the senior capstone network monitor. It uses sample data, so it runs before the team's API is ready. It shows summary counts, a searchable device list, and details when you click a device. **All addresses and metrics are fictional.**

## Run on your computer (Windows)

1. Install a current [Node.js LTS](https://nodejs.org/en/download) version if you do not have one. In PowerShell, check with `node --version` and `npm --version`.
2. Open this folder (`network-monitor-ui`) in VS Code: **File → Open Folder**.
3. In VS Code choose **Terminal → New Terminal**. It should open inside this folder.
4. Run `npm install` once, then `npm run dev`.
5. Open the local address printed in the terminal (usually `http://localhost:5173`). Keep that terminal running while you work. Press Ctrl+C to stop it.

Edit `src/App.jsx` for the layout and behavior, `src/App.css` for styling, `src/data/mockDevices.js` for sample data, and `src/services/devices.js` for the eventual API connection. Saving a file updates the browser automatically. Run `npm run build` to verify the production build.

## Put it in the team GitHub repository

First clone your **team's existing repository** to your computer using GitHub Desktop (**File → Clone repository**) or `git clone <TEAM_REPO_URL>`. Open the cloned folder in VS Code. Create your own branch, such as `feature/dashboard-ui`, from the team's main branch. In GitHub Desktop use **Current branch → New branch**, or in the VS Code terminal run `git switch -c feature/dashboard-ui`.

Copy this entire `network-monitor-ui` folder into the cloned repository. Keep any existing team files intact. If the repository **already contains a frontend app**, integrate the `src` files there instead of nesting a second Vite project. In the repository root, run `git status` to see the changes. Do not commit `node_modules` or `dist`; they are excluded by this project's `.gitignore`.

Then in GitHub Desktop review the changed files, enter a commit message like `Add dashboard UI proof of concept`, click **Commit to feature/dashboard-ui**, then **Publish branch** (or **Push origin**). From GitHub, open a pull request from your branch into the team's main branch for your teammates to review. Terminal equivalent from the repository root:

```bash
git add network-monitor-ui
git commit -m "Add dashboard UI proof of concept"
git push -u origin feature/dashboard-ui
```

Use the team's actual branch naming convention if they have one. Ask a teammate for the repository URL if you don't have access yet.

## API handoff

The frontend currently reads `src/data/mockDevices.js`. Ask the API teammate for the actual OpenAPI file and the device endpoint response shape. The sample object has `id`, `name`, `ip`, `type`, `status`, `cpu`, `memory`, `temperature`, and `poeUsage`. Agree on units (percent, Celsius, watts), how unavailable metrics are represented, and what counts as offline.

Once the server provides compatible JSON, create a `.env.local` file in this folder with `VITE_DATA_SOURCE=api`. `src/services/devices.js` then requests `/api/devices`. For local development on a separate backend port, set `VITE_API_TARGET` in `.env.local` and restart the dev server. You may need to adapt the endpoint and map fields to match the real schema. The UI will show an error if the request fails; it does not silently show sample data.

Charts, alerts, discovery controls, and authentication are later milestones. This version is intentionally a small, functional proof of concept.
