# edge-sync

EdgeSync is an embeddable, offline-first sync engine. An application keeps working against a local SQLite database while the network is down. Each committed change is stored in a transactional outbox, and a peer applies it exactly once when the link returns.

Concurrent edits follow a declared policy. Disjoint fields merge. A field marked last-write-wins uses the hybrid clock. A field marked manual keeps both values for a person to review. Nothing is dropped quietly.

## Library

Open a database and record a change on the same transaction as the application write:

```go
engine, err := edgesync.Open(edgesync.Config{
    Path:       "edge.db",
    NodeID:     nodeID,
    PrivateKey: privateKey,
})
tx, err := engine.DB().Begin()
// write the application row on tx, then:
_, err = engine.Record(ctx, tx, edgesync.Change{
    EntityType: "inventory.part",
    EntityID:   []byte("p1"),
    Op:         envelope.OpUpdate,
    Fields:     map[string]string{"qty": "2"},
})
err = tx.Commit()
```

## Command line

`edgesyncctl` reads one local database.

```text
edgesyncctl status --db edge.db
edgesyncctl pending --db edge.db
edgesyncctl conflicts --db edge.db
```

`status` prints how many events are still pending and how many conflicts are open. `pending` lists those events. `conflicts` lists open review items.
