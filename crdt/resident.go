package crdt

import "github.com/automerge/automerge-go"

// ResidentDoc wraps an automerge document that represents one Stakeholder
type ResidentDoc struct {
	doc *automerge.Doc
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

func (r *ResidentDoc) Bytes() []byte { return r.doc.Save() }

func (r *ResidentDoc) Merge(other []byte) error {
	otherDoc, err := automerge.Load(other)
	if err != nil {
		return err
	}
	_, err = r.doc.Merge(otherDoc)
	return err
}

func (r *ResidentDoc) Get(field string) (any, error) {
	val, err := r.doc.RootMap().Get(field)
	if err != nil {
		return nil, err
	}
	return val, nil
}
