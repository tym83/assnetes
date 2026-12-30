package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	admissionv1 "k8s.io/api/admission/v1"
	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	kniga "github.com/tym83/assnetes/obrabotki/glavnaya-kniga"
	"github.com/tym83/assnetes/pkg/obrabotka"
	"github.com/tym83/assnetes/pkg/perevod"
)

//go:embed office.bsl
var officeBooks string

const (
	department    = "buhgalteriya" // «Бухгалтерия», where the ledger is
	shopNamespace = "romashka"     // «Ромашка», which the ledger describes
	ledgerName    = "osnovnaya"    // «Основная»
	chief         = "tamara.petrovna"
	today         = "2026-11-02"

	firstNode  = "sklad-1"
	secondNode = "sklad-2"

	nameField = "name"
	specField = "spec"

	signatureLab = "signature"
)

var (
	ledgerKind    = schema.GroupVersionKind{Group: perevod.Group, Version: "v1", Kind: "Ledger"}
	operationKind = schema.GroupVersionKind{Group: perevod.Group, Version: "v1", Kind: "Operation"}
	flux          = schema.GroupVersionKind{Group: "kustomize.toolkit.fluxcd.io", Version: "v1", Kind: "Kustomization"}
	configMap     = schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"}
	deployment    = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}
)

// office is a cluster with a ledger, run by the operator glavnaya-kniga. The
// API server and Flux around it are played by this type.
type office struct {
	lab   string
	c     client.Client
	stend *obrabotka.Stend
}

type journalLine struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Date     string   `json:"date"`
	Content  string   `json:"content"`
	Entries  []string `json:"entries"`
	Document bool     `json:"document"`
	Author   string   `json:"author"`
	Signer   string   `json:"signer"`
	Accepted bool     `json:"accepted"`
	Reason   string   `json:"reason"`
	Reversed string   `json:"reversed"`
}

type officeAnswer struct {
	Refusal string        `json:"refusal"`
	Meaning string        `json:"meaning"`
	Journal []journalLine `json:"journal"`
	Closed  string        `json:"closed"`
	Shop    string        `json:"shopNamespace"`
	Agrees  bool          `json:"agrees"`
	Missing string        `json:"missing"`
}

func newOffice(lab string) (*office, error) {
	ob, err := obrabotka.Parse("glavnaya-kniga", kniga.Module)
	if err != nil {
		return nil, fmt.Errorf("the ledger: %w", err)
	}
	obrabotka.VypiskiBase = "http://obrabotchik"
	c, mapper := newCluster()
	stend, err := obrabotka.NewStend(ob, c, mapper)
	if err != nil {
		return nil, fmt.Errorf("the ledger: %w", err)
	}
	o := &office{lab: lab, c: c, stend: stend}
	objects, _, err := run(officeBooks)
	if err != nil {
		return nil, fmt.Errorf("the books: %w", err)
	}
	for _, u := range objects {
		if u.GetKind() != "Operation" {
			if err := c.Create(context.Background(), u); err != nil {
				return nil, fmt.Errorf("the books: %w", err)
			}
			continue
		}
		// The lab about signatures starts after the first operation.
		if lab == signatureLab && u.GetName() != "bp-000001" {
			continue
		}
		if refusal, err := o.post("dimon", u); err != nil || refusal != "" {
			return nil, fmt.Errorf("the books: %s: %w", refusal, err)
		}
		if refusal, err := o.approve(chief, u.GetName()); err != nil || refusal != "" {
			return nil, fmt.Errorf("the books: %s: %w", refusal, err)
		}
	}
	return o, nil
}

