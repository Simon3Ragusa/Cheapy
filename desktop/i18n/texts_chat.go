package i18n

// Texts of the core actions and of the chat (log, commands, reports, alerts).

func init() {
	add(map[string][2]string{
		// bank import
		"bank.csv_unreadable":  {"Impossibile leggere il CSV: %s", "Cannot read the CSV: %s"},
		"bank.xls":             {"Il formato .xls (Excel 97) non è supportato: apri il file in Excel e salvalo come .xlsx oppure .csv.", "The .xls format (Excel 97) is not supported: open the file in Excel and save it as .xlsx or .csv."},
		"bank.unsupported":     {"Formato '%s' non supportato: usa un file .csv o .xlsx.", "Format '%s' not supported: use a .csv or .xlsx file."},
		"bank.empty":           {"Il file è vuoto.", "The file is empty."},
		"bank.column":          {"Colonna %d", "Column %d"},
		"bank.no_transactions": {"nessun movimento nel file della banca", "no transactions in the bank file"},

		// errors of the actions
		"err.fixed_move":              {"un costo fisso non può essere spostato in un altro mese: eliminalo e registralo a mano nel mese giusto", "a fixed cost cannot be moved to another month: delete it and record it by hand in the right month"},
		"err.tx_not_found":            {"movimento non trovato nell'estratto conto (è stato modificato in Excel?)", "transaction not found in the statement (was it changed in Excel?)"},
		"err.review_date":             {"la data deve essere successiva all'ultima revisione o al saldo iniziale (%s)", "the date must be after the last review or the initial balance (%s)"},
		"err.telegram_not_configured": {"Telegram non è configurato: completa la configurazione nelle impostazioni", "Telegram is not configured: complete the setup in the settings"},
		"err.link_stale":              {"il movimento scelto per il collegamento non c'è più o è già legato a un altro messaggio: niente è stato salvato, rileggi la chat", "the transaction chosen for the link is gone or already tied to another message: nothing was saved, read the chat again"},
		"err.export_no_category":      {"%s non ha una categoria: sceglila prima di salvarlo", "%s has no category: choose one before saving it"},
		"err.export_choice":           {"scelta sconosciuta: %q", "unknown choice: %q"},
		"err.export_chat_changed":     {"la chat Telegram è cambiata dopo l'anteprima: niente è stato salvato, ripeti l'export", "the Telegram chat changed after the preview: nothing was saved, run the export again"},
		"warn.mark_failed":            {"Dati salvati, ma non sono riuscito a segnare i messaggi in chat: %s", "Data saved, but I could not mark the messages in the chat: %s"},
		"note.cancelled":              {"(annullato)", "(cancelled)"},
		"note.adjustment":             {"Rettifica revisione del %s", "Review adjustment of %s"},

		// log in chat
		"log.tx":                   {"%s · %s del %s", "%s · %s on %s"},
		"log.added_manual":         {"Aggiunto a mano: %s", "Added by hand: %s"},
		"log.added_bank":           {"Aggiunti dal confronto con la banca:", "Added from the bank comparison:"},
		"log.deleted":              {"Eliminato: %s", "Deleted: %s"},
		"log.edited":               {"Modificato: %s\n→ %s", "Edited: %s\n→ %s"},
		"log.review":               {"✔ Revisione al %s", "✔ Review at %s"},
		"log.review_balances":      {"Saldo reale: %s · stimato: %s", "Actual balance: %s · estimated: %s"},
		"log.review_adjustment":    {"Registrata rettifica: %s %s", "Adjustment recorded: %s %s"},
		"log.export":               {"Export del %s", "Export of %s"},
		"log.reimport":             {"Reimport del %s", "Reimport of %s"},
		"log.read":                 {"Messaggi letti: %d", "Messages read: %d"},
		"log.saved":                {"Salvati: %d · Scartati: %d", "Saved: %d · Rejected: %d"},
		"log.fixed":                {"Costi fissi registrati: %d", "Fixed costs recorded: %d"},
		"log.anomalies":            {"⚠️ Messaggi da controllare:", "⚠️ Messages to check:"},
		"log.anomaly_mapped":       {"%s: categoria «%s» sconosciuta, salvato in «%s»", "%s: unknown category “%s”, saved in “%s”"},
		"log.anomaly_unknown":      {"%s: categoria «%s» sconosciuta, scartato", "%s: unknown category “%s”, rejected"},
		"log.anomaly_unknown_hint": {"%s: categoria «%s» sconosciuta (forse «%s»?), scartato", "%s: unknown category “%s” (maybe “%s”?), rejected"},
		"log.anomaly_invalid":      {"%s: scartato, %s", "%s: rejected, %s"},
		"log.anomaly_amount":       {"%s: salvato, ma %s", "%s: saved, but %s"},
		"log.anomaly_more":         {"… e altri %d", "… and %d more"},

		// chat commands (the names are understood in both languages; these are the ones shown)
		"cmd.balance":       {"/saldo", "/balance"},
		"cmd.balance.help":  {"saldo stimato e stato della revisione", "estimated balance and review status"},
		"cmd.budget":        {"/budget", "/budget"},
		"cmd.budget.help":   {"budget del mese in corso", "budget of the current month"},
		"cmd.forecast":      {"/previsione", "/forecast"},
		"cmd.forecast.help": {"quanto puoi spendere al giorno fino allo stipendio", "how much you can spend per day until payday"},
		"cmd.month":         {"/mese", "/month"},
		"cmd.month.help":    {"riepilogo del mese in corso", "summary of the current month"},
		"cmd.report":        {"/report", "/report"},
		"cmd.report.help":   {"report completo del mese precedente", "full report of the previous month"},
		"cmd.help":          {"/aiuto", "/help"},
		"cmd.help.help":     {"questo elenco", "this list"},

		// chat texts
		"chat.balance":        {"💰 Saldo stimato ad oggi: %s", "💰 Estimated balance today: %s"},
		"chat.last_review":    {"Ultima revisione: %s (saldo reale %s, %d giorni fa)", "Last review: %s (actual balance %s, %d days ago)"},
		"chat.no_review":      {"Nessuna revisione ancora fatta.", "No review done yet."},
		"chat.to_review":      {"Movimenti da revisionare: %d", "Transactions to review: %d"},
		"chat.left":           {"restano %s", "%s left"},
		"chat.over":           {"sforato di %s", "over by %s"},
		"chat.carry":          {" (incl. riporto %s)", " (incl. carry-over %s)"},
		"chat.no_budget":      {"🎯 Nessun budget impostato. Impostalo dall'app, sezione Budget.", "🎯 No budget set. Set it in the app, Budget section."},
		"chat.budget_title":   {"🎯 Budget di %s", "🎯 Budget for %s"},
		"chat.per_day":        {"Puoi spendere circa %s al giorno per %d giorni.", "You can spend about %s per day for %d days."},
		"chat.fc_title":       {"🔮 Previsione fino allo stipendio del %s (%d giorni)", "🔮 Forecast until payday on %s (%d days)"},
		"chat.fc_per_day":     {"Puoi spendere %s al giorno fino al %s mettendo da parte %s.", "You can spend %s per day until %s and put aside %s."},
		"chat.fc_limit":       {"Obiettivo di %s non raggiungibile: per non andare in rosso puoi spendere al massimo %s al giorno.", "The %s goal cannot be reached: to stay out of the red you can spend at most %s per day."},
		"chat.fc_waiting":     {"🔮 La previsione parte dal prossimo stipendio (atteso il %s): da lì l'app conosce il saldo di partenza.", "🔮 The forecast starts from the next salary (expected on %s): from then on the app knows the starting balance."},
		"chat.fc_not_enough":  {"Il saldo non basta ad arrivare allo stipendio: meglio non spendere.", "The balance is not enough to reach payday: better not to spend."},
		"chat.fc_pace":        {"Saldo stimato: %s · ritmo attuale %s/giorno", "Estimated balance: %s · current pace %s/day"},
		"chat.fc_behind":      {"⚠ Dati aggiornati al %s: esporta dall'app per una stima precisa.", "⚠ Data updated to %s: export from the app for an accurate estimate."},
		"chat.summary_title":  {"📅 Riepilogo di %s", "📅 Summary of %s"},
		"chat.report_title":   {"📊 Report di %s", "📊 Report for %s"},
		"chat.expenses":       {"Spese: %s", "Expenses: %s"},
		"chat.income":         {"Guadagni: %s", "Income: %s"},
		"chat.month_balance":  {"Saldo del mese: %s", "Month balance: %s"},
		"chat.top_categories": {"Categorie principali:", "Top categories:"},
		"chat.budgets_kept":   {"Budget rispettati: %d su %d", "Budgets kept: %d of %d"},
		"chat.review_diffs":   {"Differenze rilevate in revisione:", "Differences found in the reviews:"},
		"chat.end_balance":    {"Saldo conto a fine mese: %s", "Account balance at the end of the month: %s"},
		"chat.help_title":     {"🤖 Comandi disponibili (rispondo solo con l'app aperta):", "🤖 Available commands (I only answer while the app is open):"},
		"chat.budget_alert":   {"⚠️ Avviso budget", "⚠️ Budget alert"},
		"chat.since_initial":  {"dal saldo iniziale", "since the initial balance"},
		"chat.since_review":   {"dall'ultima revisione", "since the last review"},
		"chat.reminder":       {"🔎 Sono passati %d giorni %s (%s).\nControlla il saldo reale e fai una revisione dall'app.", "🔎 %d days have passed %s (%s).\nCheck the actual balance and do a review in the app."},
	})
}

