# iPhone widget

**English** · [Italiano](comando-rapido.md)

One tap on a Home Screen widget, then category, amount and note: the expense reaches your expenses chat even with the computer off, and FinanceTracker imports it the next time it opens. A Telegram bot of yours writes the message. The computer never sees the bot's token, and nothing goes through other services.

It is optional. You can set it up at the end of the first setup or whenever you like in **Settings → Telegram → iPhone widget**. You need Telegram connected and a group or channel as the expenses chat. FinanceTracker can create a private channel for you.

| # | Where | What to do | What you see next |
|---|---|---|---|
| 1 | iPhone or computer, Telegram | Open the chat **@BotFather** and send `/newbot`. Choose a name and a username that ends in `bot`. Already have a bot? Send `/mybots`. | BotFather replies with `t.me/<username>` and the token. |
| 2 | Computer, FinanceTracker | Write the bot's **@username** (never the token) and press **Add**. FinanceTracker adds the bot with your account and the fewest rights: in a channel as an admin that can only post, in a group as a plain member. | "@bot can write in …". |
| 3 | Computer, FinanceTracker | Press **Send to Saved Messages**. The setup code goes to your own Saved Messages. It holds the chat, bot name, language and categories: no token. If it fails, look in Saved Messages first, then use **Copy code**. | "Code sent to Saved Messages". |
| 4 | iPhone, Telegram (same account) | **Chats** → search **Saved Messages** (in Italian: *Messaggi salvati*) → press and hold the newest message starting with `{"type":"financetracker.iphone"` → **Copy**. | The code is on the clipboard. |
| 5 | iPhone, Telegram → Shortcuts | In the same message tap the link ending in `FinanceTracker.shortcut` → **Set Up Shortcut**. First question: paste the code. Second: go back to Telegram → BotFather → press and hold the reply with the token → **Copy**, return to Shortcuts and paste the **whole** message → **Add Shortcut**. | FinanceTracker appears in Shortcuts. |
| 6 | iPhone, Shortcuts | Copy the test link from the desktop wizard and open it on the iPhone. Use the exact name shown in Shortcuts. | A 📒 message in the expenses chat. FinanceTracker does not import it. |
| 7 | iPhone, Home Screen | Press and hold → **Edit** → **Add Widget** → **Shortcuts** → choose a size → tap the widget and pick **FinanceTracker**. | One tap opens the categories. |

The shortcut takes only the token from the pasted reply. It stops if there is no token, if there are several different ones, or if the token belongs to a bot other than the one added in step 2. Before every send it asks Telegram whether the token still works for that bot.

**Keep your copy to yourself.** The downloaded file is generic and holds nothing of yours. Your configured copy holds the token, so never share it (iCloud link, AirDrop).

## When something goes wrong

- **"Another bot" or "token not accepted"**: delete the shortcut and install it again with the right or newest BotFather reply.
- **"Telegram refused"**: nothing was recorded. Add the bot again in step 2, for example after removing it from the chat or changing the chat.
- **"Not sure it arrived"**: look in the chat before you try again, so the expense is not counted twice. The same applies if you tapped twice.
- **The bot is not found**: check the username in BotFather's message, after `t.me/`.
- **Categories or chat changed**: the app says so in step 3. Send the code again, then delete the shortcut and install it again.
- **Token shared by mistake**: in BotFather send `/revoke` and choose the bot. Then install the shortcut again with the new reply. Nothing changes in FinanceTracker.
- **Logged out of Telegram on the computer**: the widget keeps working because it uses the bot. Sign in again in Settings → Telegram to import.

The template and how it is signed: [ios/README.md](../ios/README.md).