// do carries out what the learner asks and returns the refusal of the ledger.
func (o *office) do(r request) (string, error) {
	switch r.Op {
	case "", "reset":
		return "", nil
	case "post":
		objects, _, err := run(r.File)
		if err != nil {
			return "", err
		}
		for _, u := range objects {
			if u.GroupVersionKind() != operationKind {
				return "", errors.New("this office takes operations only (Операция)")
			}
			if refusal, err := o.post(r.User, u); err != nil || refusal != "" {
				return refusal, err
			}
		}
		return "", nil
	case "approve":
		return o.approve(r.User, r.Name)
	case "reverse":
		return o.reverse(r.User, r.Name)
	case "close":
		if _, err := time.Parse(time.DateOnly, r.Date); err != nil {
			return "", fmt.Errorf("%q is not a date like 2026-09-30", r.Date)
		}
		return o.change(r.User, ledgerKind, ledgerName, "ДатаЗапрета", r.Date)
	}
	return "", fmt.Errorf("nobody here can %q", r.Op)
}

func (o *office) get(kind schema.GroupVersionKind, namespace, name string) (*unstructured.Unstructured, error) {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(kind)
	if err := o.c.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, u); err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return u, nil
}

// post writes an operation the way `1сctl провести` does: the author is the
// user who posts it, and a document that is there already is changed.
func (o *office) post(user string, u *unstructured.Unstructured) (string, error) {
	u = u.DeepCopy()
	if u.GetNamespace() == "" {
		u.SetNamespace(department)
	}
	if author, _, _ := unstructured.NestedString(u.Object, specField, "Автор"); author == "" {
		if err := unstructured.SetNestedField(u.Object, user, specField, "Автор"); err != nil {
			return "", fmt.Errorf("sign the operation: %w", err)
		}
	}
	old, err := o.get(operationKind, u.GetNamespace(), u.GetName())
	if apierrors.IsNotFound(err) {
		if refusal, err := o.asks(admissionv1.Create, user, u, nil); err != nil || refusal != "" {
			return refusal, err
		}
		if err := o.c.Create(context.Background(), u); err != nil {
			return "", fmt.Errorf("write the operation: %w", err)
		}
		return "", o.reconcile()
	}
	if err != nil {
		return "", err
	}
	changed := old.DeepCopy()
	changed.Object[specField] = u.Object[specField]
	return o.write(user, changed, old)
}

func (o *office) approve(user, name string) (string, error) {
	return o.change(user, operationKind, name, "Утвердил", user)
}

func (o *office) change(user string, kind schema.GroupVersionKind, name, field, value string) (string, error) {
	old, err := o.get(kind, department, name)
	if err != nil {
		return "", err
	}
	u := old.DeepCopy()
	if err := unstructured.SetNestedField(u.Object, value, specField, field); err != nil {
		return "", fmt.Errorf("change %s: %w", name, err)
	}
	return o.write(user, u, old)
}

func (o *office) write(user string, u, old *unstructured.Unstructured) (string, error) {
	if refusal, err := o.asks(admissionv1.Update, user, u, old); err != nil || refusal != "" {
		return refusal, err
	}
	if err := o.c.Update(context.Background(), u); err != nil {
		return "", fmt.Errorf("write %s: %w", u.GetName(), err)
	}
	return "", o.reconcile()
}

// reverse writes the reversing operation `1сctl учёт сторно` would.
func (o *office) reverse(user, name string) (string, error) {
	old, err := o.get(operationKind, department, name)
	if err != nil {
		return "", err
	}
	title := displayName(old)
	entries, found, _ := unstructured.NestedSlice(old.Object, specField, "Проводки")
	if !found {
		entries = []any{} // an operation with a document only
	}
	for _, e := range entries {
		entry, _ := e.(map[string]any)
		switch n := entry["Сумма"].(type) {
		case int64:
			entry["Сумма"] = -n
		case float64:
			entry["Сумма"] = -n
		}
	}
	u := &unstructured.Unstructured{Object: map[string]any{specField: map[string]any{
		"Книга": "Основная", "Дата": today, "Содержание": "Сторно: " + text(old, specField, "Содержание"),
		"Проводки": entries, "Сторнирует": title,
	}}}
	u.SetGroupVersionKind(operationKind)
	u.SetName(perevod.Name("Сторно " + title))
	u.SetAnnotations(map[string]string{perevod.AnnName: "Сторно " + title})
	return o.post(user, u)
}

