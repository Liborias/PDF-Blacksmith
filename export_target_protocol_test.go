package main

import (
    "encoding/json"
    "testing"
)

func TestExportTargetApprovalOpaque(t *testing.T) {
    raw := json.RawMessage(`{"version":1,"path":"C:\\test.pdf","parent":["2","90071992547409931234"],"state":["2","90071992547409931235","32768","4","1234567890123456789","1234567890123456790"],"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)
    approval, err := newExportTargetApproval(raw)
    if err != nil || !approval.Overwrite || string(approval.Snapshot) != string(raw) {
        t.Fatalf("opaque snapshot not retained: %v", err)
    }
    raw[0] = ' '
    if approval.Snapshot[0] != '{' {
        t.Fatal("snapshot aliased caller bytes")
    }
    encoded, err := json.Marshal(approval)
    if err != nil {
        t.Fatal(err)
    }
    var roundtrip exportTargetApproval
    if err := json.Unmarshal(encoded, &roundtrip); err != nil || !roundtrip.Overwrite ||
        string(roundtrip.Snapshot) != string(approval.Snapshot) {
        t.Fatalf("roundtrip failed: %v", err)
    }
}

func TestExportTargetApprovalAbsentAndInvalid(t *testing.T) {
    raw := json.RawMessage(`{"version":1,"path":"C:\\new.pdf","parent":["2","3"],"state":null,"sha256":null}`)
    approval, err := newExportTargetApproval(raw)
    if err != nil || approval.Overwrite {
        t.Fatalf("absent target: %v", err)
    }
    for _, invalid := range []string{"null", "{}", `{"version":2,"path":"x","parent":[],"state":null,"sha256":null}`,
        `{"version":1,"path":"x","parent":[],"state":null,"sha256":"x"}`} {
        if _, err := newExportTargetApproval(json.RawMessage(invalid)); err == nil {
            t.Fatalf("accepted %s", invalid)
        }
    }
}
