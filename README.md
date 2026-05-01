# Fabric-X Chaincode Migration Prep

Small Go proof project for the LFDT Fabric-X chaincode support application.

It does not claim that classic Fabric chaincode runs unchanged on Fabric-X. It shows a narrower migration boundary:

- asset business logic can be written against a small state interface
- a classic shim-style adapter can execute that logic against `GetState` / `PutState`
- a Fabric-X-style proposal adapter can collect the same writes as a read/write-set candidate

## Why this exists

The LFDT project asks how existing Fabric Go chaincode can move toward Fabric-X. Fabric-X changes the runtime/programming model, so the useful first proof is to separate portable business logic from classic Fabric shim assumptions.

## Run

```bash
go test ./...
```

## Current scope

Implemented:

- in-memory state store
- small asset-transfer style contract
- classic shim-like adapter
- Fabric-X proposal/read-write-set adapter
- tests for duplicate asset handling and adapter behavior

Not implemented:

- real Fabric peer lifecycle
- real Fabric-X network submission
- endorsement signatures
- MVCC/version validation