func (o *office) asks(op admissionv1.Operation, user string, u, old *unstructured.Unstructured) (string, error) {
	object, err := json.Marshal(u.Object)
	if err != nil {
		return "", fmt.Errorf("write the object: %w", err)
	}
	var before []byte
	if old != nil {
		if before, err = json.Marshal(old.Object); err != nil {
			return "", fmt.Errorf("write the object: %w", err)
		}
	}
	message, _, err := ask(o.stend, op, user, object, before)
	return message, err
}

// reconcile lets the ledger work, applies its statement as Flux would, and
// lets the ledger compare.
func (o *office) reconcile() error {
	key := client.ObjectKey{Namespace: department, Name: ledgerName}
	if said, err := o.stend.Reconcile(context.Background(), ledgerKind, key); err != nil || said != "" {
		return fmt.Errorf("the ledger: %s: %w", said, err)
	}
	documents, err := o.statement()
	if err != nil {
		return err
	}
	for _, u := range documents {
		old, err := o.get(u.GroupVersionKind(), u.GetNamespace(), u.GetName())
		if apierrors.IsNotFound(err) {
			err = o.c.Create(context.Background(), u)
		} else if err == nil {
			u.SetResourceVersion(old.GetResourceVersion())
			err = o.c.Update(context.Background(), u)
		}
		if err != nil {
			return fmt.Errorf("apply the statement: %w", err)
		}
	}
	k, err := o.get(flux, department, ledgerName)
	if err != nil {
		return err
	}
	ledger, err := o.get(ledgerKind, department, ledgerName)
	if err != nil {
		return err
	}
	if err := unstructured.SetNestedField(k.Object, text(ledger, "status", "Ревизия"), "status", "lastAppliedRevision"); err != nil {
		return fmt.Errorf("apply the statement: %w", err)
	}
	if err := o.c.Update(context.Background(), k); err != nil {
		return fmt.Errorf("apply the statement: %w", err)
	}
	if said, err := o.stend.Reconcile(context.Background(), ledgerKind, key); err != nil || said != "" {
		return fmt.Errorf("the ledger: %s: %w", said, err)
	}
	return nil
}

// statement unpacks what the ledger published for Flux.
func (o *office) statement() ([]*unstructured.Unstructured, error) {
	cm, err := o.get(configMap, department, ledgerName+"-vypiska")
	if err != nil {
		return nil, err
	}
	packed, err := base64.StdEncoding.DecodeString(text(cm, "binaryData", "vypiska.tar.gz"))
	if err != nil {
		return nil, fmt.Errorf("read the statement: %w", err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("read the statement: %w", err)
	}
	var documents []*unstructured.Unstructured
	for files := tar.NewReader(gz); ; {
		if _, err := files.Next(); errors.Is(err, io.EOF) {
			return documents, nil
		} else if err != nil {
			return nil, fmt.Errorf("read the statement: %w", err)
		}
		raw, err := io.ReadAll(files)
		if err != nil {
			return nil, fmt.Errorf("read the statement: %w", err)
		}
		js, err := yaml.YAMLToJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("read the statement: %w", err)
		}
		u := &unstructured.Unstructured{}
		if err := u.UnmarshalJSON(js); err != nil {
			return nil, fmt.Errorf("read the statement: %w", err)
		}
		documents = append(documents, u)
	}
}

