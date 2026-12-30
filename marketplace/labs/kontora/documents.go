package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	admissionv1 "k8s.io/api/admission/v1"
	appsv1 "k8s.io/api/apps/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/tym83/assnetes/pkg/bsl"
	"github.com/tym83/assnetes/pkg/obrabotka"
	"github.com/tym83/assnetes/pkg/zapros"
)

// ---- the first document ----

type manifestAnswer struct {
	Objects []string `json:"objects"`
	Said    []string `json:"said"`
	Missing string   `json:"missing"`
}

func firstDocument(file string) (*manifestAnswer, error) {
	objects, said, err := run(file)
	if err != nil {
		return nil, err
	}
	a := &manifestAnswer{Said: said}
	for _, o := range objects {
		text, err := toYAML(o)
		if err != nil {
			return nil, err
		}
		a.Objects = append(a.Objects, text)
	}
	a.Missing = missingInShop(objects)
	return a, nil
}

func missingInShop(objects []*unstructured.Unstructured) string {
	var web *appsv1.Deployment
	var service *corev1.Service
	for _, o := range objects {
		if o.GetNamespace() != shopNamespace || o.GetName() != "vitrina" {
			return fmt.Sprintf("The %s %q is not «Витрина» in the namespace «Ромашка».", o.GetKind(), o.GetName())
		}
		var typed any
		switch o.GetKind() {
		case "Deployment":
			web = &appsv1.Deployment{}
			typed = web
		case "Service":
			service = &corev1.Service{}
			typed = service
		default:
			return "The shopNamespace needs a Deployment and a Service, and there is a " + o.GetKind() + "."
		}
		// Strictly: the API server would drop a field it does not know.
		if err := runtime.DefaultUnstructuredConverter.FromUnstructuredWithValidation(o.Object, typed, true); err != nil {
			return fmt.Sprintf("Kubernetes does not understand the %s: %v", o.GetKind(), err)
		}
	}
	if web == nil {
		return "There is no Deployment (Развёртывание)."
	}
	if web.Spec.Replicas == nil || *web.Spec.Replicas != 3 {
		return "The deployment should run 3 replicas (Спецификация.Реплики)."
	}
	if len(web.Spec.Template.Spec.Containers) != 1 || web.Spec.Template.Spec.Containers[0].Image != "nginx:1.29-alpine" {
		return "The deployment should run one container with the image nginx:1.29-alpine."
	}
	selector, err := metav1.LabelSelectorAsSelector(web.Spec.Selector)
	pod := labels.Set(web.Spec.Template.Labels)
	if err != nil || web.Spec.Selector == nil || selector.Empty() || !selector.Matches(pod) {
		return "The selector of the deployment (Отбор.ПоМеткам) does not match the labels of its pods."
	}
	if service == nil {
		return "There is no Service (Услуга)."
	}
	if len(service.Spec.Selector) == 0 || !labels.SelectorFromSet(service.Spec.Selector).Matches(pod) {
		return "The service does not find the pods: its selector (Отбор) has to hold their label."
	}
	if len(service.Spec.Ports) != 1 || service.Spec.Ports[0].Port != 80 {
		return "The service should have one port, 80 (Порты, Порт)."
	}
	return ""
}

// ---- the query ----

type queryAnswer struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	Missing string     `json:"missing"`
}

// pods of the query lab: namespace, name, node, restarts.
var podRows = []struct {
	namespace, name, node string
	restarts              int64
}{
	{shopNamespace, "vitrina-7c9d-2xk4p", firstNode, 4},
	{shopNamespace, "vitrina-7c9d-9qw8s", secondNode, 3},
	{shopNamespace, "korzina-5f6b-m2n7c", secondNode, 0},
	{department, "zarplata-6d5c-h8j2k", firstNode, 12},
	{department, "otchyoty-84bb-t5v6b", firstNode, 1},
	{"sklad", "ostatki-9a7e-p3r5t", secondNode, 0},
	{"sklad", "priyomka-4c3d-z7x9v", firstNode, 0},
	{"kadry", "tabel-2b1a-w4e6r", secondNode, 5},
}

func podTable() tables {
	t := tables{}
	for _, p := range podRows {
		t["Pod"] = append(t["Pod"], &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "v1", "kind": "Pod",
			"metadata": map[string]any{nameField: p.name, "namespace": p.namespace},
			specField:  map[string]any{"nodeName": p.node, "containers": []any{map[string]any{nameField: "app"}}},
			"status": map[string]any{"phase": "Running", "containerStatuses": []any{
				map[string]any{nameField: "app", "restartCount": p.restarts},
			}},
		}})
	}
	return t
}

