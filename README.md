<p align="center"><img src="docs/logo.png" alt="PodPilot" width="300"></p>

<h3 align="center">Il posto di pilotaggio per i tuoi cluster Kubernetes.</h3>

<p align="center">
  Client desktop nativo, veloce e leggero: uno o più cluster, log e shell in tempo reale,<br>
  diagnosi dei problemi, cronologia con annulla e protezioni per i cluster di produzione.
</p>

<p align="center">
  <a href="https://github.com/3f3st0228k/podpilot/releases/latest"><img alt="Versione 0.2.0" src="https://img.shields.io/badge/release-0.2.0-35d0e8?style=flat-square"></a>
  <a href="LICENSE"><img alt="Licenza Apache 2.0 con Commons Clause" src="https://img.shields.io/badge/licenza-Apache%202.0%20%2B%20Commons%20Clause-8aa0b3?style=flat-square"></a>
  <img alt="Piattaforme" src="https://img.shields.io/badge/Linux%20%C2%B7%20Windows-0b1119?style=flat-square">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00add8?style=flat-square&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-5-ff3e00?style=flat-square&logo=svelte&logoColor=white">
  <img alt="Wails" src="https://img.shields.io/badge/Wails-v2-e25cc0?style=flat-square">
</p>

<p align="center"><img src="docs/overview.png" alt="Panoramica di un cluster in PodPilot" width="900"></p>
<p align="center"><sub>Le schermate di questo file usano dati di esempio.</sub></p>

---

## Indice

