package app

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	typedv1 "k8s.io/client-go/kubernetes/typed/core/v1"
)

// Finding is one thing wrong (or worth knowing) about a pod, with the usual fix.
type Finding struct {
	Severity string `json:"severity"` // error | warn | info
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Fix      string `json:"fix"`
}

type DiagResult struct {
	Pod      string    `json:"pod"`
	Status   string    `json:"status"`
	Findings []Finding `json:"findings"`
}

var (
	reCPU   = regexp.MustCompile(`(?i)insufficient (cpu|memory)`)
	reTaint = regexp.MustCompile(`(?i)untolerated taint`)
	reAff   = regexp.MustCompile(`(?i)node affinity|node selector|didn't match`)
	rePVC   = regexp.MustCompile(`(?i)persistentvolumeclaim|unbound`)
)

// Diagnose answers "why does this pod not start / not become ready?" from its status, events, referenced objects and last logs.
func (a *App) Diagnose(ctxName, ns, name string) (*DiagResult, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	p, err := c.cs.CoreV1().Pods(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	d := &DiagResult{Pod: name, Status: podStatus(p), Findings: []Finding{}}
	add := func(sev, title, detail, fix string) {
		d.Findings = append(d.Findings, Finding{sev, title, detail, fix})
	}

	evs, _ := c.cs.CoreV1().Events(ns).List(ctx, metav1.ListOptions{FieldSelector: "involvedObject.name=" + name + ",involvedObject.kind=Pod"})
	var warnings []corev1.Event
	if evs != nil {
		for _, e := range evs.Items {
			if e.Type == "Warning" {
				warnings = append(warnings, e)
			}
		}
		sort.Slice(warnings, func(i, j int) bool { return warnings[i].LastTimestamp.After(warnings[j].LastTimestamp.Time) })
	}
	used := map[string]bool{} // event reasons already explained below
	msgOf := func(reasons ...string) string {
		for _, e := range warnings {
			for _, r := range reasons {
				if e.Reason == r {
					used[r] = true
					return e.Message
				}
			}
		}
		return ""
	}

	if p.DeletionTimestamp != nil && time.Since(p.DeletionTimestamp.Time) > 2*time.Minute {
		add("warn", "Eliminazione bloccata", "Il pod è in Terminating da "+time.Since(p.DeletionTimestamp.Time).Round(time.Second).String()+".",
			"Controlla finalizers e il nodo ("+p.Spec.NodeName+"): se il nodo è giù, elimina il pod con --force.")
	}

	if p.Spec.NodeName == "" && p.Status.Phase == corev1.PodPending {
		m := msgOf("FailedScheduling")
		switch {
		case m == "":
			add("warn", "Non ancora assegnato a un nodo", "Lo scheduler non ha ancora scritto nessun evento.", "Attendi qualche secondo; se resta così controlla che lo scheduler sia in esecuzione.")
		case reCPU.MatchString(m):
			add("error", "Risorse insufficienti sui nodi", m, "Riduci le richieste (requests) del pod, libera risorse o aggiungi nodi.")
		case reTaint.MatchString(m):
			add("error", "Nessun nodo tollera il pod", m, "Aggiungi una toleration al pod o rimuovi il taint dal nodo.")
		case reAff.MatchString(m):
			add("error", "Nessun nodo soddisfa selector/affinity", m, "Controlla nodeSelector e affinity del pod rispetto alle label dei nodi.")
		case rePVC.MatchString(m):
			add("error", "Volume non pronto", m, "Verifica che il PVC esista e sia Bound (StorageClass e provisioner).")
		default:
			add("error", "Non schedulabile", m, "Leggi il messaggio dello scheduler per il vincolo non soddisfatto.")
		}
	}

	// referenced objects that do not exist
	for _, v := range p.Spec.Volumes {
		switch {
		case v.PersistentVolumeClaim != nil:
			pvc, err := c.cs.CoreV1().PersistentVolumeClaims(ns).Get(ctx, v.PersistentVolumeClaim.ClaimName, metav1.GetOptions{})
			if apierrors.IsNotFound(err) {
				add("error", "PVC «"+v.PersistentVolumeClaim.ClaimName+"» inesistente", "Il pod monta un volume che non c'è.", "Crea il PVC o correggi il nome nel pod.")
			} else if err == nil && pvc.Status.Phase != corev1.ClaimBound {
				add("error", "PVC «"+pvc.Name+"» non è Bound", "Stato: "+string(pvc.Status.Phase)+".", "Controlla StorageClass, capacità richiesta e che il provisioner funzioni.")
			}
		case v.ConfigMap != nil && (v.ConfigMap.Optional == nil || !*v.ConfigMap.Optional):
			if _, err := c.cs.CoreV1().ConfigMaps(ns).Get(ctx, v.ConfigMap.Name, metav1.GetOptions{}); apierrors.IsNotFound(err) {
				add("error", "ConfigMap «"+v.ConfigMap.Name+"» mancante", "È montato come volume e non esiste in "+ns+".", "Crea il ConfigMap o segnalo come optional.")
			}
		case v.Secret != nil && (v.Secret.Optional == nil || !*v.Secret.Optional):
			if _, err := c.cs.CoreV1().Secrets(ns).Get(ctx, v.Secret.SecretName, metav1.GetOptions{}); apierrors.IsNotFound(err) {
				add("error", "Secret «"+v.Secret.SecretName+"» mancante", "È montato come volume e non esiste in "+ns+".", "Crea il Secret (per esempio con i certificati o le credenziali attese).")
			}
		}
	}
	for _, ct := range p.Spec.Containers {
		for _, e := range ct.EnvFrom {
			if r := e.ConfigMapRef; r != nil && (r.Optional == nil || !*r.Optional) {
				if _, err := c.cs.CoreV1().ConfigMaps(ns).Get(ctx, r.Name, metav1.GetOptions{}); apierrors.IsNotFound(err) {
					add("error", "ConfigMap «"+r.Name+"» mancante", "Usato da envFrom nel container "+ct.Name+".", "Crea il ConfigMap o segnalo come optional.")
				}
			}
			if r := e.SecretRef; r != nil && (r.Optional == nil || !*r.Optional) {
				if _, err := c.cs.CoreV1().Secrets(ns).Get(ctx, r.Name, metav1.GetOptions{}); apierrors.IsNotFound(err) {
					add("error", "Secret «"+r.Name+"» mancante", "Usato da envFrom nel container "+ct.Name+".", "Crea il Secret o segnalo come optional.")
				}
			}
		}
		for _, e := range ct.Env {
			if f := e.ValueFrom; f != nil && f.SecretKeyRef != nil && (f.SecretKeyRef.Optional == nil || !*f.SecretKeyRef.Optional) {
				if _, err := c.cs.CoreV1().Secrets(ns).Get(ctx, f.SecretKeyRef.Name, metav1.GetOptions{}); apierrors.IsNotFound(err) {
					add("error", "Secret «"+f.SecretKeyRef.Name+"» mancante", "Variabile "+e.Name+" del container "+ct.Name+".", "Crea il Secret o correggi il riferimento.")
				}
			}
			if f := e.ValueFrom; f != nil && f.ConfigMapKeyRef != nil && (f.ConfigMapKeyRef.Optional == nil || !*f.ConfigMapKeyRef.Optional) {
				if _, err := c.cs.CoreV1().ConfigMaps(ns).Get(ctx, f.ConfigMapKeyRef.Name, metav1.GetOptions{}); apierrors.IsNotFound(err) {
					add("error", "ConfigMap «"+f.ConfigMapKeyRef.Name+"» mancante", "Variabile "+e.Name+" del container "+ct.Name+".", "Crea il ConfigMap o correggi il riferimento.")
				}
			}
		}
	}

	limits := map[string]corev1.ResourceList{}
	for _, ct := range append(append([]corev1.Container{}, p.Spec.InitContainers...), p.Spec.Containers...) {
		limits[ct.Name] = ct.Resources.Limits
	}
	all := append(append([]corev1.ContainerStatus{}, p.Status.InitContainerStatuses...), p.Status.ContainerStatuses...)
	for _, s := range all {
		w, t := s.State.Waiting, s.State.Terminated
		switch {
		case w != nil && (w.Reason == "ImagePullBackOff" || w.Reason == "ErrImagePull"):
			m := msgOf("Failed")
			if m == "" {
				m = w.Message
			}
			add("error", "Immagine non scaricabile ("+s.Name+")", s.Image+": "+m, "Controlla nome e tag; se il registry è privato aggiungi imagePullSecrets al pod o al ServiceAccount.")
		case w != nil && (w.Reason == "CreateContainerConfigError" || w.Reason == "CreateContainerError" || w.Reason == "RunContainerError"):
			add("error", "Il container "+s.Name+" non si crea ("+w.Reason+")", w.Message, "Di solito manca un ConfigMap/Secret o la chiave referenziata, o il comando non esiste nell'immagine.")
		case w != nil && w.Reason == "CrashLoopBackOff", t != nil && t.ExitCode != 0:
			l := s.LastTerminationState.Terminated
			if t != nil {
				l = t
			}
			if l == nil {
				add("error", "Il container "+s.Name+" va in crash", "Nessun dettaglio sull'ultima terminazione.", "Guarda i log del container.")
				break
			}
			if l.Reason == "OOMKilled" {
				lim := "nessun limite"
				if q, ok := limits[s.Name][corev1.ResourceMemory]; ok {
					lim = q.String()
				}
				add("error", "Memoria esaurita ("+s.Name+")", fmt.Sprintf("Il container è stato ucciso per OOM (limite di memoria: %s, %d riavvii).", lim, s.RestartCount), "Alza il limite di memoria o cerca una perdita di memoria nell'applicazione.")
			} else {
				add("error", fmt.Sprintf("Il container %s esce con codice %d", s.Name, l.ExitCode), fmt.Sprintf("%s, %d riavvii.", l.Reason, s.RestartCount), exitHint(l.ExitCode))
			}
			if tail := lastLogs(ctx, c.cs.CoreV1().Pods(ns), name, s.Name, t == nil); tail != "" {
				add("info", "Ultimi log prima del crash ("+s.Name+")", tail, "")
			}
		case s.State.Running != nil && !s.Ready:
			m := msgOf("Unhealthy")
			if m == "" {
				m = "Il container è avviato ma non risulta pronto."
			}
			add("warn", "Probe di readiness fallita ("+s.Name+")", m, "Controlla porta, percorso e tempi (initialDelaySeconds) della probe, e che l'app ascolti sull'interfaccia giusta.")
		}
	}

	shown := 0
	for _, e := range warnings {
		if used[e.Reason] || shown >= 3 {
			continue
		}
		used[e.Reason] = true
		shown++
		add("info", "Evento: "+e.Reason, e.Message, "")
	}
	if len(d.Findings) == 0 {
		add("info", "Nessun problema rilevato", "Stato "+d.Status+", nessun evento di avvertimento.", "")
	}
	return d, nil
}

func exitHint(code int32) string {
	switch code {
	case 1:
		return "Errore dell'applicazione: leggi i log qui sotto (spesso configurazione o connessione a un servizio mancante)."
	case 126, 127:
		return "Comando non eseguibile o non trovato nell'immagine: controlla command e args."
	case 137:
		return "Il processo è stato ucciso (SIGKILL): possibile OOM o liveness probe fallita."
	case 143:
		return "Terminato da SIGTERM: il pod è stato fermato (rollout, scale o eviction)."
	}
	return "Leggi i log del container per la causa."
}

func lastLogs(ctx context.Context, pods typedv1.PodInterface, pod, container string, previous bool) string {
	n := int64(15)
	rc, err := pods.GetLogs(pod, &corev1.PodLogOptions{Container: container, Previous: previous, TailLines: &n}).Stream(ctx)
	if err != nil {
		return ""
	}
	defer rc.Close()
	b, _ := io.ReadAll(io.LimitReader(rc, 8<<10))
	return strings.TrimSpace(string(b))
}

// DiagnoseSelector runs Diagnose on the pods of a workload that are not ready (up to 4).
func (a *App) DiagnoseSelector(ctxName, ns, selector string) ([]DiagResult, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	pods, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, err
	}
	out := []DiagResult{}
	for i := range pods.Items {
		p := &pods.Items[i]
		ready := p.Status.Phase == corev1.PodRunning
		for _, s := range p.Status.ContainerStatuses {
			ready = ready && s.Ready
		}
		if ready || len(out) >= 4 {
			continue
		}
		if d, err := a.Diagnose(ctxName, ns, p.Name); err == nil {
			out = append(out, *d)
		}
	}
	if len(out) == 0 {
		out = append(out, DiagResult{Pod: "", Status: "Ready", Findings: []Finding{{"info", "Tutti i pod sono pronti", "Nessun pod del workload ha problemi.", ""}}})
	}
	return out, nil
}
