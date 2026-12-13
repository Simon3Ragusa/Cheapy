package i18n

// Texts of the app package: errors shown by the interface, update, iPhone shortcut.

func init() {
	add(map[string][2]string{
		"app.not_available":        {"non disponibile nella versione web", "not available in the web version"},
		"app.already_open":         {"FinanceTracker è già aperto (nella finestra o nel browser): chiudi l'altra copia e riprova. Aperte insieme si sovrascriverebbero i dati a vicenda", "FinanceTracker is already open (in the window or in the browser): close the other copy and try again. Open together they would overwrite each other's data"},
		"app.choose_category":      {"scegli una categoria", "choose a category"},
		"app.amount_positive":      {"l'importo deve essere maggiore di zero", "the amount must be greater than zero"},
		"app.bad_month":            {"mese non valido: %q", "invalid month: %q"},
		"app.review_future":        {"la revisione non può essere nel futuro", "the review cannot be in the future"},
		"app.category_name":        {"ogni categoria deve avere un nome", "every category needs a name"},
		"app.category_twice":       {"la categoria «%s» compare due volte", "the category \"%s\" appears twice"},
		"app.fixed_cost_invalid":   {"controlla il costo fisso «%s»: servono descrizione, categoria, importo e giorno (1-31)", "check the fixed cost \"%s\": it needs description, category, amount and day (1-31)"},
		"app.bad_initial_date":     {"data del saldo iniziale non valida", "invalid date of the initial balance"},
		"app.bad_pay_day":          {"il giorno dello stipendio va da 1 a 31 (0 = automatico)", "the payday goes from 1 to 31 (0 = automatic)"},
		"app.statements_dir_title": {"Cartella degli estratti conto", "Folder of the statements"},
		"app.no_export":            {"nessun export in corso", "no export in progress"},
		"app.file_too_big":         {"il file è troppo grande (più di 20 MB): è davvero l'estratto della banca?", "the file is too big (more than 20 MB): is it really the bank statement?"},
		"app.open_bank_first":      {"apri prima il file della banca", "open the bank file first"},
		"app.mapping_incomplete":   {"indica almeno la colonna della data e quella dell'importo (o entrate e uscite)", "choose at least the date column and the amount column (or money in and money out)"},
		"app.no_valid_rows":        {"nessun movimento valido con queste colonne: controlla data e importo", "no valid transaction with these columns: check date and amount"},
		"app.no_comparison":        {"nessun confronto in corso", "no comparison in progress"},
		"app.bank_paused":          {"il confronto con la banca è temporaneamente sospeso", "the comparison with the bank is temporarily suspended"},
		"app.bank_category":        {"scegli una categoria valida per ogni movimento da aggiungere", "choose a valid category for every transaction to add"},
		"app.no_statement":         {"l'estratto di questo mese non esiste ancora", "the statement of this month does not exist yet"},
		"app.telegram_first":       {"collega prima Telegram (qui sopra): serve per preparare la chat del bot", "connect Telegram first (above): it is needed to prepare the bot's chat"},
		"app.iphone_need_channel":  {"scegli prima un gruppo o un canale come chat delle spese", "choose a group or a channel as the expenses chat first"},
		"app.iphone_no_categories": {"nessuna categoria utilizzabile dal comando iPhone", "no category the iPhone shortcut can use"},
		"app.iphone_bad_name":      {"«%s» non è nel comando: virgola, punto e virgola o «/» iniziale nel nome romperebbero il messaggio. Rinominala nelle Categorie", "\"%s\" is not in the shortcut: a comma, a semicolon or a leading \"/\" in the name would break the message. Rename it in Categories"},
		"app.iphone_collision":     {"«%s» non è nel comando: il messaggio finirebbe in «%s» (stesso nome o alias). Correggi gli alias nelle Categorie", "\"%s\" is not in the shortcut: the message would end up in \"%s\" (same name or alias). Fix the aliases in Categories"},

		// problem reports
		"report.too_short":      {"descrivi il problema in almeno 10 caratteri", "describe the problem in at least 10 characters"},
		"report.too_long":       {"la descrizione è troppo lunga (al massimo %d caratteri)", "the description is too long (at most %d characters)"},
		"report.technical":      {"Versione %s · %s · lingua %s", "Version %s · %s · language %s"},
		"report.off":            {"le segnalazioni non sono attive in questa versione", "reports are not active in this version"},
		"report.telegram_first": {"collega prima Telegram (Impostazioni → Telegram): la segnalazione parte dal tuo account", "connect Telegram first (Settings → Telegram): the report is sent from your account"},
		"report.wait":           {"hai appena inviato una segnalazione: riprova tra %d secondi", "you have just sent a report: try again in %d seconds"},
		"report.bot_missing":    {"il bot delle segnalazioni @%s non esiste o non è un bot", "the reports bot @%s does not exist or is not a bot"},

		// update
		"upd.unsupported_os": {"aggiornamento automatico non disponibile su questo sistema", "automatic update not available on this system"},
		"upd.offline":        {"non riesco a contattare GitHub (sei online?): %w", "cannot reach GitHub (are you online?): %w"},
		"upd.github_status":  {"GitHub ha risposto %s", "GitHub answered %s"},
		"upd.no_digest":      {"la release non contiene l'impronta di %s", "the release does not contain the digest of %s"},
		"upd.not_installed":  {"non è un'app installata: aggiornala con il comando di installazione", "this is not an installed app: update it with the install command"},
		"upd.manual":         {"questa copia non si aggiorna da sola: usa il comando di installazione", "this copy does not update itself: use the install command"},
		"upd.latest":         {"hai già l'ultima versione (%s)", "you already have the latest version (%s)"},
		"upd.cannot_write":   {"non posso scrivere in %s: rilancia il comando di installazione (%w)", "cannot write to %s: run the install command again (%w)"},
		"upd.bad_digest":     {"il file scaricato non corrisponde all'impronta della release: aggiornamento annullato", "the downloaded file does not match the digest of the release: update cancelled"},
		"upd.unzip":          {"estrazione non riuscita: %s", "extraction failed: %s"},
		"upd.no_app":         {"lo zip della release non contiene FinanceTracker.app", "the release zip does not contain FinanceTracker.app"},
		"upd.replace":        {"non riesco a sostituire %s: %w", "cannot replace %s: %w"},
		"upd.install":        {"non riesco a installare la versione nuova: %w", "cannot install the new version: %w"},
		"upd.restarting":     {"FinanceTracker si sta riavviando", "FinanceTracker is restarting"},

		// iPhone shortcut
		"doc.shortcut":      {"comando-rapido.md", "iphone-shortcut.md"},
		"doc.safety":        {"sicurezza.md", "safety.md"},
		"bot.channel_title": {"Spese FinanceTracker", "FinanceTracker expenses"},
		"app.bot_username":  {"scrivi lo username del bot (es. @spese_mario_bot), non il token: il token va solo sull'iPhone", "write the bot's username (e.g. @mario_expenses_bot), not the token: the token goes only on the iPhone"},
		"app.bot_first":     {"aggiungi prima il bot alla chat delle spese", "add the bot to the expenses chat first"},
		"app.saved_failed":  {"il codice potrebbe non essere arrivato (%v). Guarda prima nei Messaggi salvati: se c'è, usa il più recente; altrimenti riprova o usa «Copia codice»", "the code may not have arrived (%v). Look in Saved Messages first: if it is there, use the newest; otherwise try again or use “Copy code”"},
	})
}

func init() {
	add(map[string][2]string{
		// web server (browser version)
		"web.already_open":   {"FinanceTracker è già aperto:", "FinanceTracker is already open:"},
		"web.cannot_start":   {"Non riesco ad avviare il server:", "Cannot start the server:"},
		"web.open_at":        {"FinanceTracker è aperto nel browser:", "FinanceTracker is open in the browser:"},
		"web.keep_open":      {"Lascia aperta questa finestra mentre usi l'app; chiudila per spegnerla.", "Keep this window open while you use the app; close it to shut it down."},
		"web.unknown_action": {"azione sconosciuta", "unknown action"},
		"web.bad_arguments":  {"argomenti non validi", "invalid arguments"},
		"web.bad_argument":   {"argomento non valido: %s", "invalid argument: %s"},
		"web.internal":       {"errore interno: %s", "internal error: %s"},
	})
}
