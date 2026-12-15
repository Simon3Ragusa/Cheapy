"""Turns the problem reports sent to the Telegram reports bot into issues of a PRIVATE repository.

Run by .github/workflows/reports.yml. Reads the bot with getUpdates (the bot token is a repository secret:
it never reaches the app), opens one issue per report, answers the sender, then confirms the updates so
they are not read again. Only messages in a private chat that start with the app's marker become issues.

The issues go to REPORTS_REPO (a private repository with no code, only the reports), written with
REPORTS_REPO_TOKEN (a fine-grained token with only "Issues: read and write" on that repository). Fail safe:
without both, or if REPORTS_REPO is not private, nothing is read and the reports wait in the bot.

Privacy: the issue contains only the text the user wrote in the app (and the technical line, if they chose
it). The sender's Telegram name, username and id are never written anywhere, nor printed in the log.
Safety: the text is untrusted. It goes in a fenced code block (no markdown, no mentions, no HTML), and the
run opens at most MAX_PER_RUN issues and MAX_PER_SENDER per sender.
"""

import json
import os
import sys
import urllib.error
import urllib.request

MARKERS = ("#Cheapy-report", "#FinanceTracker-report")
MAX_PER_RUN = 10
MAX_PER_SENDER = 3
MAX_BODY = 4000

BOT = os.environ.get("TELEGRAM_REPORT_BOT_TOKEN", "")
GH_TOKEN = os.environ.get("REPORTS_REPO_TOKEN", "")
REPO = os.environ.get("REPORTS_REPO", "")
GH_HEADERS = {"Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"}


def request(url, payload=None, headers=None):
    data = json.dumps(payload).encode() if payload is not None else None
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json", **(headers or {})})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.load(r)


def telegram(method, **params):
    out = request(f"https://api.telegram.org/bot{BOT}/{method}", params)
    if not out.get("ok"):
        raise RuntimeError(f"Telegram {method} failed")
    return out["result"]


def fence(text):
    # a code block cannot be closed from inside: break any run of three backticks
    return "```text\n" + text.replace("```", "`​``") + "\n```"


def issue(text, marker):
    body = text[len(marker):].strip()[:MAX_BODY]
    description, _, technical = body.partition("\n---\n")
    first = description.strip().splitlines()[0] if description.strip() else "?"
    title = "[Segnalazione] " + (first[:70] + "…" if len(first) > 70 else first)
    md = fence(description.strip())
    if technical.strip():
        md += "\n\n" + fence(technical.strip())
    md += "\n\n_Inviata dall'app tramite il bot delle segnalazioni._"
    return title, md


def github(path, payload=None):
    return request(f"https://api.github.com/repos/{REPO}{path}", payload,
                   {"Authorization": f"Bearer {GH_TOKEN}", **GH_HEADERS})


def private_repo():
    try:
        return github("").get("private") is True
    except urllib.error.HTTPError as e:
        print(f"Cannot read REPORTS_REPO: HTTP {e.code}.")
        return False


def main():
    if not BOT or not GH_TOKEN or not REPO:
        print("TELEGRAM_REPORT_BOT_TOKEN, REPORTS_REPO_TOKEN or REPORTS_REPO is not set: nothing to do.")
        return 0
    if not private_repo():
        print("REPORTS_REPO is not a private repository: the reports wait in the bot.")
        return 1
    updates = telegram("getUpdates", timeout=0, allowed_updates=["message"])
    created, last_done, per_sender = 0, None, {}
    for u in updates:
        m = u.get("message") or {}
        sender = (m.get("from") or {}).get("id")
        text = m.get("text") or ""
        private = (m.get("chat") or {}).get("type") == "private"
        if not private or not sender or (m.get("from") or {}).get("is_bot"):
            last_done = u["update_id"]
            continue
        marker = next((m for m in MARKERS if text.startswith(m)), None)
        if marker is None:
            if text != "/start":
                telegram("sendMessage", chat_id=m["chat"]["id"],
                         text="Questo bot riceve solo le segnalazioni inviate dall'app Cheapy "
                              "(Impostazioni → Generale → Segnala un problema).")
            last_done = u["update_id"]
            continue
        if created >= MAX_PER_RUN:
            break  # the rest stays for the next run
        if per_sender.get(sender, 0) >= MAX_PER_SENDER:
            last_done = u["update_id"]  # dropped: too many from the same person in one run
            continue
        title, body = issue(text, marker)
        try:
            n = github("/issues", {"title": title, "body": body})["number"]
        except urllib.error.HTTPError as e:
            print(f"GitHub refused the issue: HTTP {e.code}; the report stays for the next run.")
            break
        created += 1
        per_sender[sender] = per_sender.get(sender, 0) + 1
        last_done = u["update_id"]
        telegram("sendMessage", chat_id=m["chat"]["id"], text=f"Segnalazione ricevuta, grazie! (#{n})")
    if last_done is not None:
        telegram("getUpdates", offset=last_done + 1, timeout=0)  # confirms what was handled
    print(f"Updates read: {len(updates)} - issues opened: {created}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
