import { i18n } from './i18n.svelte'

export type Copy = [italian: string, english: string]
export const words = (copy: Copy) => copy[i18n.lang === 'it' ? 0 : 1]

export const tour: [Copy, Copy][] = [
  [['Parti dalla Panoramica', 'Start with Overview'], ['Qui trovi il saldo stimato, le spese e le entrate del mese. Usa il selettore del mese per consultare lo storico.', 'See your estimated balance, expenses and income for the month. Use the month selector to browse your history.']],
  [['Registra un movimento', 'Record a transaction'], ['Aggiungi una spesa dalla Panoramica. Se hai collegato Telegram, puoi scriverla nella chat e usare «Esporta da Telegram» per verificare e salvare i movimenti.', 'Add an expense from Overview. If you connected Telegram, you can enter it in chat and use “Export from Telegram” to review and save transactions.']],
  [['Controlla quanto puoi spendere', 'See what you can spend'], ['In Previsione trovi la stima giornaliera fino allo stipendio. In Budget puoi fissare un limite mensile e confrontarlo con le spese.', 'Forecast estimates your daily spending until payday. Set a monthly limit in Budget and compare it with your spending.']],
  [['Fai tornare i conti', 'Reconcile your balance'], ['In Revisione inserisci i saldi effettivi. Puoi sommare contanti, conto corrente e altri saldi senza assegnare un conto a ogni movimento.', 'Enter your actual balances in Review. Add cash, bank accounts and other balances without assigning each transaction to an account.']],
]

// Add an entry for notable stable releases. Routine patches can omit it.
const releaseHighlights: Record<string, [Copy, Copy][]> = {
  '2.0.1': [
    [['Per iniziare', 'Getting started'], ['Il tour iniziale spiega dove registrare movimenti, usare la previsione e verificare il saldo. Puoi rivederlo da Impostazioni → Generali.', 'The first-run tour shows how to record transactions, use the forecast and check your balance. Replay it in Settings → General.']],
    [['Wizard più chiari', 'Clearer setup guides'], ['I wizard di Telegram e iPhone mostrano a che punto sei. Apri «Problemi?» per vedere i rimedi dello step corrente.', 'The Telegram and iPhone guides show your progress. Open “Troubleshooting” for help with the current step.']],
    [['Aggiornamenti', 'Updates'], ['Puoi aggiornare alla serie Cheapy dalle vecchie versioni desktop. Il tema si cambia da Impostazioni → Generali → Aspetto.', 'Older desktop versions can update to Cheapy. Set the theme in Settings → General → Appearance.']],
    [['Sicurezza', 'Security'], ['Le credenziali Telegram si inseriscono solo nell’app desktop. Incolla il token BotFather solo dentro Comandi, sull’iPhone.', 'Enter Telegram credentials only in the desktop app. Paste your BotFather token only in Shortcuts on your iPhone.']],
  ],
}

export function highlightsFor(version: string) {
  return releaseHighlights[version.replace(/-rc\.\d+$/, '')]
}

