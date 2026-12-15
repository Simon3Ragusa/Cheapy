"""Tests of telegram_reports.py with Telegram and GitHub replaced by fakes: no network.
Run: python3 -I .github/scripts/test_telegram_reports.py"""

import importlib.util
import os
import sys
import urllib.error

HERE = os.path.dirname(os.path.abspath(__file__))


def load(env):
    for k in ("TELEGRAM_REPORT_BOT_TOKEN", "REPORTS_REPO_TOKEN", "REPORTS_REPO"):
        os.environ.pop(k, None)
    os.environ.update(env)
    spec = importlib.util.spec_from_file_location("reports", os.path.join(HERE, "telegram_reports.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


FULL = {"TELEGRAM_REPORT_BOT_TOKEN": "x", "REPORTS_REPO_TOKEN": "y", "REPORTS_REPO": "o/reports"}


def msg(i, sender, text, typ="private"):
    return {"update_id": i, "message": {"from": {"id": sender}, "chat": {"id": sender, "type": typ}, "text": text}}


class Fake:
    def __init__(self, mod, updates, private=True, fail_at=None):
        self.updates, self.private, self.fail_at = updates, private, fail_at
        self.sent, self.issues, self.confirmed, self.read = [], [], [], 0
        mod.telegram, mod.request = self.telegram, self.request

    def telegram(self, method, **p):
        if method == "getUpdates":
            if "offset" in p:
                self.confirmed.append(p["offset"])
                return []
            self.read += 1
            return self.updates
        self.sent.append((p["chat_id"], p["text"]))
        return {}

    def request(self, url, payload=None, headers=None):
        assert url.startswith("https://api.github.com/repos/o/reports"), url
        if payload is None:
            return {"private": self.private}
        self.issues.append(payload)
        if self.fail_at == len(self.issues):
            raise urllib.error.HTTPError(url, 502, "x", {}, None)
        return {"number": 100 + len(self.issues)}


def test_reports():
    mod = load(FULL)
    M = mod.MARKERS[0]
    f = Fake(mod, [msg(1, 7, M + "\nL'export non va\n---\nVersione 1 · x · it"), msg(2, 8, "ciao"),
                   msg(3, 9, M + "\nx", "group"), msg(4, 7, M + "\nsecondo ```chiuso``` @someone"),
                   msg(5, 7, M + "\nterzo"), msg(6, 7, M + "\nquarto (troppi)"), msg(7, 10, mod.MARKERS[1] + "\naltra persona")])
    assert mod.main() == 0
    assert len(f.issues) == 4, f.issues  # 3 from sender 7 (the limit), 1 from sender 10; the group is ignored
    assert f.issues[0]["title"] == "[Segnalazione] L'export non va"
    assert "```text\nL'export non va\n```" in f.issues[0]["body"] and "Versione 1" in f.issues[0]["body"]
    assert "`​``chiuso" in f.issues[1]["body"]  # the code block cannot be closed from inside
    assert all("7" not in i["body"] and "10" not in i["body"] for i in f.issues)  # no sender data
    assert f.confirmed == [8]
    assert any(c == 8 and "solo le segnalazioni" in t for c, t in f.sent)
    assert sum("ricevuta" in t for _, t in f.sent) == 4


def test_github_failure_retried():
    mod = load(FULL)
    f = Fake(mod, [msg(20, 1, mod.MARKERS[0] + "\nuno"), msg(21, 2, mod.MARKERS[0] + "\ndue")], fail_at=2)
    mod.main()
    assert f.confirmed == [21]  # 21 stays in the bot for the next run


def test_never_a_public_repository():
    mod = load(FULL)
    f = Fake(mod, [msg(1, 1, mod.MARKERS[0] + "\nuno")], private=False)
    assert mod.main() == 1
    assert f.read == 0 and not f.issues and not f.confirmed


def test_not_configured():
    for missing in FULL:
        mod = load({k: v for k, v in FULL.items() if k != missing})
        f = Fake(mod, [msg(1, 1, mod.MARKERS[0] + "\nuno")])
        assert mod.main() == 0 and f.read == 0 and not f.issues, missing


if __name__ == "__main__":
    for name, fn in list(globals().items()):
        if name.startswith("test_"):
            fn()
            print("ok", name)
