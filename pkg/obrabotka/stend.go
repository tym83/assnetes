package obrabotka

import (
	"context"
	"slices"

	"github.com/go-logr/logr"
	admissionv1 "k8s.io/api/admission/v1"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// Stend runs one обработка by hand, on any client: no manager, no queues,
// no API server. Tests and the browser labs use it to run a module the way
// the обработчик would, one object at a time. A module on a stend cannot
// run commands in pods or read Secrets, and its events go nowhere.
type Stend struct{ r *Runner }

// NewStend loads the module of an обработка onto a client.
func NewStend(ob *Obrabotka, c client.Client, mapper meta.RESTMapper) (*Stend, error) {
	r, err := newRunner(ob, logr.Discard(), &Cluster{c: c, mapper: mapper})
	if err != nil {
		return nil, err
	}
	return &Stend{r: r}, nil
}

// Reconcile hands one object to the handler of its kind and returns what
// the module said. Without such a handler it does nothing.
func (s *Stend) Reconcile(ctx context.Context, kind schema.GroupVersionKind, key client.ObjectKey) (string, error) {
	for _, h := range s.r.ob.Handlers {
		if h.Kind == kind {
			_, err := s.r.reconcile(ctx, h, reconcile.Request{NamespacedName: key})
			return s.r.said(""), err
		}
	}
	return "", nil
}

// Check asks the checks of the обработка whether the cluster may take a
// change, as the API server asks them: only the checks registered for the
// kind and the operation. It returns the refusal, or "" when it may.
func (s *Stend) Check(ctx context.Context, req *admissionv1.AdmissionRequest) (string, error) {
	kind := schema.GroupVersionKind(req.Kind)
	for _, method := range s.r.ob.Checks {
		rule, err := s.r.ob.webhook(method)
		if err != nil {
			return "", err
		}
		if !rule.all && !slices.Contains(rule.kinds, kind) ||
			!slices.Contains(rule.ops, admissionregistrationv1.OperationType(req.Operation)) ||
			slices.Contains(rule.exempt, req.Namespace) {
			continue
		}
		if msg, deny := s.r.validate(ctx, method, req); deny {
			return msg, nil
		}
	}
	return "", nil
}
