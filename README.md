<div align="center">

<img src="docs/assets/logo.svg" alt="Cheapy logo" width="112">

# Cheapy

**Track expenses and income from your computer, a Telegram chat or an iPhone shortcut,<br>and know every day how much you can spend until payday.**

[![Release](https://img.shields.io/github/v/release/Simon3Ragusa/Cheapy?label=release)](https://github.com/Simon3Ragusa/Cheapy/releases/latest)
[![CI](https://github.com/Simon3Ragusa/Cheapy/actions/workflows/ci.yml/badge.svg)](https://github.com/Simon3Ragusa/Cheapy/actions/workflows/ci.yml)
![Windows | macOS](https://img.shields.io/badge/platform-Windows%20%7C%20macOS-555)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue)](LICENSE)

**English** · [Italiano](README.it.md)

</div>

An app to keep track of expenses and income, also written in a Telegram chat or with an iPhone shortcut.
It shows how much you can spend every day until the next salary, budgets and balance reviews. It runs on **Windows** and **Mac**, in **English** or **Italian**, and the data stays
only on your computer.

## Install

Download the installer for your computer, double-click it, and follow the prompts. Cheapy will guide you through setup when you first open it.

- [Download Cheapy for Windows](https://github.com/Simon3Ragusa/Cheapy/releases/latest/download/Cheapy-Setup.exe). After installation, find Cheapy in the Start menu.
- [Download Cheapy for Mac](https://github.com/Simon3Ragusa/Cheapy/releases/latest/download/Cheapy-mac.pkg). After installation, find Cheapy in Applications.

The installers are distributed without paid signing certificates. Your system may show a warning when you first open the installer. On Mac, after attempting to open the official package, you can approve it in **System Settings → Privacy & Security → Open Anyway**. [Apple Support](https://support.apple.com/en-us/102445)

### Command-line installation

**Mac**

```bash
curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/Cheapy/main/install.sh | bash
```

**Windows**

```powershell
irm https://raw.githubusercontent.com/Simon3Ragusa/Cheapy/main/install.ps1 | iex
```

At the first start a guided setup asks for the language, balance, pay day, categories and fixed expenses.
The same command also reinstalls or repairs the app: the data is not touched.

> **Using the browser version?** It is no longer published. Close it (the black window or the Terminal window),
> then install Cheapy for your computer. The app uses the same data folder, so you find everything
> as you left it: nothing is moved or deleted automatically, and the old browser version stays where it is.

The scripts download the app from [Cheapy releases](https://github.com/Simon3Ragusa/Cheapy/releases) and verify its SHA-256 digest.

## What it does

- **Overview**: how much you can spend today, expenses and income of the month compared with the previous one,
  expenses day by day or week by week, where the money goes, all the transactions with search and filters.
- **Analysis**: several months together: month by month, categories over time, a category × month table,
  day of the week, time of day, calendar, biggest expenses and the places where you spend most.
- **Forecast** (salary to salary): `(balance today − fixed costs still to come − goal) ÷ days to the salary`.
  The goal is to reach the salary with what you had before the previous one plus the amount *to put aside*.
  The current pace counts only variable expenses (no fixed costs, no categories excluded from the charts,
  no single expenses above the *extraordinary* threshold) and gives the expected balance at the salary.
- **Budget**: a monthly cap, overall and/or per category, with the option to carry over what is left and an
  alert in the chat when a category reaches a threshold.
- **Review**: enter the real balance of the account; the app shows the difference with its estimate and can
  record it as an adjustment. Transactions changed after a review are flagged.
- **Compare with the bank** (*temporarily suspended*: not available in the app for now): open the list of transactions downloaded from your bank (CSV or Excel). The app
  shows what is in the bank but not in the app (and adds it with one click) and the other way round.
- **Fixed costs**: rent, subscriptions… recorded by themselves every month on the given day.

## Telegram and iPhone (optional)

1. **Connect Telegram** (Settings → Telegram): enter your own API ID and API hash once, using [Telegram’s official portal](https://my.telegram.org/apps). Then scan the QR code with your phone (Telegram →
   Settings → Devices → Link Desktop Device), or sign in with your number and code. Then choose the chat where you
   write your expenses. You can also do it later: the first setup offers it at the end.
2. **iPhone widget**: create a bot with [@BotFather](https://t.me/BotFather) (`/newbot`) and write its @username in
   Settings → Telegram → *iPhone widget*. The app adds the bot to the expenses chat and sends the setup code to your
   Saved Messages. The token goes only into the shortcut on the iPhone. Follow the [widget guide](docs/iphone-shortcut.md).

### Message format

```
Category, amount, note
```

- The category is recognised by name or alias (case does not matter): `groceries, 12.50, supermarket`.
- The sign of the amount is ignored: the category decides whether it is an expense or income.
- Separate the three fields with commas. Decimals: `12.50` or `12,50`, for example `Groceries, 12.50, bread`.
- Thousands: in English `1,500` and `1,500.75`; in Italian `1.500` and `1.500,75`.
- The note is optional.

**Export from Telegram** reads the new messages, shows what will be saved (with unknown categories to assign
and invalid messages) and writes them only after your confirmation. Every message has a unique reference, so it
can never be imported twice; *Read the whole chat again* recovers anything missing. If enabled, the messages
are marked with ✅ (saved) or ❌ (rejected). The chat is never emptied: it is your backup.

### Commands in the chat (while the app is open)

`/balance`, `/budget`, `/forecast`, `/month`, `/report` (previous month), `/help`, also in Italian
(`/saldo`, `/previsione`, `/mese`, `/aiuto`). The app answers with a 📒 message; messages starting with `/` or
📒 are ignored by the export. It can also send the monthly report on the first day of the month, review
reminders and budget alerts (Settings → Telegram).

## Where the data is

Mac: `~/Library/Application Support/Cheapy`. Windows: `%APPDATA%\Cheapy`.
It holds settings, monthly statements, reviews and the Telegram session, separate from the program: updating
or reinstalling does not touch it. Only your user can read it.

- **Statements**: one Excel file per month (`Statement_November2026.xlsx`, or `EstrattoConto_Novembre2026.xlsx`
  in Italian) with summary, weeks and chart. The *Transactions* sheet is the source of truth: if you fix a row
  in Excel, the app reads the change. Keep the file closed in Excel while the app saves.
- **Backup**: at every start (at most once a day) the app saves a zip of settings and statements in the
  `backup` subfolder, keeping the last 14. The Telegram session never ends up in the backups.
- **Credentials**: the bot token is only in `settings.json`. The session file gives access to your Telegram
  account: do not share it. The QR login code is drawn by the app, without outside services.

## Privacy and security

Your data stays on your computer. Something leaves it only in these cases:

- **Telegram**, if you connect it: the app reads and marks the messages of the expenses chat, and writes its
  own messages there, with your account. The shortcut sends the expenses through your bot.
- **Updates**: the app asks GitHub whether a new release exists and downloads it from this repository's releases.
- **Problem reports** (Settings → General), only when you send one: the text you write, and if you want the
  version and the system, goes from your Telegram account to the reports bot and becomes an issue of a
  **private** repository that only the developer reads. It never contains amounts or transactions unless you type them.

Releases are built by GitHub Actions from the tagged code; the installer checks the SHA-256 of every file.
Details, and how to have a report deleted: [Privacy](PRIVACY.md).
The few rules to keep your Telegram account and your data safe: [Safety and good use](docs/safety.md).

## Language

Choose it in the first setup or in Settings → General. It applies to the app, the chat messages, the new Excel
files and the categories proposed in the first setup. Existing files keep their name and are read in either
language; chat commands work in both.

## Development

You need Go, Node and the Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`).

```
cd desktop
.\dev.ps1                # app in development on a copy of the fake data (http://localhost:34115)
.\dev.ps1 -Empty         # starts from scratch, to try the first setup
go test ./...            # tests (the "golden" test compares the computations with a reference snapshot)
.\install-local.ps1      # builds on your PC and installs (to try a change before a release)
```

`devdata/` holds only **fake** data: development never uses the real one.
The interface alone, with the fake data, runs with `npm run dev` in `desktop/frontend` (`?lang=en`, `?page=analysis`,
`?wizard` and `?theme=dark` change what it shows).

**Two ways to open the app**, with the same code (`app/`) and the same data:

- **Window** (Wails, `main.go`): the normal app.
- **Browser** (`web.go`, build tag `web`, for development only: no longer published): a small server on http://localhost:34560 that answers only the
  computer itself.

One copy at a time: a lock on the data folder prevents two copies from overwriting each other.

**Texts**: the backend texts are in `desktop/i18n` (`texts_*.go`), the interface ones in
`desktop/frontend/src/lib/texts`, always as an `[Italian, English]` pair; a missing translation fails the tests
or the type check.

**Publishing a version**: create a tag with the news and push it to GitHub.

```
git tag -a v1.1.0 -m "What's new: ..."
git push origin v1.1.0
```

GitHub Actions (`.github/workflows/release.yml`) builds Windows and Mac (Apple and Intel chips) and publishes the
release with the `SHA256SUMS` file. The tag message becomes the note shown in the app when it offers the update.

## License

Copyright © 2026 the Cheapy authors. Cheapy is free software: you can redistribute it and/or modify it under
the terms of the [GNU General Public License v3.0](LICENSE). It is distributed in the hope that it will be useful,
but **without any warranty**; see the license for details.

The app icon (`docs/assets/logo.svg`) is not covered by the GPL: it is the "T-rex" emoji by [OpenMoji](https://openmoji.org),
with an added eye, licensed under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

**Not financial advice.** The forecast, the budgets and every figure in the app are estimates computed from the
transactions you record. They are not financial, tax or investment advice: check your real balance with your
bank before deciding.
