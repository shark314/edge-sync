package syncengine

import "github.com/shark314/edge-sync/internal/conflict"

func applyFields(doc Doc, ev Event) (Doc, []Conflict) {
	in := conflict.Doc{Fields: map[string]conflict.Field{}, VV: doc.VV}
	if doc.Fields != nil {
		in.Fields = make(map[string]conflict.Field, len(doc.Fields))
		for name, field := range doc.Fields {
			in.Fields[name] = conflict.Field{
				Value: field.Value, HLC: field.HLC, Origin: field.Origin, Seq: field.Seq,
			}
		}
	}
	out, found := conflict.Apply(in, conflict.Event{
		Origin: ev.Origin,
		Seq:    ev.Seq,
		HLC:    ev.HLC,
		Fields: ev.Fields,
		Base:   ev.Base,
	})
	doc.VV = out.VV
	doc.Fields = make(map[string]Field, len(out.Fields))
	for name, field := range out.Fields {
		doc.Fields[name] = Field{Value: field.Value, HLC: field.HLC, Origin: field.Origin, Seq: field.Seq}
	}
	cs := make([]Conflict, len(found))
	for i, c := range found {
		cs[i] = Conflict{Field: c.Field, Local: c.Local, Remote: c.Remote, Policy: string(c.Policy)}
	}
	return doc, cs
}
