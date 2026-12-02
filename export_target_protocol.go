package main

import (
    "bytes"
    "encoding/json"
    "errors"
)

// exportTargetApproval is an opaque Python-owned v1 snapshot. The bridge
// does not reinterpret NTFS IDs or timestamps, nor grant overwrite approval.
type exportTargetApproval struct {
    Snapshot json.RawMessage `json:"export_target"`
    Overwrite bool `json:"overwrite"`
}

func newExportTargetApproval(snapshot json.RawMessage) (exportTargetApproval, error) {
    var fields map[string]json.RawMessage
    if err := json.Unmarshal(snapshot, &fields); err != nil || len(fields) != 5 {
        return exportTargetApproval{}, errors.New("invalid target snapshot")
    }
    for _, key := range []string{"version", "path", "parent", "state", "sha256"} {
        if _, ok := fields[key]; !ok {
            return exportTargetApproval{}, errors.New("invalid target snapshot")
        }
    }
    if !bytes.Equal(bytes.TrimSpace(fields["version"]), []byte("1")) {
        return exportTargetApproval{}, errors.New("invalid target version")
    }
    var path string
    if json.Unmarshal(fields["path"], &path) != nil || path == "" {
        return exportTargetApproval{}, errors.New("invalid target path")
    }
    exists := !bytes.Equal(bytes.TrimSpace(fields["state"]), []byte("null"))
    if exists == bytes.Equal(bytes.TrimSpace(fields["sha256"]), []byte("null")) {
        return exportTargetApproval{}, errors.New("invalid target state")
    }
    return exportTargetApproval{Snapshot: append(json.RawMessage(nil), snapshot...), Overwrite: exists}, nil
}
