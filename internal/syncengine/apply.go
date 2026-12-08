package syncengine

// applyFields installs every field on the event. Conflict policies replace
// this function once the conflict package is wired in.
func applyFields(doc Doc, ev Event) (Doc, []Conflict) {
	if doc.Fields == nil {
		doc.Fields = map[string]Field{}
	}
	if doc.VV == nil {
		doc.VV = map[string]uint64{}
	}
	for name, value := range ev.Fields {
		doc.Fields[name] = Field{Value: value, HLC: ev.HLC, Origin: ev.Origin, Seq: ev.Seq}
	}
	for node, seq := range ev.Base {
		if seq > doc.VV[node] {
			doc.VV[node] = seq
		}
	}
	if ev.Seq > doc.VV[ev.Origin] {
		doc.VV[ev.Origin] = ev.Seq
	}
	return doc, nil
}
