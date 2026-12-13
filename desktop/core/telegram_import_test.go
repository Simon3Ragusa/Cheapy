package core

import (
	"os"
	"slices"
	"testing"
)

// Telegram import: identity per chat and message, bookmark per chat, older data, choices. Fake data only.

func tgService(t *testing.T, chat int64, msgs ...RawMessage) (*Service, *fakeChat) {
	t.Helper()
	s := emptyService(t)
	c := &fakeChat{msgs: msgs}
	s.Telegram, s.Settings.Channel = c, chat
	return s, c
}

func prepare(t *testing.T, s *Service, fromStart bool) *ExportPreview {
	t.Helper()
	pv, err := s.PrepareExport(fromStart)
	if err != nil {
		t.Fatal(err)
	}
	return pv
}

func confirm(t *testing.T, s *Service, pv *ExportPreview, choices map[int64]ExportChoice) ExportResult {
	t.Helper()
	res, err := s.ConfirmExport(pv, nil, choices)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func refs(s *Service) []string {
	var out []string
	for _, ym := range s.AvailableMonths() {
		for _, m := range s.MonthTransactions(ym) {
			out = append(out, m.Ref)
		}
	}
	slices.Sort(out)
	return out
}

func switchChat(t *testing.T, s *Service, c *fakeChat, chat int64, msgs []RawMessage) {
	t.Helper()
	if err := s.SwitchTelegramChat(s.Settings.Channel, chat); err != nil {
		t.Fatal(err)
	}
	s.Settings.Channel, c.msgs = chat, msgs
}

func ids(ps []ParsedMessage) []int64 {
	out := []int64{}
	for _, p := range ps {
		out = append(out, p.MsgID)
	}
	return out
}

// Two chats with the same message ids do not hide each other; going back reads from where it was.
func TestImportSwitchChatAwayAndBack(t *testing.T) {
	chatA := []RawMessage{{1, dt("2026-11-10T09:00"), "Spesa, 16,80"}, {2, dt("2026-11-10T10:00"), "Spesa, 2,50"}}
	chatB := []RawMessage{{1, dt("2026-11-11T09:00"), "Cibo, 8,87"}, {2, dt("2026-11-11T10:00"), "Spesa, 1"}}
	s, c := tgService(t, 100, chatA...)
	equal(t, "A added", confirm(t, s, prepare(t, s, false), nil).Added, 2)

	switchChat(t, s, c, 200, chatB)
	pv := prepare(t, s, false)
	equal(t, "B valid", ids(pv.Valid), []int64{1, 2})
	equal(t, "B added", confirm(t, s, pv, nil).Added, 2)
	equal(t, "refs", refs(s), []string{"TG-1@100", "TG-1@200", "TG-2@100", "TG-2@200"})

	switchChat(t, s, c, 100, append(chatA, RawMessage{3, dt("2026-11-12T09:00"), "Spesa, 3"}))
	pv = prepare(t, s, false)
	equal(t, "A bookmark kept", pv.Bookmark.MsgID, 2)
	equal(t, "A only new", ids(pv.Valid), []int64{3})
	confirm(t, s, pv, nil)
	pv = prepare(t, s, true)
	equal(t, "A reread", []any{len(pv.Valid), len(pv.Ambiguous), len(pv.Present)}, []any{0, 0, 3})
	equal(t, "A reread adds nothing", confirm(t, s, pv, nil).Added, 0)
	equal(t, "rows", len(refs(s)), 5)
}

// A bookmark file and "TG-<id>" rows of an older version stay readable; the rows are never given to a chat
// without the person's choice.
func TestImportLegacyBookmarkAndRefs(t *testing.T) {
	msgs := []RawMessage{{1, dt("2026-11-05T09:00"), "Spesa, 10"}, {2, dt("2026-11-06T09:00"), "Spesa, 20"},
		{3, dt("2026-11-07T09:00"), "Spesa, 30"}}
	s, c := tgService(t, 100, msgs...)
	s.AddTransactions([]Transaction{mov("2026-11-05T09:00", "Spesa", 10, "", SourceTelegram, "TG-1"),
		mov("2026-11-06T09:00", "Spesa", 20, "", SourceTelegram, "TG-2")})
	if err := os.WriteFile(s.Store.Resolve(s.Settings.BookmarkFile),
		[]byte(`{"msg_id": 2, "data_messaggio": "2026-11-06T09:00", "esportato_il": "2026-11-06T10:00"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pv := prepare(t, s, false)
	equal(t, "old bookmark adopted", []any{pv.Bookmark.MsgID, ids(pv.Valid), len(pv.Ambiguous)}, []any{2, []int64{3}, 0})
	confirm(t, s, pv, nil)
	bm, _ := s.Store.Bookmark(s.Settings)
	equal(t, "flat bookmark still written", []any{bm.MsgID, bm.Chat}, []any{3, 100})

	// reread: the old rows may be this chat's or another one's: shown, not decided, not deferred
	pv = prepare(t, s, true)
	equal(t, "ambiguous", ids(pv.Ambiguous), []int64{1, 2})
	confirm(t, s, pv, nil)
	equal(t, "nothing added", refs(s), []string{"TG-1", "TG-2", "TG-3@100"})
	st, _ := s.Store.TelegramState(s.Settings)
	equal(t, "not deferred", len(st.Chats[100].Deferred), 0)

	// another chat with the same ids: ambiguous too, left for later until chosen
	switchChat(t, s, c, 200, msgs[:2])
	pv = prepare(t, s, false)
	equal(t, "B ambiguous", ids(pv.Ambiguous), []int64{1, 2})
	c.marked = nil
	confirm(t, s, pv, nil)
	if len(c.marked) > 0 {
		t.Errorf("messages left for later must not be marked: %v", c.marked)
	}
	pv = prepare(t, s, false)
	equal(t, "B still to check", []any{ids(pv.Ambiguous), pv.Ambiguous[0].Deferred}, []any{[]int64{1, 2}, true})
	// message 1 is the old row, message 2 is not: link one, import the other
	confirm(t, s, pv, map[int64]ExportChoice{1: {ChoiceLink, "TG-1"}, 2: {Action: ChoiceImport}})
	equal(t, "rows", refs(s), []string{"TG-1", "TG-2", "TG-2@200", "TG-3@100"})
	equal(t, "B done", prepare(t, s, false).Empty(), true)

	// the old TG-1 now belongs to chat 200: chat 100's message 1 is not saved, so it is offered
	switchChat(t, s, c, 100, msgs)
	pv = prepare(t, s, true)
	equal(t, "A after the link", []any{ids(pv.Valid), ids(pv.Ambiguous)}, []any{[]int64{1}, []int64{2}})
}

// A row moved to another month and a confirm repeated (a retry, or two previews) never save twice.
func TestImportMovedRowAndRetry(t *testing.T) {
	s, _ := tgService(t, 100, RawMessage{1, dt("2026-11-10T09:00"), "Spesa, 16,80"})
	pv := prepare(t, s, false)
	pv2 := prepare(t, s, false)
	confirm(t, s, pv, nil)
	nov := s.MonthTransactions(YearMonth{2026, 11})[0]
	moved := nov
	moved.Date = dt("2026-10-30T09:00")
	if err := s.EditTransaction(nov, moved); err != nil {
		t.Fatal(err)
	}
	equal(t, "retry", confirm(t, s, pv, nil).Added, 0)
	equal(t, "second preview", confirm(t, s, pv2, nil).Added, 0)
	equal(t, "reread", len(prepare(t, s, true).Present), 1)
	equal(t, "rows", []int{len(s.MonthTransactions(YearMonth{2026, 10})), len(s.MonthTransactions(YearMonth{2026, 11}))}, []int{1, 0})
}

// Left for later: not saved nor marked, proposed again after newer messages until decided.
func TestImportDeferThenConfirm(t *testing.T) {
	s, c := tgService(t, 100, RawMessage{1, dt("2026-11-10T09:00"), "Spesa, 1"},
		RawMessage{2, dt("2026-11-10T10:00"), "Spesa, 2"}, RawMessage{3, dt("2026-11-10T11:00"), "Spesa, 3"})
	res := confirm(t, s, prepare(t, s, false), map[int64]ExportChoice{2: {Action: ChoiceLater}})
	equal(t, "added", res.Added, 2)
	if _, ok := c.marked[2]; ok {
		t.Error("a message left for later must not be marked")
	}
	c.msgs = append(c.msgs, RawMessage{4, dt("2026-11-11T09:00"), "Spesa, 4"})
	pv := prepare(t, s, false)
	equal(t, "proposed again", []any{ids(pv.Valid), pv.Valid[0].Deferred}, []any{[]int64{2, 4}, true})
	confirm(t, s, pv, nil) // unchanged: 2 stays for later, 4 is saved
	pv = prepare(t, s, false)
	equal(t, "still there", ids(pv.Valid), []int64{2})
	confirm(t, s, pv, map[int64]ExportChoice{2: {Action: ChoiceImport}})
	equal(t, "rows", refs(s), []string{"TG-1@100", "TG-2@100", "TG-3@100", "TG-4@100"})
	st, _ := s.Store.TelegramState(s.Settings)
	equal(t, "bookmark", []any{st.Chats[100].MsgID, len(st.Chats[100].Deferred)}, []any{4, 0})
	equal(t, "nothing left", prepare(t, s, false).Empty(), true)
}

// A link keeps the row as it is, can be repeated, and is refused when the row is gone or taken.
func TestImportLinkCheckedAndIdempotent(t *testing.T) {
	s, c := tgService(t, 100, RawMessage{1, dt("2026-11-10T09:00"), "Spesa, 16,80"},
		RawMessage{2, dt("2026-11-10T10:00"), "Spesa, 2,50"}, RawMessage{3, dt("2026-11-10T11:00"), "Spesa, 8,87"})
	man := mov("2026-11-09T20:00", "Cibo fuori", 16.8, "a mano", SourceManual, "MAN-1")
	other := mov("2026-11-09T21:00", "Spesa", 2.5, "", SourceTelegram, "TG-7@100")
	s.AddTransactions([]Transaction{man, other})
	pv := prepare(t, s, false)

	// no such row, another message's row, the same row twice
	for _, bad := range []map[int64]ExportChoice{
		{1: {ChoiceLink, "MAN-gone"}},
		{2: {ChoiceLink, "TG-7@100"}},
		{1: {ChoiceLink, "MAN-1"}, 2: {ChoiceLink, "MAN-1"}},
	} {
		if _, err := s.ConfirmExport(pv, nil, bad); err != ErrLinkStale {
			t.Errorf("%v: expected ErrLinkStale, got %v", bad, err)
		}
	}
	equal(t, "nothing written", refs(s), []string{"MAN-1", "TG-7@100"})

	link := map[int64]ExportChoice{1: {ChoiceLink, "MAN-1"}, 2: {Action: ChoiceLater}, 3: {Action: ChoiceLater}}
	equal(t, "link adds nothing", confirm(t, s, pv, link).Added, 0)
	equal(t, "marked", c.marked[1][1], MarkExported)
	equal(t, "retry", confirm(t, s, pv, link).Added, 0)
	row := s.MonthTransactions(YearMonth{2026, 11})[0]
	equal(t, "row unchanged", []any{row.Ref, row.Category, row.Amount, row.Note, ISOMinutes(row.Date)},
		[]any{"MAN-1", "Cibo fuori", 16.8, "a mano", "2026-11-09T20:00"})
	pv = prepare(t, s, true)
	equal(t, "linked", []any{ids(pv.Present), pv.Present[0].Linked, ids(pv.Valid)}, []any{[]int64{1}, true, []int64{2, 3}})
	// the row is taken now: the other message cannot have it
	if _, err := s.ConfirmExport(pv, nil, map[int64]ExportChoice{2: {ChoiceLink, "MAN-1"}}); err != ErrLinkStale {
		t.Errorf("expected ErrLinkStale, got %v", err)
	}
}

// A ready message discarded by hand is marked ❌, never saved, and stays discarded for its chat only, also
// rereading from the start and after switching chat away and back.
func TestImportDiscardReady(t *testing.T) {
	msgs := []RawMessage{{1, dt("2026-11-10T09:00"), "Spesa, 1"}, {2, dt("2026-11-10T10:00"), "Spesa, 2"}}
	s, c := tgService(t, 100, msgs...)
	pv := prepare(t, s, false)
	equal(t, "ready", ids(pv.Valid), []int64{1, 2})
	discard := map[int64]ExportChoice{2: {Action: ChoiceDiscard}}
	equal(t, "added", confirm(t, s, pv, discard).Added, 1)
	equal(t, "marked", c.marked[2][1], MarkRejected)
	equal(t, "retry", confirm(t, s, pv, map[int64]ExportChoice{2: {Action: ChoiceImport}}).Added, 0)
	equal(t, "rows", refs(s), []string{"TG-1@100"})

	pv = prepare(t, s, true)
	equal(t, "reread", []any{ids(pv.Valid), len(pv.Present), pv.AlreadyPresent}, []any{[]int64{}, 1, 2})
	switchChat(t, s, c, 200, msgs)
	equal(t, "other chat, same ids", ids(prepare(t, s, false).Valid), []int64{1, 2})
	switchChat(t, s, c, 100, msgs)
	equal(t, "back: still discarded", ids(prepare(t, s, true).Valid), []int64{})
}

func TestParseTgRef(t *testing.T) {
	type r struct {
		Msg, Chat   int64
		HasChat, OK bool
	}
	got := []r{}
	for _, ref := range []string{"TG-7", "TG-7@-1001234567890", "TG-x", "MAN-1", TgRef(-100, 5)} {
		m, c, h, ok := parseTgRef(ref)
		got = append(got, r{m, c, h, ok})
	}
	equal(t, "parse", got, []r{{7, 0, false, true}, {7, -1001234567890, true, true}, {}, {}, {5, -100, true, true}})
}
