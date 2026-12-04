// Turns raw Kubernetes/Go error text into a short title, a hint and an optional quick action.
// Pure (no framework imports) so it can be unit-tested; the texts are Italian i18n keys.

export type Action = 'retry' | 'rbac'
export type Explained = { title: string; hint: string; action?: Action }

const RULES: [RegExp, Explained][] = [
  [/exceeded quota/i, { title: 'Quota del namespace superata', hint: 'Libera risorse o chiedi di alzare la ResourceQuota del namespace.' }],
  [/admission webhook|denied the request/i, { title: 'Rifiutato da una policy del cluster', hint: 'Un admission webhook ha bloccato la richiesta: il messaggio indica la regola violata.' }],
  [/x509|certificate (has expired|is not valid|signed by unknown)/i, { title: 'Certificato non attendibile', hint: 'La CA del cluster non corrisponde o è scaduta: aggiorna certificate-authority nel kubeconfig.', action: 'retry' }],
  [/unauthorized|must be logged in|token (has )?expired|getting credentials|exec plugin/i, { title: 'Credenziali non valide o scadute', hint: 'Rifai il login (per esempio aws sso login, az login, gcloud auth login) o aggiorna il token nel kubeconfig, poi riconnetti.', action: 'retry' }],
  [/forbidden|cannot (list|get|create|update|patch|delete|watch)/i, { title: 'Permesso negato', hint: 'Il tuo utente non può farlo in questo namespace. Controlla cosa ti è consentito in Permessi (RBAC).', action: 'rbac' }],
  [/connection refused|no route to host|i\/o timeout|dial tcp|deadline exceeded|no such host|network is unreachable/i, { title: 'Cluster non raggiungibile', hint: 'Controlla VPN e rete, e che l\'indirizzo del server nel kubeconfig sia giusto. Se è un cluster locale (kind, minikube) verifica che sia avviato.', action: 'retry' }],
  [/executable file not found|oci runtime exec failed|not found in \$path/i, { title: 'Nessuna shell nel container', hint: 'L\'immagine non contiene una shell (distroless): usa il pulsante Debug per aprire un container effimero.' }],
  [/errimagepull|imagepullbackoff|pull access denied|manifest unknown/i, { title: 'Immagine non scaricabile', hint: 'Controlla nome e tag dell\'immagine e gli imagePullSecrets del pod.' }],
  [/helm.*(non è installato|not found)/i, { title: 'Helm non installato', hint: 'Installa Helm (helm.sh) e riavvia PodPilot: per rollback, install e upgrade serve nel PATH.' }],
  [/no matches for kind|could not find the requested resource|the server doesn't have a resource type/i, { title: 'Tipo di risorsa non disponibile', hint: 'Il CRD non è installato in questo cluster.' }],
  [/object has been modified|conflict/i, { title: 'Modifica in conflitto', hint: 'L\'oggetto è cambiato nel frattempo: ricarica e riapplica la modifica.' }],
  [/already exists/i, { title: 'Esiste già', hint: 'Una risorsa con questo nome c\'è già: scegli un altro nome o modificala.' }],
  [/not found|notfound/i, { title: 'Risorsa non trovata', hint: 'Potrebbe essere già stata eliminata: aggiorna l\'elenco.' }],
  [/unable to upgrade connection|upgrade request required/i, { title: 'Connessione interattiva rifiutata', hint: 'Un proxy o il cluster non permette exec/port-forward (SPDY/WebSocket).' }],
  [/invalid configuration|no configuration has been provided|kubeconfig non valido/i, { title: 'Kubeconfig non valido', hint: 'Controlla il file in Impostazioni → Kubeconfig o con kubectl config view.' }],
  [/is invalid|unknown field|invalid value|yaml:|cannot unmarshal/i, { title: 'YAML non valido', hint: 'Controlla indentazione e nomi dei campi; il diff mostra cosa cambierebbe.' }],
  [/connection reset|\beof\b|broken pipe/i, { title: 'Connessione interrotta', hint: 'La connessione col cluster è caduta: riprova.', action: 'retry' }],
]

export function explain(msg: string): Explained | null {
  for (const [re, e] of RULES) if (re.test(msg)) return e
  return null
}