[Scaricare e installare](#scaricare-e-installare) · [Funzionalità](#funzionalità) · [Compilare dai sorgenti](#compilare-dai-sorgenti) · [Scorciatoie](#scorciatoie) · [Licenza](#licenza) · [Test](#test) · [Struttura](#struttura-del-repository) · [Limiti noti](#limiti-noti)

## Scaricare e installare

Vai alla pagina delle [**Releases**](https://github.com/3f3st0228k/podpilot/releases/latest) e scegli il file per il tuo sistema (`X.Y.Z` è la versione):

| Sistema | File | Come si usa |
|---|---|---|
| **Linux** (Debian, Ubuntu e derivate) | `podpilot-X.Y.Z-linux-amd64.deb` | installatore con icona e voce nel menu |
| **Linux** (altre distribuzioni) | `podpilot-X.Y.Z-linux-amd64` | binario singolo, nessuna installazione |
| **Windows 10/11** | `podpilot-X.Y.Z-windows-amd64-setup.exe` | installatore guidato |
| **Windows** (portatile) | `podpilot-X.Y.Z-windows-amd64.exe` | binario singolo |

**Linux, pacchetto `.deb`**

```bash
sudo apt install ./podpilot-X.Y.Z-linux-amd64.deb
```

Le librerie necessarie (GTK 3 e WebKitGTK 4.1) vengono installate da `apt`. Poi cerca *PodPilot* nel menu delle applicazioni oppure lancia `podpilot`.

**Linux, binario singolo**

```bash
sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0     # una volta sola
chmod +x podpilot-X.Y.Z-linux-amd64
./podpilot-X.Y.Z-linux-amd64
```

Per avere icona e voce nel lanciatore anche con il binario, usa lo script incluso nel repository: `./build/linux/install.sh` (copia tutto in `~/.local`, senza `sudo`).

**Windows**

Esegui `…-setup.exe` e segui la procedura. Se compare *"Windows ha protetto il PC"* scegli **Ulteriori informazioni → Esegui comunque**: succede con ogni programma privo di firma digitale (vedi la nota più sotto). WebView2 è già presente in Windows 11 e viene incluso nell'installatore per Windows 10.

**Verificare il download**

Ogni release contiene `SHA256SUMS.txt`:

```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

<details>
<summary><b>Windows e l'avviso «fonte non attendibile»</b></summary>

SmartScreen avvisa per ogni programma senza firma digitale. L'unico modo per toglierlo è firmare il binario con un certificato di code signing a pagamento: un certificato EV elimina l'avviso subito, uno standard dopo che il programma ha accumulato reputazione. Il workflow di release firma da solo l'eseguibile e l'installatore se nel repository sono presenti i secret `WINDOWS_CERT_PFX_BASE64` (il file `.pfx` in base64) e `WINDOWS_CERT_PASSWORD`. Senza firma l'app funziona allo stesso modo, resta solo l'avviso.
</details>

**Primo avvio.** PodPilot legge i cluster da `KUBECONFIG` e da `~/.kube/config` (su Windows `%USERPROFILE%\.kube\config`); altri file si aggiungono da *Impostazioni → Kubeconfig*. I tuoi kubeconfig non vengono mai modificati. Le impostazioni dell'app sono in `~/.config/podpilot/` (su Windows `%AppData%\podpilot\`).

## Funzionalità

### Lavorare sui cluster

- **Tutti i cluster in un posto**: contesti dal kubeconfig, cambio rapido, possibilità di nascondere quelli che non servono e **nuova finestra** per usarne due affiancati.
- **Ogni risorsa, CRD compresi**: PodPilot scopre i tipi disponibili nel cluster, senza elenchi da mantenere.
- **Tabelle in tempo reale** con le colonne di `kubectl get`, ordinamento, scorrimento virtuale per liste molto lunghe, CPU e memoria per pod e nodi (con metrics-server) ed evidenza delle righe in errore.
- **Pod e container**: un quadratino colorato per ogni container (init, normali, di debug), il nodo sempre visibile e nel dettaglio stato, ultimo errore, risorse e porte.
- **Dettaglio di un oggetto**: panoramica con proprietari cliccabili, **editor YAML** che prima di salvare mostra il **diff rispetto al cluster** (dry-run lato server), revisioni dei Deployment con **rollback**, eventi.
- **Azioni**: scala, riavvia il rollout, elimina, cordon/uncordon, **drain** dei nodi (rispetta i PodDisruptionBudget), selezione multipla per azioni in blocco, **Apply YAML** (anche più documenti), esportazione CSV.
- **Preferiti, recenti e palette comandi** (`Ctrl+K`) per saltare a cluster, risorse, namespace e viste.

### Log, shell e terminale

- **Log in streaming** con riconnessione automatica, pausa senza perdere righe, scroll che si ferma mentre leggi, filtro, timestamp, container precedente e salvataggio su file. Per Deployment, StatefulSet e DaemonSet i **log unificati di tutti i pod**, un colore per pod, con i pod nuovi aggiunti allo stream.
- **Shell nei container** (xterm.js) con copia e incolla, e **debug container effimero** per entrare anche nei pod senza shell (distroless).
- **Terminale integrato** con schede: una shell vera del tuo computer, a scelta tra quelle disponibili (su Linux le shell di `/etc/shells`; su Windows PowerShell, cmd, Git Bash e le distribuzioni WSL). `KUBECONFIG` punta a una copia temporanea del solo cluster connesso, così `kubectl` e `helm` usano subito quello giusto.
- **Port-forward** su pod e servizi. Quelli salvati con *Mantieni sempre attivo* **si riaprono da soli** se cadono o al riavvio dell'app.

### Capire cosa non va

<p align="center"><img src="docs/diagnosis.png" alt="Scheda Diagnosi di un pod in crash" width="860"></p>

- **«Perché non parte?»**: la scheda *Diagnosi* di pod e carichi riconosce immagini non scaricabili, ConfigMap o Secret mancanti, OOM, probe fallite, problemi di scheduling e di PVC, e propone l'azione da fare, con gli ultimi log prima del crash.
- **Errori spiegati**: per gli errori comuni (cluster non raggiungibile, credenziali scadute, permessi, quota, certificato…) compaiono un suggerimento e, dove serve, un pulsante di rimedio. Le notifiche scompaiono da sole e si chiudono con la ✕.
- **Overview del cluster**: pannello a spie (nodi, pod, warning) che si accendono quando qualcosa richiede attenzione, uso reale di CPU e RAM per nodo con libero e allocabile, warning recenti e pod più pesanti.
- **Filtri avanzati** ovunque, Overview compresa: testo libero, `status:Running|Pending`, `=`, `!=`, `>`, `<` (anche su durate come `3d4h`), `ns:`, `name:`, `label:app=web`, `is:problem`, `/regex/`, negazione con `-`. I filtri si salvano.
- **Metriche** di nodi e pod campionate ogni 15 s sull'ultima ora, con grafici.
- **Mappa dei collegamenti** per namespace: Ingress → Service → Pod ← workload (con HPA e controller di operatori), e da Pod a ConfigMap, Secret, PVC → PV, ServiceAccount, NetworkPolicy e nodo. Ogni elemento mostra stato e dettagli; i **problemi** sono segnalati (servizio senza pod o senza pod pronti, ConfigMap/Secret/PVC/servizio referenziati ma inesistenti, repliche mancanti, riavvii, nodo in cordon) e si possono isolare con *Solo problemi*. Pannello laterale con le dipendenze cliccabili, filtri per tipo, ricerca, evidenziazione del percorso e gruppi di pod comprimibili.
- **Eventi**, **Storage** (uso reale dei PVC), **Risorse inutilizzate** (ConfigMap, Secret, PVC non referenziati, workload a zero repliche) e **Permessi (RBAC)** con verifica `can-i` per utenti e ServiceAccount.
- **Flotta**: stato di tutti i cluster in una vista, ricerca in tutti i cluster e **confronto** di un oggetto tra due cluster.
- **Allarmi** su pod in errore e nodi NotReady, con campanella e notifica desktop.

### Lavorare in sicurezza

- **Protezione per cluster**: *Conferma* richiede di scrivere il nome del cluster prima di ogni azione distruttiva; *Sola lettura* blocca ogni scrittura. Una fascia colorata sotto la barra del titolo ti ricorda dove sei.
- **Cronologia e annulla**: ogni modifica fatta da PodPilot (YAML, eliminazione, scala, cordon, restart) viene registrata con lo stato precedente; si vede il diff e si può annullare.
- **Sicurezza**: audit dei carichi (container privilegiati, root, `hostPath`, segreti in chiaro nelle variabili, tag mutabili, limiti mancanti) e scansione di un'immagine con [trivy](https://trivy.dev), se installato.
- **Dimensionamento**: richieste confrontate con il picco osservato, suggerimento con il 20% di margine e quota sprecata.

<p align="center"><img src="docs/security.png" alt="Audit di sicurezza dei carichi" width="860"></p>

### GitOps e Helm

- **GitOps**: Application di Argo CD e risorse Flux con stato, salute, revisione e messaggio; azioni di refresh/sync, riconciliazione, sospensione e ripresa.
- **Helm**: release per namespace con valori, manifest, note e storico; installazione e upgrade da chart locale, repository o `oci://`; rollback e disinstallazione. Richiede il comando `helm` nel `PATH`.

<p align="center"><img src="docs/gitops.png" alt="Vista GitOps con Argo CD e Flux" width="860"></p>

### Su misura

- **Viste salvate e link `podpilot://`**: salva dove sei (cluster, pagina, namespace, filtro) e condividi un link che riapre la stessa vista. Su Linux il link si apre anche dal sistema.
- **Viste personalizzate**: una tabella tua per qualsiasi risorsa, con le colonne che scegli indicando il percorso del campo (ad esempio `status.sync.status`).
- **Backup**: esporta e importa in un file preferenze, preferiti, viste, protezioni, port-forward salvati e cluster nascosti. Kubeconfig e credenziali non sono inclusi.
- **Aspetto**: tema scuro, chiaro o di sistema, colore d'accento, densità e dimensione del testo, italiano o inglese, barra del titolo disegnata dall'app.
- **Aggiornamenti**: controllo manuale delle release, o all'avvio se lo attivi.

## Compilare dai sorgenti

Servono Go ≥ 1.26, Node.js ≥ 22 e [Wails v2](https://wails.io/docs/gettingstarted/installation) (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`). Su Linux anche:

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev pkg-config build-essential
```

```bash
wails dev   -tags webkit2_41      # sviluppo con hot reload
wails build -tags webkit2_41      # binario in build/bin/podpilot
wails build -tags webkit2_41 -ldflags "-X podpilot/internal/app.version=1.0.0"   # con una versione
./build/linux/deb.sh 1.0.0        # pacchetto .deb in dist/
```

> WebKitGTK 4.1 è la versione delle distribuzioni recenti, per questo serve il tag `webkit2_41`. `wails doctor` può segnalare `libwebkit` come mancante: è un falso allarme.

## Scorciatoie

| Tasto | Azione |
|---|---|
| `Ctrl+K` | palette comandi (accetta anche un link `podpilot://`) |
| `/` | filtra la tabella |
| `Esc` | chiude il pannello di dettaglio |
| `Ctrl+S` | salva nell'editor YAML |
| `Ctrl+,` | impostazioni |
| ``Ctrl+` `` | terminale integrato |

## Test

Il test end-to-end esercita il backend su un cluster vero: apply, tabelle live, YAML e diff, scale, restart, rollback, Helm, log singoli e unificati, exec, port-forward, cordon e drain, metriche, diagnosi, cronologia con annulla, sola lettura, GitOps (con un CRD Argo di prova), dimensionamento, audit e port-forward salvati. Con [kind](https://kind.sigs.k8s.io):

```bash
kind create cluster --name podpilot-test --kubeconfig /tmp/pp-kubeconfig
PODPILOT_E2E=/tmp/pp-kubeconfig go test -tags webkit2_41 -run E2E -v ./...
# opzionale, per le colonne CPU/Memoria:
# PODPILOT_METRICS_YAML=<manifest di metrics-server con --kubelet-insecure-tls>
```

Senza `PODPILOT_E2E` il test viene saltato. Il frontend (filtri, mappa, traduzioni, errori) ha test unitari: `cd frontend && npm test`.

## Struttura del repository

```
main.go                 avvio Wails (finestra, asset incorporati)
internal/app/           backend Go: tutta l'API esposta al frontend
frontend/               interfaccia Svelte 5
  src/lib/core/           store, preferenze, traduzioni, errori, filtri
  src/lib/shell/          barra del titolo, barra laterale, palette, impostazioni
  src/lib/views/          pagine (panoramica, flotta, mappa, GitOps, sicurezza…)
  src/lib/resource/       tabelle, dettaglio, log, terminali, dialoghi
  src/lib/ui/             grafici, icone, logo
  tests/                  test unitari
build/                  icone, installer Windows (NSIS), script .deb e .desktop
docs/                   immagini di questo file
.github/workflows/      verifiche e release
```

## Limiti noti

- Si lavora su un cluster alla volta; la Flotta è una panoramica.
- Il debug container richiede Kubernetes ≥ 1.25 e un'immagine scaricabile dal cluster (di default `busybox:1.36`).
- Le notifiche desktop non sono disponibili su Windows (restano campanella e avvisi nell'app). I link `podpilot://` dal sistema funzionano solo su Linux.
- Helm legge le release salvate nei Secret, non nei ConfigMap.
- La scansione delle immagini richiede `trivy`; export e import del backup non sono ancora stati provati su un'installazione reale.
- Provato su Linux. Il binario Windows è compilato dal workflow ma non è stato verificato; macOS non è fornito.

## Licenza

PodPilot è rilasciato con la licenza [Apache 2.0](LICENSE) con la **Commons Clause**.

- **Puoi** usarlo liberamente, anche per lavoro (DevOps, aziende, consulenti che lo usano come strumento), leggerlo, modificarlo e ridistribuirlo gratuitamente.
- **Devi** mantenere la licenza, l'avviso di copyright e il file [NOTICE](NOTICE) in ogni copia o versione modificata, indicando le modifiche che fai.
- **Non puoi** venderlo: né rivenderlo, né offrirlo a pagamento (anche come servizio ospitato o come servizio di assistenza) quando il valore del prodotto deriva in modo sostanziale da PodPilot.

Non è una licenza "open source" in senso stretto, a causa del divieto di vendita. Per accordi commerciali scrivi all'autore.
