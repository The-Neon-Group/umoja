# Civic Compliance Proof of Concept

Architectural proof and foundation for a CRDT-based synchronizing personal data system with a central authoritative merge point that remains in compliance with local municipal rules.


## Features

- API built using Go Language
- Conflict-free Replicated Data Type foundation for synchronizing data with a central authority
- Local-first model paired with whole-document encryption on a central database at rest; server decrypts documents in order to merge
- Retry queue prevents failures when central database is unreachable
- JSON views and binary sync endpoints share one central store
- Central payloads are encrypted at rest with `UMOJA_KEY`


## Documentation

### How to Start the Server

Run the following from the terminal in the root directory:
`go run ./web` 

### Endpoints

<details>
  <summary>GET    /residents</summary>
  
  ```
  listResidentsJSON
  └─▶ crdtsync.Store.List
        ├─▶ LocalStore.List
        ├─▶ decrypt each payload
        └─▶ crdt.LoadResidentDoc
  └─▶ docToResident
        └─▶ dto.Resident JSON
  ```
</details> 
<details>
  <summary>GET    /residents/:id </summary>

  ```
  getResidentJSON
  └─▶ Store.Get
        └─▶ decrypt
  └─▶ crdt.LoadResidentDoc
  └─▶ AsMap
  └─▶ JSON
  ```
</details>
<details>
  <summary>POST   /sync/resident/:id</summary>

  ```
  pushHandler
  └─▶ crdtsync.Store.Merge(ctx, id, incomingPlaintext)

  Store.Merge:
    1. local.Get(id)
       ├─ sql.ErrNoRows:
       │    saveMerged(id, incomingPlaintext)
       └─ other error: return error
    2. if cipher != nil:
          existingPlain = cipher.Open(existing.Payload)
    3. doc = crdt.LoadResidentDoc(existingPlain)
    4. doc.Merge(incomingPlaintext)
    5. saveMerged(id, doc.Bytes())
  
  saveMerged:
    if cipher != nil:
        stored = cipher.Seal(plaintext)
    else:
        stored = plaintext
  
    local.Save(Record{ID: id, Payload: stored})
  
    return Record{ID: id, Payload: plaintext}
  ```
</details>
<details>
  <summary>GET    /sync/resident/:id</summary>

  ```
  pullHandler
    └─▶ crdtsync.Store.Get
          └─▶ storage.LocalStore.Get
                └─▶ decrypt if cipher != nil
                      └─▶ return plaintext Automerge bytes
  ```
</details>

### Current Runtime Architecture

```
┌──────────────────────────────┐
│        cmd/shard             │
│  local shard/device binary   │
│                              │
│  crdt.ResidentDoc            │
│      ↓                       │
│  storage.Router.Save         │
│      ├─▶ LocalStore          │  shard.db, plaintext Automerge payloads
│      ├─▶ RemoteStore.Save    │  POST /sync/resident/:id
│      └─▶ SyncQueue.Enqueue   │  on remote failure, synced_at = NULL
│                              │
│  RemoteStore.OnMerged        │
│      └─▶ LocalStore.Save     │  writes merged response back to shard
└──────────────┬───────────────┘
               │ HTTP POST / GET
               │ application/octet-stream
               ▼
┌──────────────────────────────┐
│            web               │
│   central merge/API server   │
│                              │
│  web/main.go                 │
│      ├─ storage.LocalStore   │  central.db
│      ├─ crypto.Cipher        │  optional UMOJA_KEY
│      └─ crdtsync.Store       │
│                              │
│  web/router.go               │
│      ├─ POST /sync/resident/:id
│      ├─ GET  /sync/resident/:id
│      ├─ GET  /residents
│      └─ GET  /residents/:id  │
└──────────────┬───────────────┘
               │
               ▼
┌──────────────────────────────┐
│ central.db / SQLite          │
│ records.payload:             │
│   ciphertext if UMOJA_KEY    │
│   plaintext otherwise        │
└──────────────────────────────┘
```

### Current File Structure

```
umoja/
├── go.mod                          module theneon.group/umoja
├── go.sum
├── README.md
│
├── cmd/
│   └── shard/
│       └── main.go                 local shard/device binary
│
├── crdt/
│   └── resident.go                 Automerge ResidentDoc wrapper
│
├── storage/
│   ├── record.go                   Record, Store interface
│   ├── local.go                    SQLite LocalStore
│   ├── remote.go                   RemoteStore + OnMerged callback
│   ├── router.go                   Router, Meta, Policy, circuit breaker
│   ├── queue.go                    SyncQueue, Enqueuer
│   ├── router_test.go              unit tests for Router policy
│   └── integration_test.go         offline/reconnect + convergence tests
│
├── internal/
│   └── crypto/
│       └── crypto.go               AES-256-GCM Cipher
│
├── crdtsync/
│   ├── store.go                    central CRDT store + encryption boundary
│   └── store_test.go               encryption/merge tests
│
└── web/
    ├── main.go                     central server wiring
    ├── router.go                   routes + push/pull handlers
    ├── handlers.go                 JSON handlers
    ├── router_test.go              HTTP-level CRDT tests
    └── dto/
        └── resident.go             JSON Resident DTO
```

## Umoja (Unity)

> To strive for and maintain unity in the *family*, *community*, *nation*, and *[human] race*.

### Vocabulary

**Community** the network of relationships between stakeholders

**Company** a commercial business located at a property in the community.

**Family** a group of people related to one another by blood or marriage

**Nation** allegiences to organizations, individuals, or commonwealths.

**Person** a resident, owner, or visitor of a community that is a member of the human race.

**Property** a parcel of land that is zoned for a use and possibly occupied in a community.

**Stakeholder** a person, property, or company with an interest or concern in the success of a community.


## Encryption Key
> **UMOJA_KEY**: `cf8524445a7444dcaf98555592c1fb32dc500941f803e6c827649134dbfd13fe`
