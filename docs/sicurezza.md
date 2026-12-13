# Sicurezza e buon uso

**Italiano** · [English](safety.md)

FinanceTracker tiene i tuoi dati sul tuo computer e legge le spese dal tuo account Telegram. Per questo
quasi tutta la sicurezza dipende da poche abitudini. Sono queste.

## Le regole

1. **Il codice di accesso di Telegram non si dà a nessuno.** L'app lo chiede una volta sola, quando colleghi
   Telegram, e si scrive solo lì. Nessuno te lo chiederà mai, nemmeno lo sviluppatore: né in chat, né per
   email, né al telefono. Chi te lo chiede vuole il tuo account Telegram.
2. **Non condividere la cartella dei dati dell'app** (Impostazioni → Dati e cartelle → *Impostazioni,
   revisioni e backup*). Oltre alle impostazioni contiene l'accesso al tuo Telegram. Se ti serve aiuto,
   usa *Segnala un problema*: non mandare mai i file.
3. **Tieni per te la copia configurata del comando rapido** e le schermate che mostrano la chiave del bot.
4. **Il canale delle spese è solo tuo.** Non aggiungere altre persone: vedrebbero tutte le tue spese.
5. **Installa e aggiorna solo dal comando ufficiale o dalle
   [release di questo repository](https://github.com/Simon3Ragusa/FinanceTracker/releases).** L'installer
   controlla che i file siano quelli originali. Non usare copie ricevute da altri, nemmeno da un amico.
6. **Nelle segnalazioni descrivi il problema, non i tuoi dati.** Importi, nomi e banca non servono per capire
   cosa non va.
7. **I numeri dell'app sono stime.** Saldo e previsione si basano su quello che registri: per le decisioni
   importanti conta l'estratto della banca. La *Revisione* serve proprio a riallinearli.

## Se qualcosa va storto

| Cosa è successo | Cosa fare |
|---|---|
| Hai dato il codice di Telegram a qualcuno | Subito: Telegram → Impostazioni → Dispositivi → *Termina tutte le altre sessioni*. Poi attiva la verifica in due passaggi (Impostazioni → Privacy e sicurezza). |
| Hai perso o venduto il computer, o qualcuno ha copiato la cartella dei dati | Telegram → Impostazioni → Dispositivi → chiudi la sessione «FinanceTracker». Da quel momento la copia non serve più a niente. Sul computer nuovo ricollega Telegram. |
| La chiave del bot è finita in giro (file o screenshot condivisi) | In Telegram apri @BotFather → `/revoke` sul tuo bot. Elimina il comando sull'iPhone e reinstallalo incollando la nuova risposta di BotFather. In FinanceTracker non cambia niente. |
| Nel canale compaiono spese che non hai scritto tu | È il segnale di una chiave del bot esposta: come sopra. Le spese finte le scarti nell'export. |
| Qualcuno ti manda una "versione nuova" dell'app | Non aprirla. Gli aggiornamenti li propone l'app da sola. |

## Cosa fa l'app per te

- I tuoi movimenti restano sul tuo computer: non vanno su nessun server dello sviluppatore.
- Il comando rapido è uguale per tutti e non contiene segreti: i tuoi dati stanno nel tuo iCloud.
- Una segnalazione parte solo quando premi *Invia*, e prima vedi esattamente il testo.
- Gli aggiornamenti arrivano solo dalle release ufficiali, con verifica dei file.

Cosa esce dal tuo computer e come vengono trattate le segnalazioni: [Privacy](../PRIVACY.it.md).
