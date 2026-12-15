# Privacy

**Italiano** · [English](PRIVACY.md)

Cheapy è un programma che gira sul tuo computer. Non ha account, server propri né statistiche d'uso.
Questa pagina dice quali dati escono dal tuo computer, dove vanno e cosa puoi fare. Le regole per tenerli al
sicuro sono in [Sicurezza e buon uso](docs/sicurezza.md).

## Dati che restano sul tuo computer

Impostazioni, estratti conto, revisioni, backup e sessione Telegram sono salvati solo nella cartella dati
dell'app (Mac: `~/Library/Application Support/Cheapy`, Windows: `%APPDATA%\Cheapy`). Le installazioni esistenti possono continuare a usare la cartella dati originale. Lo
sviluppatore non li riceve mai.

## Dati che escono dal tuo computer

| Quando | Cosa | Dove |
|---|---|---|
| Colleghi Telegram | I messaggi della chat delle spese che scegli, letti e scritti con il tuo account; le spese mandate dal comando rapido attraverso il tuo bot | Telegram, secondo la sua [informativa privacy](https://telegram.org/privacy) |
| L'app controlla gli aggiornamenti | Una richiesta dell'ultima versione (come visitare una pagina web: GitHub vede il tuo indirizzo IP) | GitHub, secondo la sua [informativa privacy](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement) |
| Invii una segnalazione | Il testo che scrivi e, se spunti la casella, versione dell'app, sistema e lingua | Telegram, poi GitHub (vedi sotto) |

## Segnalazioni di problemi

Inviare una segnalazione è sempre una tua scelta: niente parte in automatico.

1. La segnalazione parte dal **tuo account Telegram** verso il bot delle segnalazioni. Telegram conserva la
   conversazione con il bot come qualsiasi altra chat: lì puoi cancellare i tuoi messaggi.
2. Ogni 30 minuti una GitHub Action legge il bot, trasforma ogni segnalazione in una issue di un
   **repository privato** che contiene solo le segnalazioni (la legge solo lo sviluppatore), e ti risponde su
   Telegram con il numero. Se la segnalazione rivela un problema da correggere, lo sviluppatore apre una issue
   pubblica con parole sue, senza copiare il tuo testo.
3. La issue contiene solo il testo della segnalazione. Nome, username, numero di telefono e id Telegram **non**
   vengono mai scritti nella issue né nei log; l'Action usa il tuo id Telegram solo durante l'esecuzione, per
   risponderti e per limitare quante segnalazioni può inviare una persona alla volta.

Non scrivere importi, nomi o altri dati personali in una segnalazione: non servono a capire il problema.

**Base giuridica**: il tuo consenso, dato inviando la segnalazione (GDPR art. 6, par. 1, lett. a). Puoi
revocarlo quando vuoi chiedendo di cancellare la segnalazione. **Conservazione**: la issue resta finché il
problema non è risolto e chiuso, o finché non chiedi di cancellarla.

## I tuoi diritti

Puoi chiedere di vedere, correggere o cancellare una segnalazione che hai inviato, o fare domande su questa
pagina, scrivendo a **PRIVACY_EMAIL**. Indica di quale issue si tratta (il numero che ti ha mandato il bot).
Puoi anche rivolgerti al [Garante per la protezione dei dati personali](https://www.garanteprivacy.it).

*Ultimo aggiornamento: dicembre 2026.*
