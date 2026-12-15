<div align="center">

<img src="docs/assets/logo.svg" alt="Logo di Cheapy" width="112">

# Cheapy

**Tieni traccia di spese e guadagni dal computer, da una chat Telegram o con un comando rapido dall'iPhone,<br>e sai ogni giorno quanto puoi spendere fino allo stipendio.**

[![Release](https://img.shields.io/github/v/release/Simon3Ragusa/Cheapy?label=release)](https://github.com/Simon3Ragusa/Cheapy/releases/latest)
[![CI](https://github.com/Simon3Ragusa/Cheapy/actions/workflows/ci.yml/badge.svg)](https://github.com/Simon3Ragusa/Cheapy/actions/workflows/ci.yml)
![Windows | macOS](https://img.shields.io/badge/platform-Windows%20%7C%20macOS-555)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue)](LICENSE)

**Italiano** · [English](README.md)

</div>

App per tenere traccia di spese e guadagni, anche scritti in una chat Telegram o con un comando rapido
dall'iPhone. Mostra quanto puoi spendere ogni giorno fino al prossimo stipendio, il budget e le revisioni del saldo.
Funziona su **Windows** e **Mac**, in **italiano** o **inglese**, e i
dati restano solo sul tuo computer.

## Installazione

Scarica l'installer dal link per il tuo computer, aprilo con un doppio clic e segui i passaggi. Al primo avvio, Cheapy ti guida nella configurazione.

- [Scarica Cheapy per Windows](https://github.com/Simon3Ragusa/Cheapy/releases/latest/download/Cheapy-Setup.exe). Dopo l'installazione trovi Cheapy nel menu Start.
- [Scarica Cheapy per Mac](https://github.com/Simon3Ragusa/Cheapy/releases/latest/download/Cheapy-mac.pkg). Dopo l'installazione trovi Cheapy in Applicazioni.

Gli installer sono distribuiti senza certificati di firma a pagamento. Il sistema può mostrare un avviso al primo avvio dell'installer. Su Mac, dopo aver provato ad aprire il pacchetto ufficiale, puoi autorizzarlo da **Impostazioni di Sistema → Privacy e Sicurezza → Apri comunque**. [Guida Apple](https://support.apple.com/it-it/102445)

### Installazione da riga di comando

**Mac**

```bash
curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/Cheapy/main/install.sh | bash
```

**Windows**

```powershell
irm https://raw.githubusercontent.com/Simon3Ragusa/Cheapy/main/install.ps1 | iex
```

Al primo avvio una configurazione guidata ti chiede lingua, saldo, giorno dello stipendio, categorie e spese fisse.
Lo stesso comando serve anche per reinstallare o riparare l'app: i dati non vengono toccati.

> **Usi la versione browser?** Non viene più pubblicata. Chiudila (la finestra nera o quella del Terminale),
> poi installa Cheapy per il tuo computer. L'app usa la stessa cartella dei dati, quindi ritrovi
> tutto com'era: niente viene spostato o cancellato in automatico e la vecchia versione browser resta dov'è.

Gli script scaricano l'app dalle [release di Cheapy](https://github.com/Simon3Ragusa/Cheapy/releases) e ne verificano l'impronta SHA-256.

## Cosa fa

- **Panoramica**: quanto puoi spendere oggi, spese ed entrate del mese confrontate con il precedente, spese giorno
  per giorno o settimana per settimana, dove vanno i soldi, tutti i movimenti con ricerca e filtri.
- **Analisi**: più mesi insieme: mese per mese, categorie nel tempo, tabella categorie × mesi, giorno della
  settimana, momento della giornata, calendario, spese più grandi e posti dove spendi di più.
- **Previsione** (da stipendio a stipendio): `(saldo di oggi − costi fissi in arrivo − obiettivo) ÷ giorni allo
  stipendio`. L'obiettivo è arrivare allo stipendio con quello che avevi prima del precedente più la cifra *da
  mettere da parte*. Il ritmo attuale conta solo le spese variabili (niente costi fissi, categorie escluse dai
  grafici, spese singole sopra la soglia *straordinaria*) e dà il saldo previsto allo stipendio.
- **Budget**: un tetto mensile, totale e/o per categoria, con l'opzione di riportare l'avanzo e un avviso in chat
  quando una categoria arriva a una soglia.
- **Revisione**: inserisci il saldo reale del conto; l'app mostra la differenza con la sua stima e può
  registrarla come rettifica. I movimenti cambiati dopo una revisione vengono segnalati.
- **Confronto con la banca** (*temporaneamente sospeso*: per ora non disponibile nell'app): apri la lista movimenti scaricata dalla banca (CSV o Excel). L'app mostra cosa c'è in
  banca ma non nell'app (e lo aggiunge con un clic) e viceversa.
- **Costi fissi**: affitto, abbonamenti… registrati da soli ogni mese nel giorno indicato.

## Telegram e iPhone (facoltativo)

1. **Collegare Telegram** (Impostazioni → Telegram): inserisci una volta API ID e API hash dal [portale ufficiale di Telegram](https://my.telegram.org/apps). Poi inquadra il codice QR col telefono (Telegram →
   Impostazioni → Dispositivi → Collega dispositivo desktop), oppure accedi col numero e il codice. Poi scegli la chat
   delle spese. Puoi farlo anche più tardi: la configurazione iniziale lo propone alla fine.
2. **Widget per iPhone**: crea un bot con [@BotFather](https://t.me/BotFather) (`/newbot`) e scrivi il suo @username
   in Impostazioni → Telegram → *Widget per iPhone*. L'app aggiunge il bot alla chat delle spese e manda il codice di
   configurazione ai tuoi Messaggi salvati. Il token va solo nel comando sull'iPhone. Segui la [guida al widget](docs/comando-rapido.md).

### Formato dei messaggi

```
Categoria, importo, note
```

- La categoria è riconosciuta per nome o alias (maiuscole indifferenti): `spesa, 12,50, Esselunga`.
- Il segno dell'importo è ignorato: spesa o guadagno lo decide la categoria.
- Separa i tre campi con le virgole. Decimali: `12.50` oppure `12,50`, per esempio `Spesa, 12,50, pane`.
- Migliaia: in italiano `1.500` e `1.500,75`; in inglese `1,500` e `1,500.75`.
- Le note sono facoltative.

**Esporta da Telegram** legge i messaggi nuovi, mostra cosa verrà salvato (con le categorie sconosciute da
assegnare e i messaggi non validi) e li scrive solo dopo la tua conferma. Ogni messaggio ha un riferimento
univoco, quindi non può essere importato due volte; *Rileggi tutta la chat* recupera quello che manca. Se attivo,
i messaggi vengono segnati con ✅ (salvato) o ❌ (scartato). La chat non viene mai svuotata: è il tuo backup.

### Comandi in chat (con l'app aperta)

`/saldo`, `/budget`, `/previsione`, `/mese`, `/report` (mese precedente), `/aiuto`, anche in inglese
(`/balance`, `/forecast`, `/month`, `/help`). L'app risponde con un messaggio 📒; i messaggi che iniziano con `/` o
📒 vengono ignorati dall'export. Può anche mandare il report mensile il primo del mese, i promemoria di revisione
e gli avvisi del budget (Impostazioni → Telegram).

## Dove sono i dati

Mac: `~/Library/Application Support/Cheapy`. Windows: `%APPDATA%\Cheapy`.
Contiene impostazioni, estratti mensili, revisioni e sessione Telegram, separati dal programma: aggiornare o
reinstallare non li tocca. Solo il tuo utente può leggerli.

- **Estratti**: un file Excel per mese (`EstrattoConto_Novembre2026.xlsx`, o `Statement_November2026.xlsx` in
  inglese) con riepilogo, settimane e grafico. Il foglio *Movimenti* è la fonte di verità: se correggi una riga in
  Excel, l'app legge la modifica. Tieni il file chiuso in Excel mentre l'app salva.
- **Backup**: a ogni avvio (al massimo uno al giorno) l'app salva uno zip di impostazioni ed estratti nella
  sottocartella `backup`, tenendo gli ultimi 14. La sessione Telegram non finisce mai nei backup.
- **Credenziali**: il token del bot sta solo in `settings.json`. Il file di sessione dà accesso al tuo account
  Telegram: non condividerlo. Il codice QR di accesso viene disegnato dall'app, senza servizi esterni.

## Privacy e sicurezza

I tuoi dati restano sul tuo computer. Qualcosa esce solo in questi casi:

- **Telegram**, se lo colleghi: l'app legge e segna i messaggi della chat delle spese, e ci scrive i suoi, con il
  tuo account. Il comando rapido manda le spese attraverso il tuo bot.
- **Aggiornamenti**: l'app chiede a GitHub se c'è una versione nuova e la scarica dalle release di questo repository.
- **Segnalazioni di problemi** (Impostazioni → Generale), solo quando ne invii una: il testo che scrivi, e se vuoi
  versione e sistema, parte dal tuo account Telegram verso il bot delle segnalazioni e diventa una issue
  di un repository **privato** che legge solo lo sviluppatore. Non contiene mai importi o movimenti, a meno che non li scrivi tu.

Le release sono compilate da GitHub Actions a partire dal codice del tag; l'installer controlla lo SHA-256 di ogni file.
Dettagli, e come far cancellare una segnalazione: [Privacy](PRIVACY.it.md).
Le poche regole per tenere al sicuro il tuo account Telegram e i tuoi dati: [Sicurezza e buon uso](docs/sicurezza.md).

## Lingua

Si sceglie nella configurazione iniziale o in Impostazioni → Generale. Vale per l'app, i messaggi in chat, i nuovi
file Excel e le categorie proposte all'inizio. I file già esistenti mantengono il nome e vengono letti in entrambe
le lingue; i comandi in chat funzionano in tutte e due.

## Sviluppo

Le istruzioni per lo sviluppo (in inglese) sono nel [README inglese](README.md#development).

## Licenza

Copyright © 2026 gli autori di Cheapy. Cheapy è software libero: puoi ridistribuirlo e/o modificarlo secondo i
termini della [GNU General Public License v3.0](LICENSE). È distribuito nella speranza che sia utile, ma **senza
alcuna garanzia**; i dettagli sono nella licenza.

L'icona dell'app (`docs/assets/logo.svg`) non rientra nella GPL: è l'emoji "T-rex" di [OpenMoji](https://openmoji.org),
con un occhio aggiunto, distribuita con licenza [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

**Non è consulenza finanziaria.** La previsione, i budget e ogni cifra dell'app sono stime calcolate dai movimenti
che registri. Non sono consulenza finanziaria, fiscale o di investimento: prima di decidere controlla il saldo
reale con la tua banca.
