package main

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/managedfields"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/tym83/assnetes/pkg/bsl"
	"github.com/tym83/assnetes/pkg/manifest"
	"github.com/tym83/assnetes/pkg/obrabotka"
	"github.com/tym83/assnetes/pkg/perevod"
)

// newCluster makes an empty API in memory that knows every kind of the
// distribution.
func newCluster() (client.Client, meta.RESTMapper) {
	mapper := meta.NewDefaultRESTMapper(nil)
	scheme := runtime.NewScheme()
	var withStatus []client.Object
	for _, k := range perevod.Kinds {
		gvk := schema.FromAPIVersionAndKind(k.APIVersion, k.Kind)
		scope := meta.RESTScopeRoot
		if k.Namespaced {
			scope = meta.RESTScopeNamespace
		}
		resource := gvk.GroupVersion().WithResource(k.Resource)
		mapper.AddSpecific(gvk, resource, resource, scope)
		scheme.AddKnownTypeWithName(gvk, &unstructured.Unstructured{})
		scheme.AddKnownTypeWithName(gvk.GroupVersion().WithKind(gvk.Kind+"List"), &unstructured.UnstructuredList{})
		// The client leaves "status: null" in what is applied to a kind with a
		// status, which no API server does and no module expects.
		if gvk == flux {
			continue
		}
		u := &unstructured.Unstructured{}
		u.SetGroupVersionKind(gvk)
		withStatus = append(withStatus, u)
	}
	// One converter for everything: an apply of a kind that Go types describe
	// would otherwise be merged with an object of another schema.
	return fake.NewClientBuilder().WithTypeConverters(managedfields.NewDeducedTypeConverter()).WithScheme(scheme).WithRESTMapper(mapper).WithStatusSubresource(withStatus...).Build(), mapper
}

// run executes a manifest and returns the objects it posts, as the API gets
// them, with what the manifest said.
func run(file string) ([]*unstructured.Unstructured, []string, error) {
	var said []string
	res, err := manifest.Run(context.Background(), "document.bsl", file, manifest.Options{Message: func(s string) { said = append(said, s) }})
	if err != nil {
		return nil, said, fmt.Errorf("%w", err) // its text is what 1сctl prints
	}
	objects := make([]*unstructured.Unstructured, 0, len(res.Objects))
	for _, o := range res.Objects {
		js, err := bsl.WriteJSON(o, "")
		if err != nil {
			return nil, said, fmt.Errorf("write the object: %w", err)
		}
		u := &unstructured.Unstructured{}
		if err := u.UnmarshalJSON([]byte(js)); err != nil {
			return nil, said, fmt.Errorf("the document is not a Kubernetes object: %w", err)
		}
		objects = append(objects, u)
	}
	return objects, said, nil
}

// toYAML shows an object without what only the translation needs.
func toYAML(u *unstructured.Unstructured) (string, error) {
	u = u.DeepCopy()
	delete(u.Object, "status")
	u.SetManagedFields(nil)
	u.SetResourceVersion("")
	raw, err := yaml.Marshal(u.Object)
	if err != nil {
		return "", fmt.Errorf("write the object: %w", err)
	}
	return string(raw), nil
}

// tables gives the query language objects in their Russian form.
type tables map[string][]*unstructured.Unstructured

func (t tables) Table(kind string) ([]bsl.Value, error) {
	k, ok := perevod.LookupKind(kind)
	if !ok {
		return nil, fmt.Errorf("Ошибка в тексте запроса: таблицы «%s» нет", kind) //nolint:staticcheck // as 1C words it, and pkg/zapros
	}
	var rows []bsl.Value
	for _, u := range t[k.Kind] {
		v, err := obrabotka.ToLang(u)
		if err != nil {
			return nil, fmt.Errorf("translate: %w", err)
		}
		rows = append(rows, v)
	}
	return rows, nil
}