export const help = {
  welcome: [['Puoi cambiare lingua qui e in Impostazioni → Generali. Telegram e iPhone sono facoltativi.', 'Change the language here or in Settings → General. Telegram and iPhone setup are optional.']],
  balance: [['Usa il saldo effettivo alla data scelta. Se aggiungi più conti, inserisci un importo per ciascuno, anche zero.', 'Use the actual balance on the chosen date. If you add multiple accounts, enter an amount for each, including zero.']],
  salary: [['Se il giorno cambia, seleziona «Varia». Se manca la categoria giusta, aggiungila nel prossimo step.', 'If payday changes, choose “Varies”. Add a missing category in the next step.']],
  categories: [['Mantieni almeno una categoria di spesa e una di entrata. Per un nome già usato, scegli un nome distinto.', 'Keep at least one expense and one income category. Choose a distinct name if a category already exists.']],
  fixed: [['Compila descrizione, importo e giorno per ogni riga. Elimina una riga incompleta o salta lo step se non hai costi fissi.', 'Enter a description, amount and day for each row. Remove incomplete rows or skip if you have no fixed expenses.']],
  budget: [['Lascia il campo vuoto se non vuoi un limite. Se il salvataggio fallisce, controlla il messaggio e riprova dopo aver corretto i dati.', 'Leave the field empty to skip the limit. If saving fails, check the message, correct the inputs and try again.']],
  keys: [['Usa API ID e API hash del portale Telegram, non il token BotFather. L’ID contiene solo cifre. L’hash ha 32 caratteri esadecimali.', 'Use the API ID and hash from the Telegram portal. The ID contains digits and the hash has 32 hexadecimal characters.'], ['Se Telegram non apre il portale, visita my.telegram.org dal browser e accedi con il numero dell’account che vuoi collegare.', 'If the portal does not open, visit my.telegram.org in your browser and sign in with the account you want to connect.']],
  qr: [['Apri Telegram sul telefono e vai su Impostazioni → Dispositivi → Collega dispositivo. Se il QR scade, riprova o usa il numero di telefono.', 'On your phone, open Telegram → Settings → Devices → Link Desktop Device. If the QR expires, retry or use your phone number.']],
  phone: [['Controlla il prefisso internazionale e il numero. Cerca il codice nell’app Telegram già collegata al tuo account.', 'Check the country code and number. Look for the code in the Telegram app already signed into your account.']],
  code: [['Usa il codice più recente. Se è scaduto, torna al numero di telefono e richiedine un altro.', 'Use the most recent code. If it has expired, return to the phone step and request another one.']],
  password: [['Inserisci la password della verifica in due passaggi di Telegram. Se l’hai dimenticata, usa il recupero di Telegram.', 'Enter your Telegram two-step verification password. If you forgot it, use Telegram’s recovery options.']],
  account: [['Controlla il nome utente mostrato. Se è l’account sbagliato, esci e accedi di nuovo con l’account che usi per le spese.', 'Check the username shown. If it is the wrong account, sign out and reconnect with the account you use for expenses.']],
  chat: [['Se non vedi la chat, verifica l’account collegato e ricarica l’elenco. Per il comando iPhone scegli un gruppo o canale dove puoi aggiungere il bot.', 'If the chat is missing, verify your account and reload the chat list. For the iPhone shortcut, choose a group or channel where you can add the bot.'], ['Se la creazione è rimasta in sospeso, usa «Cerca il canale» o selezionalo dall’elenco.', 'If channel creation is pending, use the find-channel button or pick it from the list.']],
  bot: [['Apri @BotFather e usa /newbot. Se hai già un bot, usa /mybots per ritrovare il suo nome utente.', 'Open @BotFather and use /newbot. If you already have a bot, use /mybots to find its username.']],
  add: [['Incolla il nome @…bot dallo step 1. Se il bot non può scrivere, controlla i tuoi permessi nella chat selezionata in Impostazioni → Telegram.', 'Paste the @…bot username from step 1. If it cannot post, check your permissions in the chat selected in Settings → Telegram.']],
  send: [['Se l’invio fallisce, controlla i Messaggi salvati. Se il codice non c’è, usa «Copia codice» e incolla solo quello nei tuoi Messaggi salvati.', 'If sending fails, check Saved Messages. If the code is missing, use “Copy code” and paste it into your own Saved Messages.']],
  download: [['Cerca i Messaggi salvati sullo stesso account Telegram. Se manca il codice, torna allo step che lo genera. Tocca il link Cheapy.shortcut sul tuo iPhone.', 'Open Saved Messages on the same Telegram account. If the code is missing, go back to the step that generates it. Tap the Cheapy.shortcut link on your iPhone.']],
  install: [['Al primo campo incolla il codice più recente. Al secondo incolla tutta la risposta di BotFather per lo stesso bot. Se li hai invertiti, importa di nuovo il comando.', 'Paste the newest setup code into the first field and the full BotFather reply for the same bot into the second. If swapped, import the shortcut again.']],
  test: [['Se Comandi non trova il comando, copia il nome esatto, anche se termina con «2». Se Telegram rifiuta l’invio, controlla token e permessi agli step precedenti.', 'If Shortcuts cannot find it, enter its exact name, including any number suffix. If Telegram rejects the send, check the token and permissions in the previous steps.'], ['Se non arriva nulla, controlla la chat scelta prima di riprovare.', 'If nothing arrives, check the selected chat before retrying.']],
  widget: [['Se il widget apre la copia vecchia, tienilo premuto, scegli «Modifica widget» e seleziona il comando che hai appena provato.', 'If the widget opens the old copy, press and hold it, choose “Edit Widget” and select the shortcut you just tested.']],
} satisfies Record<string, Copy[]>