func restarts(text string) (*queryAnswer, error) {
	q, err := zapros.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	t, err := zapros.Execute(q, podTable(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	a := &queryAnswer{Columns: t.Columns()}
	for _, r := range t.Rows() {
		var row []string
		for _, c := range a.Columns {
			row = append(row, bsl.ToString(r.Value(c)))
		}
		a.Rows = append(a.Rows, row)
	}
	a.Missing = missingInQuery(a)
	return a, nil
}

func missingInQuery(a *queryAnswer) string {
	want := [][]string{{department, "13"}, {shopNamespace, "7"}, {"kadry", "5"}}
	if len(a.Columns) != 2 {
		return "The report has two columns: the namespace and its restarts."
	}
	seen := map[string]string{}
	for _, r := range a.Rows {
		if _, twice := seen[r[0]]; twice {
			return "A namespace takes one line (СГРУППИРОВАТЬ ПО)."
		}
		seen[r[0]] = r[1]
	}
	for _, w := range want {
		if seen[w[0]] != w[1] {
			return fmt.Sprintf("The pods of %s restarted %s times in all.", w[0], w[1])
		}
	}
	if len(a.Rows) != len(want) {
		return "Namespaces where nothing restarted stay out of the report (ИМЕЮЩИЕ)."
	}
	for i, w := range want {
		if a.Rows[i][0] != w[0] {
			return "The namespace with the most restarts comes first (УПОРЯДОЧИТЬ ПО)."
		}
	}
	return ""
}

// ---- the check ----

type trial struct {
	What    string `json:"what"`
	Refused bool   `json:"refused"`
	Message string `json:"message"`
}

type checkAnswer struct {
	Trials  []trial `json:"trials"`
	Missing string  `json:"missing"`
}

// trials are written as manifests: a label in Russian keeps its original in an
// annotation, and an operator reads it back from there.
var trials = []struct {
	what     string
	op       admissionv1.Operation
	document string
	refuse   bool
}{
	{"creates a deployment without the label", admissionv1.Create, deploymentOf("", "2"), true},
	{"creates a deployment with the label", admissionv1.Create, deploymentOf("lenochka", "2"), false},
	{"scales a deployment with the label to 6", admissionv1.Update, deploymentOf("lenochka", "6"), true},
	{"scales a deployment with the label to 5", admissionv1.Update, deploymentOf("lenochka", "5"), false},
	{"deletes a deployment without the label", admissionv1.Delete, deploymentOf("", "1"), false},
	{"creates a service without the label", admissionv1.Create, `Провести(Новый Услуга("Витрина", "Ромашка"));`, false},
}

func deploymentOf(owner, replicas string) string {
	s := `Витрина = Новый Развёртывание("Витрина", "Ромашка"); Витрина.Спецификация.Реплики = ` + replicas + ";"
	if owner != "" {
		s += `Витрина.Метаданные.Метки.Вставить("ответственный", "` + owner + `");`
	}
	return s + "Провести(Витрина);"
}

func inspector(module string) (*checkAnswer, error) {
	ob, err := obrabotka.Parse("inspector", module)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	c, mapper := newCluster()
	stend, err := obrabotka.NewStend(ob, c, mapper)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	a := &checkAnswer{}
	for _, t := range trials {
		objects, _, err := run(t.document)
		if err != nil {
			return nil, fmt.Errorf("the trial %q: %w", t.what, err)
		}
		raw, err := json.Marshal(objects[0].Object)
		if err != nil {
			return nil, fmt.Errorf("the trial %q: %w", t.what, err)
		}
		message, refused, err := ask(stend, t.op, "dimon", raw, raw)
		if err != nil {
			return nil, err
		}
		a.Trials = append(a.Trials, trial{What: "dimon " + t.what, Refused: refused, Message: message})
		switch {
		case a.Missing != "":
		case t.refuse && !refused:
			a.Missing = fmt.Sprintf("When dimon %s, the cluster should refuse.", t.what)
		case !t.refuse && refused:
			a.Missing = fmt.Sprintf("When dimon %s, the cluster should agree.", t.what)
		case refused && message == defaultRefusal:
			a.Missing = "Say why with Сообщить(): the user sees only the default refusal."
		}
	}
	return a, nil
}

// defaultRefusal is what the runtime says when a module refuses without a word.
const defaultRefusal = "Документ не прошёл проверку заполнения"

// ask puts a change before the checks of an operator, as the API server does.
func ask(stend *obrabotka.Stend, op admissionv1.Operation, user string, object, old []byte) (message string, refused bool, err error) {
	u := &unstructured.Unstructured{}
	if err := json.Unmarshal(object, &u.Object); err != nil {
		return "", false, fmt.Errorf("read the object: %w", err)
	}
	gvk := u.GroupVersionKind()
	r := &admissionv1.AdmissionRequest{
		Kind:      metav1.GroupVersionKind{Group: gvk.Group, Version: gvk.Version, Kind: gvk.Kind},
		Name:      u.GetName(),
		Namespace: u.GetNamespace(),
		Operation: op,
		UserInfo:  authenticationv1.UserInfo{Username: user, Groups: []string{"system:authenticated"}},
	}
	if op != admissionv1.Delete {
		r.Object = runtime.RawExtension{Raw: object}
	}
	if op != admissionv1.Create {
		r.OldObject = runtime.RawExtension{Raw: old}
	}
	message, err = stend.Check(context.Background(), r)
	if err != nil {
		return "", false, errors.New("the check did not run: " + err.Error())
	}
	return message, message != "", nil
}
