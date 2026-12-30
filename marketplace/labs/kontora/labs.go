// Kontora is the engine of the browser labs: manifests, queries, operators
// and the ledger of Assnetes, as its programs run them, behind one function
// that takes and returns JSON. The cluster is an API kept in memory.
package main

import (
	"encoding/json"
	"fmt"
)

// request is what a page asks.
type request struct {
	Lab  string `json:"lab"`
	Op   string `json:"op,omitempty"`
	File string `json:"file,omitempty"`
	User string `json:"user,omitempty"`
	Name string `json:"name,omitempty"`
	Date string `json:"date,omitempty"`
}

type labs struct{ offices map[string]*office }

func (l *labs) answer(in string) (string, error) {
	var r request
	if err := json.Unmarshal([]byte(in), &r); err != nil {
		return "", fmt.Errorf("read the request: %w", err)
	}
	var out any
	var err error
	switch r.Lab {
	case "manifest":
		out, err = firstDocument(r.File)
	case "query":
		out, err = restarts(r.File)
	case "check":
		out, err = inspector(r.File)
	case signatureLab, "reversal":
		out, err = l.office(r)
	default:
		err = fmt.Errorf("there is no lab %q", r.Lab)
	}
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("write the answer: %w", err)
	}
	return string(raw), nil
}

func (l *labs) office(r request) (*officeAnswer, error) {
	if l.offices == nil {
		l.offices = map[string]*office{}
	}
	o := l.offices[r.Lab]
	if o == nil || r.Op == "reset" {
		var err error
		if o, err = newOffice(r.Lab); err != nil {
			return nil, err
		}
		l.offices[r.Lab] = o
	}
	refusal, err := o.do(r)
	if err != nil {
		return nil, err
	}
	return o.show(refusal)
}
