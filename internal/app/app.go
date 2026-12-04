package app

import (
	"context"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
)

type cluster struct {
	cfg    *rest.Config
	cs     *kubernetes.Clientset
	dyn    dynamic.Interface
	mapper meta.RESTMapper
}

type App struct {
	ctx context.Context

	mu         sync.Mutex
	clients    map[string]*cluster // kubeconfig context name -> client
	cancel     context.CancelFunc  // current resource watch
	samp       *sampler            // usage history of the connected cluster
	stopAlerts context.CancelFunc  // alert watcher of the connected cluster

	smu      sync.Mutex // guards the session maps below
	logs     map[string]context.CancelFunc
	execs    map[string]*execSession
	forwards map[string]*forward
	locals   map[string]*localSession
	seq      int

	emit func(event string, data ...any) // replaceable in tests
}

func NewApp() *App {
	a := &App{
		clients: map[string]*cluster{}, logs: map[string]context.CancelFunc{},
		execs: map[string]*execSession{}, forwards: map[string]*forward{}, locals: map[string]*localSession{},
	}
	a.emit = func(ev string, data ...any) { wruntime.EventsEmit(a.ctx, ev, data...) }
	return a
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	go a.superviseForwards(ctx)
}

func (a *App) nextID(prefix string) string {
	a.smu.Lock()
	defer a.smu.Unlock()
	a.seq++
	return prefix + time.Now().Format("150405") + "-" + itoa(a.seq)
}

// Contexts lists the contexts of the default kubeconfig (KUBECONFIG or ~/.kube/config).
func (a *App) Contexts() ([]string, error) {
	cfg, err := a.rules().Load()
	if err != nil {
		return nil, err
	}
	hidden := map[string]bool{}
	for _, h := range loadCfg().Hidden {
		hidden[h] = true
	}
	names := make([]string, 0, len(cfg.Contexts))
	for n := range cfg.Contexts {
		if !hidden[n] {
			names = append(names, n)
		}
	}
	sortStrings(names)
	return names, nil
}

func (a *App) client(name string) (*cluster, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if c, ok := a.clients[name]; ok {
		return c, nil
	}
	rc, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		a.rules(),
		&clientcmd.ConfigOverrides{CurrentContext: name},
	).ClientConfig()
	if err != nil {
		return nil, err
	}
	// No rc.Timeout: it would kill watches, logs and exec. Calls use context deadlines instead.
	cs, err := kubernetes.NewForConfig(rc)
	if err != nil {
		return nil, err
	}
	dyn, err := dynamic.NewForConfig(rc)
	if err != nil {
		return nil, err
	}
	c := &cluster{rc, cs, dyn, restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(cs.Discovery()))}
	a.clients[name] = c
	return c, nil
}

func (a *App) to(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(a.ctx, d)
}
