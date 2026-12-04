<p align="center"><img src="docs/logo.png" alt="PodPilot" width="360"></p>

<p align="center"><b>Un client desktop veloce e leggero per gestire uno o più cluster Kubernetes.</b></p>

PodPilot è un'alternativa a Freelens/Lens scritta in **Go** con un'interfaccia **Svelte**, impacchettata con [Wails](https://wails.io): un unico binario nativo che usa la webview di sistema, senza Electron. Parla con il cluster tramite `client-go`, il client ufficiale di Kubernetes.

## Funzionalità

**Navigazione e risorse**
- Tutti i cluster del tuo kubeconfig (`KUBECONFIG`, `~/.kube/config`) e altri file aggiunti dall'app, con cambio rapido.
- Scoperta automatica di **ogni risorsa** del cluster, CRD compresi: nessun elenco di tipi da mantenere.
- Tabelle **live** (watch) con le stesse colonne di `kubectl get`, ordinamento, filtro e scorrimento virtuale per liste molto lunghe.
- Colonne **CPU e Memoria** per pod e nodi, se nel cluster c'è metrics-server.
- Righe in errore evidenziate (CrashLoopBackOff, ImagePullBackOff, OOMKilled…).
- Palette comandi (`Ctrl+K`) per saltare a cluster, risorse e namespace.

**Dettaglio di una risorsa**
- **Overview**: metadati, container, condizioni, repliche, dati di ConfigMap e Secret (i valori dei Secret restano nascosti finché non li mostri). Gli owner sono cliccabili.
- **Pod** di un workload o servizio, con stato in tempo reale.
- **YAML** con editor (CodeMirror), salvataggio con `Ctrl+S`: prima di scrivere mostra il **diff rispetto al cluster** (dry-run lato server) e chiede conferma.
- **Revisioni** dei Deployment, con ripristino (rollback) di una revisione precedente.
- **Logs**: streaming con follow (si riconnette da solo se la connessione cade o il container riparte), pausa senza perdere righe, scroll automatico che si ferma mentre leggi righe più vecchie, filtro, timestamp, container precedente, salvataggio su file e **log unificati di tutti i pod** di un Deployment/StatefulSet/DaemonSet (stile stern, un colore per pod; i pod creati dopo vengono aggiunti allo stream).
- **Shell** interattiva nel container (xterm.js), `Ctrl+C` copia se c'è una selezione, `Ctrl+Shift+C/V` copia/incolla, segue il tema.
- **Eventi** dell'oggetto.

**Azioni**
- Scala, riavvio del rollout, elimina (con conferma), cordon/uncordon e **drain** dei nodi (rispetta i PodDisruptionBudget).
- **Selezione multipla** con eliminazione o riavvio in blocco.
- **Port-forward** su pod e servizi, con pagina di gestione.
- **Apply YAML** (server-side apply, anche multi-documento).
- Esportazione della tabella in **CSV**.

**Metriche**: campionamento ogni 15 s (ultima ora) di CPU/RAM per nodi e pod da metrics-server, con grafici nella dashboard (sparkline dei nodi, top pod) e nella scheda *Metriche* di nodi e pod.

**Filtri avanzati**: testo libero, `colonna:a|b`, `=`, `!=`, `>`, `<`, `>=`, `<=` (numeri e durate come `3d4h`), `ns:`, `name:`, `label:k=v` o `app=web`, `is:problem`, `/regex/`, negazione `-`, virgolette. Filtri salvabili.

**Mappa**: grafo dei collegamenti per namespace (Ingress → Service → Pod ← workload, Pod → ConfigMap/Secret/PVC/Nodo, Service ExternalName tra namespace), con evidenziazione del percorso al passaggio del mouse.

**Flotta**: stato di tutti i contesti del kubeconfig in una sola vista (versione, nodi, pod, errori). Attenzione: contatta tutti i cluster, plugin di autenticazione exec compresi, a ogni apertura/aggiornamento.

**Preferenze** (`Ctrl+,`): lingua (italiano/inglese), tema (scuro/chiaro/sistema), colore d'accento, densità, dimensione font, vista iniziale. I nomi delle colonne e i messaggi d'errore restituiti dal server restano in lingua originale.

**Helm**: release installate per namespace, con valori, manifest, note e storico. Rollback e disinstallazione richiedono il comando `helm` nel PATH (non ancora provati su un cluster vero). Install/upgrade non sono previsti.

**Dashboard del cluster**: nodi, stato dei pod, uso di CPU/RAM, warning recenti.

## Requisiti

- Go ≥ 1.26, Node.js ≥ 22 con npm
- [Wails v2](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Linux: `sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev pkg-config build-essential`

> Su distribuzioni recenti WebKitGTK è alla versione 4.1: serve il tag `webkit2_41`.
> `wails doctor` può segnalare `libwebkit` come mancante: è un falso allarme, controlla la versione 4.0.

## Uso

```bash
wails dev   -tags webkit2_41      # sviluppo con hot reload
wails build -tags webkit2_41      # binario in build/bin/podpilot
```

| Scorciatoia | Azione |
|---|---|
| `Ctrl+K` | Palette comandi |
| `/` | Filtra la tabella |
| `Esc` | Chiude il pannello di dettaglio |
| `Ctrl+S` | Salva nell'editor YAML |

La configurazione dell'app (kubeconfig aggiunti) è in `~/.config/podpilot/config.json`. PodPilot **non** modifica mai i tuoi kubeconfig.

## Struttura

```
app.go        stato, client per cluster, kubeconfig
resources.go  discovery, tabelle live, YAML, azioni, drain, diff
rollout.go    cronologia revisioni e rollback dei Deployment
helm.go       release Helm (lettura dai Secret)
stream.go     log, shell (exec), port-forward
overview.go   dashboard del cluster
config.go     kubeconfig aggiuntivi, salvataggio file
frontend/     interfaccia Svelte 5 (src/lib/*.svelte)
app_test.go   test end-to-end su un cluster reale
```

## Strumenti di analisi e debug

- **Debug container effimero** (scheda Shell → *Debug*): apre una shell anche nei pod senza `sh` (distroless), condividendo i processi del container scelto.
- **Log e shell dei workload**: i CronJob mostrano i log dei loro ultimi Job; la shell dei Deployment/StatefulSet/DaemonSet/Job chiede su quale pod aprirsi.
- **Eventi** del cluster aggiornati ogni 4 s (filtro per gravità e testo), **Storage** (uso reale dei PVC dal kubelet), **Risorse inutilizzate** (ConfigMap/Secret/PVC non referenziati, workload a 0 repliche, con eliminazione) e **Permessi (RBAC)**: cosa puoi fare tu e verifica di un ServiceAccount o utente (`can-i`).
- **Ricerca in tutti i cluster** (vista Flotta) e **confronto** di un oggetto tra due cluster (diff senza status e metadati di sistema).
- **Allarmi**: ogni 20 s controlla pod in errore e nodi NotReady del cluster connesso; campanella nella barra, notifica desktop (Linux `notify-send`, macOS) disattivabile.
- **Helm install/upgrade** da chart locale, repository o `oci://`, con values modificabili (richiede `helm` nel PATH).
- **Preferiti** (stella nel dettaglio, anche nella palette), **recenti** e **Nuova finestra** (un secondo processo, per usare due cluster affiancati).
- **Aggiornamenti**: controllo manuale (o all'avvio, se attivato) delle release su GitHub.

## Download

Ogni tag `vX.Y.Z` pubblica su GitHub Releases i soli binari (Linux e Windows), compilati dal workflow `.github/workflows/release.yml`. Su Linux servono GTK3 e WebKitGTK 4.1.

## Finestra, icona e impostazioni

- Barra del titolo **disegnata dall'app** (tema, accento e pulsanti riduci/ingrandisci/chiudi coerenti con l'interfaccia); si trascina dalla barra e il doppio clic ingrandisce.
- Impostazioni (icona nella barra, `Ctrl+,`) in una pagina a sezioni: Aspetto, Generale, Kubeconfig (file aggiunti e cluster nascosti) e Informazioni (versione, autore, repository, versioni di Go e client-go).
- Su Linux, per avere l'icona nel lanciatore: `./build/linux/install.sh` (copia binario, icona e voce `.desktop` in `~/.local`). La versione si imposta in build: `wails build -tags webkit2_41 -ldflags "-X main.version=1.0.0"`.

## Test

Il test end-to-end esercita il backend su un cluster vero (apply, tabella live, YAML, diff di anteprima, scale, restart, revisioni e rollback, Helm, eventi, log singoli e unificati, exec, port-forward, overview, cordon, drain, metriche). Con [kind](https://kind.sigs.k8s.io):

```bash
kind create cluster --name podpilot-test --kubeconfig /tmp/pp-kubeconfig
PODPILOT_E2E=/tmp/pp-kubeconfig go test -tags webkit2_41 -run E2E -v ./...
# opzionale, per verificare anche le colonne CPU/Memoria:
# PODPILOT_METRICS_YAML=<manifest di metrics-server con --kubelet-insecure-tls>
```

Senza `PODPILOT_E2E` il test viene saltato. La logica del frontend (filtri, layout della mappa, traduzioni) ha test unitari: `cd frontend && npm test`.

## Design

Interfaccia scura e sobria pensata come uno strumento di lavoro: grafite neutra, un solo accento (il blu del logo), stati con colori smorzati e un piccolo marcatore quadrato, linee sottili al posto di ombre e card, tipografia IBM Plex Sans / Plex Mono con cifre tabulari.

## Limiti noti

- Si lavora su un cluster alla volta; la Flotta è solo una panoramica.
- Il debug container richiede un'immagine scaricabile dal cluster (di default `busybox:1.36`) e Kubernetes ≥ 1.25.
- Le notifiche desktop non sono disponibili su Windows (restano campanella e avviso nell'app).
- Windows: il binario è compilato dal workflow ma non è stato provato. macOS non è fornito.
- Helm: niente install/upgrade; si leggono solo le release salvate nei Secret, non nei ConfigMap.
- L'autenticazione usa quella del kubeconfig (exec plugin inclusi).
- Provato su Linux; macOS e Windows non sono stati verificati.