func init() {
	add(map[string][2]string{
		// Telegram client
		"tg.not_authenticated": {"Telegram non è collegato: accedi dalle impostazioni", "Telegram is not connected: log in from the settings"},
		"tg.no_credentials":    {"Telegram non è disponibile in questa installazione: serve una versione ufficiale dell'app (o una build configurata con le chiavi Telegram del progetto)", "Telegram is not available in this installation: it needs an official version of the app (or a build set up with the project's Telegram keys)"},
		"tg.qr_stopped":        {"accesso con QR interrotto", "QR login stopped"},
		"tg.qr_expired":        {"il codice QR non è stato scansionato in tempo: riprova", "the QR code was not scanned in time: try again"},
		"tg.session_convert":   {"conversione della sessione Telegram: %w", "converting the Telegram session: %w"},
		"tg.connect_failed":    {"connessione a Telegram non riuscita: %w", "could not connect to Telegram: %w"},
		"tg.timeout":           {"connessione a Telegram: tempo scaduto (sei online?)", "connecting to Telegram: timed out (are you online?)"},
		"tg.unexpected":        {"risposta inattesa di Telegram", "unexpected answer from Telegram"},
		"tg.code_first":        {"prima chiedi il codice", "ask for the code first"},
		"tg.saved_messages":    {"Messaggi salvati", "Saved Messages"},
		"tg.channel_uncertain": {"il canale potrebbe essere già stato creato ma non lo trovo: controlla su Telegram e sceglilo con «Scegli chat»", "the channel may already exist but I cannot find it: check Telegram and pick it with “Choose chat”"},
		"tg.channel_has_chat":  {"una chat delle spese è già scelta: il canale non è stato creato", "an expenses chat is already chosen: the channel was not created"},
		"tg.chat_not_found":    {"non trovo la chat %d tra le tue conversazioni Telegram: sceglila di nuovo nelle impostazioni", "chat %d is not among your Telegram conversations: choose it again in the settings"},
		"tg.no_chat":           {"non hai ancora scelto la chat delle spese: sceglila nelle impostazioni", "you have not chosen the expenses chat yet: choose it in the settings"},
		"tg.bad_session":       {"la sessione non contiene un accesso valido", "the session does not contain a valid login"},

		// bot of the iPhone shortcut
		"bot.not_a_bot":       {"@%s non è un bot: usa lo username che BotFather ti ha dato (finisce con «bot»)", "@%s is not a bot: use the username BotFather gave you (it ends with “bot”)"},
		"bot.channel_about":   {"Spese per FinanceTracker: le scrive il comando rapido dell'iPhone", "Expenses for FinanceTracker: written by the iPhone shortcut"},
		"bot.create_failed":   {"non riesco a creare il canale: %w", "cannot create the channel: %w"},
		"bot.channel_missing": {"canale creato, ma Telegram non l'ha restituito: sceglilo dall'elenco delle chat", "channel created, but Telegram did not return it: choose it from the list of chats"},
		"bot.no_chat":         {"scegli prima la chat delle spese (o fai creare un canale nuovo)", "choose the expenses chat first (or have a new channel created)"},
		"bot.not_found":       {"non trovo il bot @%s: controlla lo username nel messaggio di BotFather (dopo «t.me/»)", "cannot find the bot @%s: check the username in BotFather's message (after “t.me/”)"},
		"bot.private_chat":    {"il bot non può scrivere in una chat privata o nei Messaggi salvati: fai creare un canale nuovo", "the bot cannot write in a private chat or in Saved Messages: have a new channel created"},
		"bot.add_failed":      {"non riesco ad aggiungere il bot alla chat «%s» (serve essere amministratore): %w", "cannot add the bot to the chat \"%s\" (you need to be an admin): %w"},
	})
}