func (o *office) show(refusal string) (*officeAnswer, error) {
	ledger, err := o.get(ledgerKind, department, ledgerName)
	if err != nil {
		return nil, err
	}
	a := &officeAnswer{Refusal: refusal, Meaning: meaning(refusal), Closed: text(ledger, specField, "ДатаЗапрета")}
	a.Agrees, _, _ = unstructured.NestedBool(ledger.Object, "status", "Сошлось")
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(operationKind.GroupVersion().WithKind("OperationList"))
	if err := o.c.List(context.Background(), list, client.InNamespace(department)); err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	for i := range list.Items {
		a.Journal = append(a.Journal, line(&list.Items[i]))
	}
	slices.SortStableFunc(a.Journal, func(x, y journalLine) int { return strings.Compare(x.Date+x.Name, y.Date+y.Name) })

	web := &appsv1.Deployment{}
	if u, err := o.get(deployment, shopNamespace, "vitrina"); err == nil {
		if a.Shop, err = toYAML(u); err != nil {
			return nil, err
		}
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, web); err != nil {
			return nil, fmt.Errorf("read the deployment: %w", err)
		}
	}
	if o.lab == signatureLab {
		a.Missing = missingSignature(a, web)
	} else if a.Missing = missingReversal(a, web); a.Missing == "" {
		a.Missing, err = o.missingClosing()
	}
	return a, err
}

func line(u *unstructured.Unstructured) journalLine {
	l := journalLine{
		ID: u.GetName(), Name: displayName(u), Date: text(u, specField, "Дата"), Content: text(u, specField, "Содержание"),
		Author: text(u, specField, "Автор"), Signer: text(u, specField, "Утвердил"),
		Document: text(u, specField, "Первичка") != "", Reason: meaning(text(u, "status", "Причина")),
		Reversed: text(u, "status", "СторнированаОперацией"),
	}
	l.Accepted, _, _ = unstructured.NestedBool(u.Object, "status", "Учтена")
	entries, _, _ := unstructured.NestedSlice(u.Object, specField, "Проводки")
	for _, e := range entries {
		entry, _ := e.(map[string]any)
		l.Entries = append(l.Entries, fmt.Sprintf("Dr %v Cr %v %v", entry["Дт"], entry["Кт"], entry["Сумма"]))
	}
	return l
}

func displayName(u *unstructured.Unstructured) string {
	if name := u.GetAnnotations()[perevod.AnnName]; name != "" {
		return name
	}
	return u.GetName()
}

func text(u *unstructured.Unstructured, path ...string) string {
	s, _, _ := unstructured.NestedString(u.Object, path...)
	return s
}

func replicas(d *appsv1.Deployment) int32 {
	if d.Spec.Replicas == nil {
		return 0
	}
	return *d.Spec.Replicas
}

func image(d *appsv1.Deployment) string {
	if len(d.Spec.Template.Spec.Containers) == 0 {
		return ""
	}
	return d.Spec.Template.Spec.Containers[0].Image
}

func waiting(a *officeAnswer) string {
	for _, l := range a.Journal {
		if !l.Accepted {
			return fmt.Sprintf("«%s» is in the journal, and the ledger does not take it: %s.", l.Name, l.Reason)
		}
	}
	return ""
}

func missingSignature(a *officeAnswer, web *appsv1.Deployment) string {
	if m := waiting(a); m != "" {
		return m
	}
	if n := replicas(web); n != 5 {
		return fmt.Sprintf("The shopNamespace window runs %d replicas by the books, and it should run 5.", n)
	}
	return ""
}

func missingReversal(a *officeAnswer, web *appsv1.Deployment) string {
	if m := waiting(a); m != "" {
		return m
	}
	if got := image(web); got != "nginx:1.29-alpine" {
		return fmt.Sprintf("The shopNamespace window still runs the image %s.", got)
	}
	if n := replicas(web); n != 5 {
		return fmt.Sprintf("The shopNamespace window runs %d replicas, and the sale needs 5: the wrong operation was reversed.", n)
	}
	return ""
}

