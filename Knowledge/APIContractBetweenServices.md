# Contract-First Development (Protobuf + Buf)

## 1. The Problem: JSON Written by Hand

When two microservices communicate, they must agree on the structure of exchanged messages.

For example, Identity sends:

```json
{
  "user_id": "123",
  "email": "anh@example.com"
}
```

If Notification expects `userId` instead of `user_id`, communication may fail.

**Problems:**

- Each service maintains its own struct.
- Developers must manually keep structures synchronized.
- Changes can introduce bugs that are only discovered in production.
- Client and server code is duplicated.

## 2. The Solution: Contract First

Define the message structure **once** in a `.proto` file, then generate code for both services.

Example:

```protobuf
syntax = "proto3";

package identity;

message UserRegistered {
    string user_id = 1;
    string email = 2;
}
```

Both services generate and use Go types from this same contract.

## 3. Key Technologies

| Technology                  | Responsibility                                                             |
| --------------------------- | -------------------------------------------------------------------------- |
| Protocol Buffers (Protobuf) | Defines message structures and service interfaces.                         |
| Buf                         | Lints, generates code, manages dependencies, and detects breaking changes. |
| gRPC                        | Enables RPC communication using Protobuf contracts.                        |

## 4. Benefits

- **Single source of truth:** Both services follow the same contract.
- **Consistency:** Generated code prevents manually maintained structs from drifting apart.
- **Early detection:** Buf can detect incompatible changes before merging.
- **Less boilerplate:** Client and server code can be generated automatically.

## Key Takeaway

Instead of manually maintaining matching JSON structures across services, define a shared contract once and use code generation to enforce consistency.

**Protobuf = Contract definition**

**Buf = Contract tooling**

**gRPC = Communication framework**
