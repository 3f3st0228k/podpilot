package app

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/retry"
)

const revAnno = "deployment.kubernetes.io/revision"

type Revision struct {
	Revision int64    `json:"revision"`
	Name     string   `json:"name"`
	Images   []string `json:"images"`
	Created  int64    `json:"created"`
	Replicas int32    `json:"replicas"`
	Cause    string   `json:"cause"`
	Current  bool     `json:"current"`
}

// RolloutHistory lists the ReplicaSets a Deployment owns, newest revision first.
func (a *App) RolloutHistory(ctxName, ns, name string) ([]Revision, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	d, err := c.cs.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	sel := metav1.FormatLabelSelector(d.Spec.Selector)
	l, err := c.cs.AppsV1().ReplicaSets(ns).List(ctx, metav1.ListOptions{LabelSelector: sel})
	if err != nil {
		return nil, err
	}
	var out []Revision
	for _, rs := range l.Items {
		if !metav1.IsControlledBy(&rs, d) {
			continue
		}
		rev, _ := strconv.ParseInt(rs.Annotations[revAnno], 10, 64)
		r := Revision{Revision: rev, Name: rs.Name, Created: rs.CreationTimestamp.Unix(), Cause: rs.Annotations["kubernetes.io/change-cause"]}
		if rs.Spec.Replicas != nil {
			r.Replicas = *rs.Spec.Replicas
		}
		for _, ct := range rs.Spec.Template.Spec.Containers {
			r.Images = append(r.Images, ct.Image)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Revision > out[j].Revision })
	if cur, _ := strconv.ParseInt(d.Annotations[revAnno], 10, 64); cur > 0 {
		for i := range out {
			out[i].Current = out[i].Revision == cur
		}
	}
	return out, nil
}

// RolloutUndo restores the pod template of the given revision (like `kubectl rollout undo --to-revision`).
// Retries on conflict: the Deployment controller keeps updating the object while a rollout runs.
func (a *App) RolloutUndo(ctxName, ns, name string, revision int64) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	c, err := a.client(ctxName)
	if err != nil {
		return err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		d, err := c.cs.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return err
		}
		l, err := c.cs.AppsV1().ReplicaSets(ns).List(ctx, metav1.ListOptions{LabelSelector: metav1.FormatLabelSelector(d.Spec.Selector)})
		if err != nil {
			return err
		}
		for _, rs := range l.Items {
			if r, _ := strconv.ParseInt(rs.Annotations[revAnno], 10, 64); r == revision && metav1.IsControlledBy(&rs, d) {
				t := rs.Spec.Template.DeepCopy()
				delete(t.Labels, "pod-template-hash") // the Deployment controller adds it back
				d.Spec.Template = *t
				_, err := c.cs.AppsV1().Deployments(ns).Update(ctx, d, metav1.UpdateOptions{FieldManager: "podpilot"})
				return err
			}
		}
		return fmt.Errorf("revisione %d non trovata", revision)
	})
}