// missingClosing tries to write into October, as a check of the closed period.
func (o *office) missingClosing() (string, error) {
	for _, date := range []string{"2026-10-31", today} {
		u := &unstructured.Unstructured{Object: map[string]any{specField: map[string]any{
			"Книга": "Основная", "Дата": date, "Содержание": "Задним числом", "Автор": "dimon",
			"Проводки": []any{map[string]any{"Дт": "01/Витрина", "Кт": "80", "Сумма": int64(1)}},
		}}}
		u.SetGroupVersionKind(operationKind)
		u.SetName("bp-proverka")
		u.SetNamespace(department)
		refusal, err := o.asks(admissionv1.Create, "dimon", u, nil)
		switch {
		case err != nil:
			return "", err
		case refusal == "" && date != today:
			return "October is still open: dimon can post an operation dated " + date + ".", nil
		case refusal != "" && date == today:
			return "The period is closed too far: nobody can post an operation dated " + date + ".", nil
		}
	}
	return "", nil
}

// meanings are the refusals of the ledger that these labs can meet, in
// English. The ledger speaks Russian only.
var meanings = []struct {
	pattern *regexp.Regexp
	english string
}{
	{regexp.MustCompile(`^ждёт второй подписи$`), "it waits for the second signature"},
	{regexp.MustCompile(`^(\S+) — автор операции, а вторую подпись ставит другой человек$`), "$1 is the author of the operation, and the second signature has to be somebody else's"},
	{regexp.MustCompile(`^(\S+) не подписывает операции этой книги$`), "$1 does not sign the operations of this ledger"},
	{regexp.MustCompile(`^Операция «(.+?)» уже в журнале, её не исправляют\..*`), "The operation «$1» is in the journal already, and nobody edits it. A mistake is corrected by a reversal and a new operation."},
	{regexp.MustCompile(`^Операцию «(.+?)» уже утвердил (\S+)\. .*`), "$2 has approved the operation «$1» already."},
	{regexp.MustCompile(`^Период закрыт: дата запрета изменения данных (\S+), а операция от (\S+)\..*`), "The period is closed through $1, and the operation is dated $2."},
	{regexp.MustCompile(`^Период по (\S+) закрыт, а операция от (\S+)\. .*`), "The period is closed through $1, and the operation is dated $2, so it can't be signed any more."},
	{regexp.MustCompile(`^Период по (\S+) закрыт\. Открыть его.*, а (\S+) .*`), "The period is closed through $1. Only a signer of the ledger opens it again, and $2 is not one."},
	{regexp.MustCompile(`^Проводка (\d+): счёта (.+) нет в плане счетов книги\.$`), "Entry $1: the ledger's chart of accounts has no account $2."},
	{regexp.MustCompile(`^Проводка (\d+): отрицательная сумма бывает только в сторно\.$`), "Entry $1: only a reversal has a negative amount."},
	{regexp.MustCompile(`^Проводка (\d+): сумма нулевая\.$`), "Entry $1: the amount is zero."},
	{regexp.MustCompile(`^Проводка (\d+): у проводки два счёта.*`), "Entry $1: an entry has two accounts, a debit and a credit."},
	{regexp.MustCompile(`^Пустая операция.*`), "The operation is empty: it has neither entries nor a document."},
	{regexp.MustCompile(`^Операцию «(.+?)» уже сторнирует «(.+?)»\.$`), "The operation «$1» is reversed by «$2» already."},
	{regexp.MustCompile(`^Операция «(.+?)» не учтена: .*`), "The ledger has not taken the operation «$1», so there is nothing to reverse."},
	{regexp.MustCompile(`^Сторно не сходится: .*`), "The reversal does not mirror its operation. A reversal can't be reversed: post the operation anew."},
	{regexp.MustCompile(`^Главной книги «(.*?)» в подразделении нет\..*`), "The namespace has no ledger «$1»."},
	{regexp.MustCompile(`^Операцию утверждают после составления.*`), "An operation is approved after it is posted, by a second person."},
	{regexp.MustCompile(`^Автор операции — (\S+), а проводит её (\S+)\..*`), "The author of the operation is $1, and $2 posts it. Everybody signs for himself."},
}

func meaning(russian string) string {
	for _, m := range meanings {
		if m.pattern.MatchString(russian) {
			return m.pattern.ReplaceAllString(russian, m.english)
		}
	}
	return russian
}
