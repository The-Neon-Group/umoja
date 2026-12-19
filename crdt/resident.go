package crdt

import "github.com/automerge/automerge-go"

// ResidentDoc wraps an automerge document that represents one Stakeholder
type ResidentDoc struct {
	doc *automerge.Doc
}

func (resident *ResidentDoc) Set(field string, value any) error {
	if err := resident.doc.RootMap().Set(field, value); err != nil {
		return err
	}
	resident.doc.Commit("set " + field)
	return nil
}

func (resident *ResidentDoc) Fork() (*ResidentDoc, error) {
	forked, err := resident.doc.Fork()
	if err != nil {
		return nil, err
	}
	return &ResidentDoc{doc: forked}, nil
}

func NewResidentDoc(id, name, address string, registeredVoter bool) (*ResidentDoc, error) {
	doc := automerge.New()
	if err := doc.RootMap().Set("id", id); err != nil {
		return nil, err
	}
	if err := doc.RootMap().Set("name", name); err != nil {
		return nil, err
	}
	if err := doc.RootMap().Set("address", address); err != nil {
		return nil, err
	}
	if err := doc.RootMap().Set("registeredVoter", registeredVoter); err != nil {
		return nil, err
	}
	doc.Commit("create resident")
	return &ResidentDoc{doc: doc}, nil
}

func LoadResidentDoc(payload []byte) (*ResidentDoc, error) {
	doc, err := automerge.Load(payload)
	if err != nil {
		return nil, err
	}
	return &ResidentDoc{doc: doc}, nil
}

func (resident *ResidentDoc) Bytes() []byte { return resident.doc.Save() }

func (resident *ResidentDoc) Merge(other []byte) error {
	otherDoc, err := automerge.Load(other)
	if err != nil {
		return err
	}
	_, err = resident.doc.Merge(otherDoc)
	return err
}

func (resident *ResidentDoc) Get(field string) (any, error) {
	val, err := resident.doc.RootMap().Get(field)
	if err != nil {
		return nil, err
	}
	return unwrap(val)
}

// AsMap returns the document's fields as a JSON-marshalable map.
func (resident *ResidentDoc) AsMap() (map[string]any, error) {
	keys := []string{"id", "name", "address", "registeredVoter"}
	out := make(map[string]any, len(keys))
	for _, key := range keys {
		v, err := resident.Get(key)
		if err != nil {
			return nil, err
		}
		out[key] = v
	}
	return out, nil
}

func unwrap(value *automerge.Value) (any, error) {
	switch value.Kind() {
	case automerge.KindStr:
		return automerge.As[string](value)
	case automerge.KindBool:
		return automerge.As[bool](value)
	case automerge.KindInt64:
		return automerge.As[int64](value)
	case automerge.KindUint64:
		return automerge.As[uint64](value)
	case automerge.KindFloat64:
		return automerge.As[float64](value)
	case automerge.KindNull, automerge.KindVoid:
		return nil, nil
	default:
		return value, nil
	}
}
