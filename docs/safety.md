# Safety and good use

**English** · [Italiano](sicurezza.md)

FinanceTracker keeps your data on your computer and reads the expenses from your Telegram account. That is
why almost all of the safety comes down to a few habits. Here they are.

## The rules

1. **Never give your Telegram login code to anyone.** The app asks for it once, when you connect Telegram,
   and you type it only there. Nobody will ever ask you for it, not even the developer: not in a chat, not by
   email, not on the phone. Whoever asks for it wants your Telegram account.
2. **Do not share the app's data folder** (Settings → Data and folders → *Settings, reviews and backups*).
   Besides the settings it holds the access to your Telegram. If you need help, use *Report a problem*: never
   send the files.
3. **Keep the configured shortcut private**, along with any screenshots that show the bot key.
4. **The expenses channel is yours only.** Do not add other people: they would see all your expenses.
5. **Install and update only with the official command or from
   [this repository's releases](https://github.com/Simon3Ragusa/FinanceTracker/releases).** The installer
   checks that the files are the original ones. Do not use copies received from others, not even a friend.
6. **In a report, describe the problem, not your data.** Amounts, names and bank are not needed to
   understand what is wrong.
7. **The app's numbers are estimates.** Balance and forecast are based on what you record: for important
   decisions the bank statement is what counts. The *Review* is there to bring them back in line.

## If something goes wrong

| What happened | What to do |
|---|---|
| You gave your Telegram code to someone | Right away: Telegram → Settings → Devices → *Terminate all other sessions*. Then turn on two-step verification (Settings → Privacy and Security). |
| You lost or sold the computer, or someone copied the data folder | Telegram → Settings → Devices → end the "FinanceTracker" session. From then on the copy is useless. On the new computer connect Telegram again. |
| The bot's key got out (files or screenshots shared) | In Telegram open @BotFather → `/revoke` on your bot. Delete the shortcut on the iPhone and install it again, pasting BotFather's new reply. Nothing changes in FinanceTracker. |
| Expenses you did not write appear in the channel | A sign that the bot's key is exposed: as above. Reject the fake ones in the export. |
| Someone sends you a "new version" of the app | Do not open it. The app offers the updates by itself. |

## What the app does for you

- Your transactions stay on your computer: they go to no server of the developer.
- The shortcut is the same for everyone and holds no secret: your data stays in your iCloud.
- A report leaves only when you press *Send*, and first you see its exact text.
- Updates come only from the official releases, with a check of the files.

What leaves your computer and how the reports are handled: [Privacy](../PRIVACY.md).
