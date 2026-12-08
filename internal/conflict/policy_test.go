package conflict

import "testing"

func TestDisjointFieldsMerge(t *testing.T) {
	doc, _ := Apply(Doc{}, Event{Origin: "a", Seq: 1, HLC: 10, Fields: map[string]string{"location": "dock"}})
	doc, found := Apply(doc, Event{Origin: "b", Seq: 1, HLC: 11, Fields: map[string]string{"qty": "4"}, Base: map[string]uint64{}})
	if len(found) != 0 {
		t.Fatalf("conflicts %#v", found)
	}
	if doc.Fields["location"].Value != "dock" || doc.Fields["qty"].Value != "4" {
		t.Fatalf("doc %#v", doc.Fields)
	}
}

func TestLWWKeepsTheLaterClock(t *testing.T) {
	doc, _ := Apply(Doc{}, Event{Origin: "a", Seq: 1, HLC: 10, Fields: map[string]string{"qty": "1"}})
	doc, found := Apply(doc, Event{Origin: "b", Seq: 1, HLC: 30, Fields: map[string]string{"qty": "9"}})
	if len(found) != 0 {
		t.Fatalf("conflicts %#v", found)
	}
	if doc.Fields["qty"].Value != "9" {
		t.Fatalf("qty=%s", doc.Fields["qty"].Value)
	}
}

func TestManualKeepsBothValues(t *testing.T) {
	doc, _ := Apply(Doc{}, Event{Origin: "a", Seq: 1, HLC: 10, Fields: map[string]string{"note": "alpha"}})
	doc, found := Apply(doc, Event{Origin: "b", Seq: 1, HLC: 30, Fields: map[string]string{"note": "beta"}})
	if len(found) != 1 || found[0].Local != "alpha" || found[0].Remote != "beta" || found[0].Policy != Manual {
		t.Fatalf("conflicts %#v", found)
	}
	if doc.Fields["note"].Value != "alpha" {
		t.Fatalf("local note was overwritten: %s", doc.Fields["note"].Value)
	}
}
