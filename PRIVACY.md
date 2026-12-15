# Privacy

**English** · [Italiano](PRIVACY.it.md)

Cheapy is a program that runs on your computer. It has no accounts, no servers of its own and no
analytics. This page says which data leaves your computer, where it goes and what you can do about it. The rules
to keep it safe are in [Safety and good use](docs/safety.md).

## Data that stays on your computer

Settings, statements, reviews, backups and the Telegram session are saved only in the app's data folder
(Mac: `~/Library/Application Support/Cheapy`, Windows: `%APPDATA%\Cheapy`). Existing installations may continue using their original data folder. The developer never
receives them.

## Data that leaves your computer

| When | What | Where |
|---|---|---|
| You connect Telegram | The messages of the expenses chat you choose, read and written with your account; the expenses sent by the iPhone shortcut through your bot | Telegram, under [Telegram's privacy policy](https://telegram.org/privacy) |
| The app checks for updates | A request for the latest release (like visiting a web page: GitHub sees your IP address) | GitHub, under [GitHub's privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement) |
| You send a problem report | The text you write and, if you tick the box, the app version, the system and the language | Telegram, then GitHub (see below) |

## Problem reports

Sending a report is always your choice: nothing is sent automatically.

1. The report leaves from **your Telegram account** to the reports bot. Telegram keeps the conversation with
   the bot like any other chat: you can delete your messages there.
2. Every 30 minutes a GitHub Action reads the bot, turns each report into an issue of a **private
   repository** that holds only the reports (only the developer reads it), and answers you on Telegram with its
   number. If the report shows a problem to fix, the developer opens a public issue in their own words, without
   copying your text.
3. The issue contains only the text of the report. Your name, username, phone number and Telegram id are
   **never** written in the issue or in the logs; the Action uses your Telegram id only during the run, to
   answer you and to limit how many reports one person can send at once.

Do not write amounts, names or other personal data in a report: they are not needed to understand the problem.

**Legal basis**: your consent, given by sending the report (GDPR art. 6(1)(a)). You can withdraw it at any
time by asking to delete the report. **Retention**: the issue stays until the problem is solved and closed, or
until you ask to delete it.

## Your rights

You can ask to see, correct or delete a report you sent, or ask any question about this page, by writing to
**PRIVACY_EMAIL**. Say which issue it is (the number the bot sent you). You can also complain to your data
protection authority (in Italy, the [Garante per la protezione dei dati personali](https://www.garanteprivacy.it)).

*Last updated: December 2026.*
