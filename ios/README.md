# Cheapy per Comandi Rapidi

Il template [Cheapy.cherri](Cheapy.cherri) è generico: niente dati personali, niente token. All’importazione chiede il codice di configurazione (dai Messaggi salvati) e tutta la risposta di BotFather. Le risposte restano solo nella copia installata sull’iPhone. Guida per l’utente: [docs/comando-rapido.md](../docs/comando-rapido.md).

## Preparare il file da distribuire

Compila con [Cherri](https://cherrilang.org/) v2.4.0 dalla radice del progetto. Il file non firmato si può generare anche su Windows.

```sh
cherri ios/Cheapy.cherri --skip-sign
```

Gli identificatori dei blocchi condizionali devono essere distinti. Con Cherri v2.4.0, l’opzione `--derive-uuids` può assegnare lo stesso identificatore a blocchi diversi.

Firma una volta il template generico, con le risposte vuote: su macOS con `shortcuts sign --mode anyone`, oppure con HubSign. Salva il risultato come `ios/Cheapy.shortcut`. Il file firmato inizia con `AEA1`. `release.yml` lo allega a ogni release e si ferma se manca o non è firmato. Va rifirmato solo quando cambia il `.cherri`. `TestShortcutTemplate` controlla che il template non contenga token.

## Collaudo su iPhone

Usa un bot e un canale di prova, mai le chat vere.

1. Nel wizard desktop aggiungi il bot di prova al canale di prova e invia il codice ai Messaggi salvati.
2. Installa il file firmato: verifica che chieda prima il codice e poi la risposta di BotFather.
3. Prova a incollare una risposta senza token, con due token diversi, e la risposta di un altro bot. Ogni volta deve comparire l’errore giusto e niente deve essere inviato.
4. Copia il link di prova dal wizard e aprilo sull’iPhone. Nel canale arriva il messaggio 📒 e Cheapy non lo importa.
5. Spegni il PC. Dal widget scegli una categoria, un importo e una nota. Verifica che il movimento compaia una sola volta nella chat e che non ci sia una notifica di conferma.
6. Revoca il token con `/revoke`: il comando deve dire che il token non è accettato. Togli il bot dal canale: il comando deve dire che Telegram ha rifiutato.
7. Con Cheapy aperto, verifica che il movimento sia letto con categoria, importo e nota corretti.
