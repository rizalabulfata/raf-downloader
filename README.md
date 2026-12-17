<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="public/logo-dark.webp" />
    <img src="public/logo.webp" width="320" alt="RAF Downloader" />
  </picture>
</p>

<p align="center">
  <strong>A private, clutter-free media shelf for saving videos from your favorite social platforms — on the web or right inside Telegram.</strong>
</p>

---

## What is RAF Downloader?

**RAF Downloader** is an invite-only video downloader built for individuals, families, and small teams who want a clean, ad-free place to save clips without pop-ups, watermarks, or messy third-party websites.

Simply paste a video link into the web app—or send it to your private Telegram bot—and RAF Downloader fetches the video, generates a preview thumbnail, and keeps it ready for you to save whenever you want.

---

## Supported Platforms

RAF Downloader supports video links from major social platforms. Administrators can enable or disable any platform at any time:

| Platform | Default Status | What You Can Save |
| :--- | :--- | :--- |
| **TikTok Video** | Enabled | Standard TikTok video links (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`) |
| **X / Twitter Video** | Enabled | Videos from X / Twitter posts (`x.com`, `twitter.com`) |
| **TikTok Story** | Configurable | TikTok story links |
| **Instagram** | Configurable | Instagram Reels and video posts |
| **YouTube** | Configurable | YouTube videos and Shorts (`youtube.com`, `youtu.be`) |

---

## Member Features

- **Instant Paste & Auto-Download** — Paste any supported link into the box (or click the **Paste** button) and let it start downloading automatically, or turn off auto-download in settings to review before queueing.
- **Live Progress & Thumbnail Previews** — Watch downloads move from queued to ready with real-time progress indicators and video frame previews.
- **Personal History Library** — Browse everything you've saved in one tidy shelf, complete with file sizes and expiration timestamps.
- **One-Click Save with Clean Filenames** — Download videos directly to your device with readable, title-based (or ID-based) filenames.
- **Easy Retry & Cleanup** — Re-queue failed or expired downloads with a single click, or remove items individually or in bulk.
- **Daily Quota Tracking** — Always see how many downloads you have remaining today and when your next slot opens up.
- **Light, Dark & System Themes** — Switch effortlessly between crisp archival-paper Light mode, deep-navy Dark mode, or follow your device's preference.
- **Private Telegram Bot** — Download videos on the go without opening a browser:
  - `/dl <url>` (plus platform-specific shortcuts) to queue a video
  - `/status <id>` to check on a download
  - `/history` to view your recent downloads
  - Receive the video directly in chat—or get a secure, time-limited download link automatically if the file is too large for Telegram.

---

## Admin Features

- **Dashboard Overview & Health Checks** — Monitor recent activity and verify that media tools (`yt-dlp` and `ffmpeg`) are healthy and ready.
- **Member Management** — Invite new members, toggle account access on or off, and set custom daily download quotas per person.
- **Platform Controls** — Enable or disable individual platforms, set maximum video quality, and configure per-minute rate limits.
- **Telegram Management** — Approve or restrict Telegram users by ID, configure your bot webhook, and customize bot command names.
- **Flexible App Settings** — Fine-tune file retention windows (in hours), maximum file size limits, filename formatting, delete confirmations, and auto-download-on-paste behavior.

---

## How It Works

1. **Paste a Link** — Copy a video URL from TikTok, X, Instagram, or YouTube and paste it into RAF Downloader (or message the Telegram bot).
2. **Automatic Processing** — RAF Downloader fetches the best available video, captures a thumbnail, and prepares the file in the background.
3. **Save & Enjoy** — Click **Save video** to download it straight to your phone or computer before the retention window ends.

---

## Quick Start

### Prerequisites

- **Go** and **Node.js**
- **PostgreSQL** database
- **`yt-dlp`** and **`ffmpeg`** installed and available on your system `PATH`

### Setup

1. **Install dependencies and configure your environment:**
   Copy your `.env` configuration (database connection, app URL, and optional Telegram bot token), then install frontend packages:
   ```sh
   npm install
   ```

2. **Run database migrations and default seeders:**
   ```sh
   go run . migrate
   go run . db:seed
   ```

3. **Create your administrator account:**
   ```sh
   go run . admin:create --email=you@example.com --password=your-secure-password
   ```

4. **Start the application (web server, background queue worker, and Vite assets):**
   ```sh
   npm run dev
   ```

   For production builds, compile your frontend assets with:
   ```sh
   npm run build
   ```

---

## License

RAF Downloader is open-sourced software licensed under the [MIT license](LICENSE.md).
