# Widget per iPhone

**Italiano** · [English](iphone-shortcut.md)

Un tocco sul widget della schermata Home, poi categoria, importo e nota: la spesa arriva nella chat delle spese anche a computer spento, e FinanceTracker la importa alla prossima apertura. Il messaggio lo scrive un tuo bot Telegram. Il computer non vede mai il token del bot e niente passa da altri servizi.

È facoltativo. Puoi configurarlo alla fine della prima configurazione o quando vuoi in **Impostazioni → Telegram → Widget per iPhone**. Serve Telegram collegato e un gruppo o canale come chat delle spese. FinanceTracker può crearti un canale privato.

| # | Dove | Cosa fare | Cosa vedi dopo |
|---|---|---|---|
| 1 | iPhone o computer, Telegram | Apri la chat **@BotFather** e invia `/newbot`. Scegli un nome e uno username che finisce con `bot`. Hai già un bot? Invia `/mybots`. | BotFather risponde con `t.me/<username>` e il token. |
| 2 | Computer, FinanceTracker | Scrivi lo **@username** del bot (mai il token) e premi **Aggiungi**. FinanceTracker aggiunge il bot col tuo account e il minimo dei permessi: in un canale amministratore che può solo pubblicare, in un gruppo membro semplice. | «@bot può scrivere in …». |
| 3 | Computer, FinanceTracker | Premi **Invia ai Messaggi salvati**. Il codice di configurazione va nei tuoi Messaggi salvati. Contiene chat, nome del bot, lingua e categorie: niente token. Se dà errore, guarda prima nei Messaggi salvati, poi usa **Copia codice**. | «Codice inviato ai Messaggi salvati». |
| 4 | iPhone, Telegram (stesso account) | **Chat** → cerca **Messaggi salvati** (in inglese *Saved Messages*) → tieni premuto il messaggio più recente che inizia con `{"type":"financetracker.iphone"` → **Copia**. | Il codice è negli appunti. |
| 5 | iPhone, Telegram → Comandi | Nello stesso messaggio tocca il link che finisce con `FinanceTracker.shortcut` → **Configura comando rapido**. Prima domanda: incolla il codice. Seconda: torna in Telegram → BotFather → tieni premuta la risposta col token → **Copia**, torna in Comandi e incolla **tutto** il messaggio → **Aggiungi comando rapido**. | FinanceTracker compare in Comandi. |
| 6 | iPhone, Comandi | Copia il link di prova dal wizard sul PC e aprilo sull’iPhone. Usa il nome esatto della copia in Comandi. | Un messaggio 📒 nella chat delle spese. FinanceTracker non lo importa. |
| 7 | iPhone, schermata Home | Tieni premuto → **Modifica** → **Aggiungi widget** → **Comandi** → scegli la dimensione → tocca il widget e scegli **FinanceTracker**. | Un tocco apre le categorie. |

Il comando prende dalla risposta incollata solo il token. Si ferma se non c’è un token, se ce ne sono più di uno diversi, o se il token è di un bot diverso da quello aggiunto al punto 2. Prima di ogni invio chiede a Telegram se il token funziona ancora per quel bot.

**Tieni per te la tua copia.** Il file scaricato è generico e non contiene niente di tuo. La tua copia configurata contiene il token: non condividerla mai (link iCloud, AirDrop).

## Quando qualcosa non va

- **«Altro bot» o «token non accettato»**: elimina il comando e reinstallalo con la risposta giusta o più recente di BotFather.
- **«Telegram ha rifiutato»**: non è stato registrato niente. Rifai il punto 2, per esempio dopo aver tolto il bot dalla chat o cambiato chat.
- **«Non so se è arrivato»**: guarda nella chat prima di riprovare, per non contare la spesa due volte. Vale anche se hai toccato due volte.
- **Il bot non si trova**: controlla lo username nel messaggio di BotFather, dopo `t.me/`.
- **Categorie o chat cambiate**: l’app lo segnala al punto 3. Invia di nuovo il codice, poi elimina il comando e reinstallalo.
- **Token condiviso per errore**: in BotFather invia `/revoke` e scegli il bot. Poi reinstalla il comando con la nuova risposta. In FinanceTracker non cambia niente.
- **Uscito da Telegram sul computer**: il widget continua a funzionare perché usa il bot. Accedi di nuovo in Impostazioni → Telegram per importare.

Il template e come si firma: [ios/README.md](../ios/README.md).
