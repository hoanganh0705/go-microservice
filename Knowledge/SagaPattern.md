# Saga Pattern

## 1. What Is the Saga Pattern?

The **Saga Pattern** is a distributed transaction management pattern used to maintain data consistency across multiple independent services without relying on a single distributed database transaction.

In a microservices architecture, a business operation often requires multiple services to participate.

For example, when a customer places an order:

1. Order Service creates an order.
2. Payment Service processes payment.
3. Inventory Service reserves products.
4. Shipping Service schedules delivery.

Each service owns its own database and commits its own local transaction.

The problem is that these transactions cannot easily participate in one traditional ACID transaction.

What happens if payment succeeds but inventory reservation fails?

The system now has an inconsistent business state:

- Payment has been collected.
- Inventory has not been reserved.
- The order cannot be fulfilled.

The Saga Pattern solves this problem by dividing a distributed business transaction into a sequence of **local transactions**, each with a corresponding **compensating transaction**.

Instead of rolling back the entire distributed transaction at the database level, the system executes compensating business operations to undo the effects of previously completed steps.

### Key idea

> A Saga is a sequence of local transactions where each successful transaction has a corresponding compensating action that can be executed if a later transaction fails.

---

## 2. Why Do We Need the Saga Pattern?

### 2.1 Traditional ACID Transactions

In a monolithic application, multiple database operations can participate in one transaction.

```sql
BEGIN;

INSERT INTO orders (...);

UPDATE accounts
SET balance = balance - 100
WHERE id = 1;

UPDATE inventory
SET quantity = quantity - 1
WHERE product_id = 10;

COMMIT;
```

If any operation fails, the application can execute:

```sql
ROLLBACK;
```

The database guarantees atomicity:

- Either every operation succeeds.
- Or none of the operations are committed.

This works well when all relevant data belongs to the same transactional database.

### 2.2 The Microservices Problem

Consider an e-commerce application:

```text
                  Order Service
                       |
              -------------------
              |        |        |
          Payment  Inventory  Shipping
           Service   Service   Service
              |        |        |
           DB-A      DB-B      DB-C
```

Each service owns its database.

For example:

- Order Service owns `orders`.
- Payment Service owns `payments`.
- Inventory Service owns `products` and `reservations`.
- Shipping Service owns `shipments`.

A normal SQL transaction cannot atomically commit changes across all these independent databases.

One service cannot simply execute:

```sql
BEGIN;

-- Update Order Service database
-- Update Payment Service database
-- Update Inventory Service database
-- Update Shipping Service database

COMMIT;
```

This creates a distributed transaction problem.

One traditional solution is **Two-Phase Commit (2PC)**, but it introduces coordination overhead and availability trade-offs.

The Saga Pattern provides another approach: use independent local transactions and compensate for completed operations when necessary.

---

## 3. How Does the Saga Pattern Work?

Let's examine an order-processing workflow.

Suppose a customer purchases a laptop.

The business operation consists of four steps:

| Step | Service           | Local Transaction |
| ---- | ----------------- | ----------------- |
| T1   | Order Service     | Create order      |
| T2   | Payment Service   | Charge customer   |
| T3   | Inventory Service | Reserve laptop    |
| T4   | Shipping Service  | Schedule shipment |

Each transaction has a compensating transaction.

| Transaction           | Compensating Transaction |
| --------------------- | ------------------------ |
| T1: Create order      | C1: Cancel order         |
| T2: Charge payment    | C2: Refund payment       |
| T3: Reserve inventory | C3: Release inventory    |
| T4: Schedule shipment | C4: Cancel shipment      |

### 3.1 Successful Execution

```text
T1: Create Order
       |
       v
T2: Charge Payment
       |
       v
T3: Reserve Inventory
       |
       v
T4: Schedule Shipment
       |
       v
   SUCCESS
```

Every local transaction succeeds.

The order reaches the `CONFIRMED` state.

### 3.2 Failed Execution

Now imagine that inventory reservation fails.

```text
T1: Create Order       SUCCESS
       |
       v
T2: Charge Payment    SUCCESS
       |
       v
T3: Reserve Inventory FAILED
       |
       v
C2: Refund Payment    SUCCESS
       |
       v
C1: Cancel Order      SUCCESS
       |
       v
   COMPENSATED
```

Notice that we do not execute a traditional database rollback.

Instead:

1. We refund the customer's payment.
2. We cancel the previously created order.

The system eventually reaches a consistent business state.

### Important distinction

A compensating transaction does not necessarily restore the exact original database state.

For example, refunding a payment creates a new financial transaction. It does not erase the original charge.

This is why compensation is a business-level operation rather than a database-level rollback.

---

## 4. Two Types of Saga Implementation

There are two primary approaches:

1. Choreography-based Saga.
2. Orchestration-based Saga.

They solve the same problem but coordinate transactions differently.

---

# 5. Choreography-Based Saga

## 5.1 What Is Choreography?

In choreography-based Saga, services communicate through events.

There is no central coordinator controlling the entire workflow.

Each service:

1. Listens for an event.
2. Executes its local transaction.
3. Publishes an event describing the result.
4. Allows the next service to react.

Services coordinate through event subscriptions.

### Architecture

```text
              Order Service
                    |
                    | OrderCreated
                    v
              Message Broker
                    |
                    v
             Payment Service
                    |
                    | PaymentCompleted
                    v
              Message Broker
                    |
                    v
            Inventory Service
                    |
                    | InventoryReserved
                    v
              Message Broker
                    |
                    v
             Shipping Service
```

The message broker could be:

- RabbitMQ
- Apache Kafka
- NATS JetStream
- Apache Pulsar

### 5.2 Example Workflow

Suppose a customer places an order.

**Step 1: Order Service**

Creates an order and publishes:

```json
{
  "eventId": "evt-001",
  "eventType": "OrderCreated",
  "orderId": "order-123",
  "userId": "user-456",
  "amount": 500
}
```

**Step 2: Payment Service**

Consumes `OrderCreated`.

It processes the payment and publishes:

```json
{
  "eventId": "evt-002",
  "eventType": "PaymentCompleted",
  "orderId": "order-123",
  "paymentId": "payment-789"
}
```

**Step 3: Inventory Service**

Consumes `PaymentCompleted`.

It reserves the product and publishes:

```json
{
  "eventId": "evt-003",
  "eventType": "InventoryReserved",
  "orderId": "order-123",
  "productId": "product-101"
}
```

**Step 4: Shipping Service**

Consumes `InventoryReserved`.

It schedules delivery and publishes:

```json
{
  "eventId": "evt-004",
  "eventType": "ShipmentScheduled",
  "orderId": "order-123"
}
```

The workflow is complete.

### 5.3 What Happens When Something Fails?

Suppose inventory reservation fails.

Inventory Service publishes:

```json
{
  "eventId": "evt-005",
  "eventType": "InventoryReservationFailed",
  "orderId": "order-123",
  "reason": "OUT_OF_STOCK"
}
```

Payment Service listens for this event and initiates a refund.

After the refund succeeds, it publishes:

```json
{
  "eventId": "evt-006",
  "eventType": "PaymentRefunded",
  "orderId": "order-123"
}
```

Order Service listens for the refund event and cancels the order.

### 5.4 Advantages

- Loose coupling between services.
- No central orchestrator.
- Services independently own their business logic.
- Works naturally with event-driven architectures.
- Easy to add independent event subscribers.

### 5.5 Disadvantages

- Business workflows become difficult to understand across many services.
- Event dependencies can become complicated.
- Debugging distributed failures is harder.
- It can become difficult to determine which service is responsible for the overall workflow.
- Circular event dependencies may emerge.

### When to Use Choreography

Use choreography when:

- The workflow contains relatively few services.
- Services are naturally event-driven.
- Business logic is relatively straightforward.
- You want services to remain loosely coupled.

---

# 6. Orchestration-Based Saga

## 6.1 What Is Orchestration?

In orchestration-based Saga, a central component called the **Saga Orchestrator** coordinates the entire business transaction.

Instead of services independently deciding what happens next, the orchestrator explicitly controls the workflow.

It:

1. Starts the Saga.
2. Commands the relevant services.
3. Waits for their results.
4. Decides the next operation.
5. Initiates compensating transactions when necessary.
6. Tracks the overall Saga state.

### Architecture

```text
                  Client
                    |
                    v
              Order Service
                    |
                    v
              Saga Orchestrator
                    |
          -------------------------
          |           |           |
          v           v           v
       Payment     Inventory   Shipping
       Service      Service     Service
          |           |           |
          v           v           v
         DB-A        DB-B        DB-C
```

The orchestrator knows the complete workflow.

### 6.2 Example Workflow

Imagine the same order-processing operation.

The orchestrator executes:

```text
START SAGA
    |
    v
Create Order
    |
    v
Charge Payment
    |
    v
Reserve Inventory
    |
    v
Schedule Shipment
    |
    v
COMPLETE SAGA
```

If inventory reservation fails:

```text
START SAGA
    |
    v
Create Order
    |
    v
Charge Payment
    |
    v
Reserve Inventory
    |
    X FAILURE
    |
    v
Refund Payment
    |
    v
Cancel Order
    |
    v
COMPENSATED
```

The orchestrator explicitly knows which compensating operations must execute.

### 6.3 Example Saga State

The orchestrator might maintain a record like this:

```json
{
  "sagaId": "saga-123",
  "orderId": "order-456",
  "status": "RUNNING",
  "currentStep": "RESERVE_INVENTORY",
  "completedSteps": ["CREATE_ORDER", "CHARGE_PAYMENT"],
  "compensationSteps": ["REFUND_PAYMENT", "CANCEL_ORDER"]
}
```

This record is important because the orchestrator itself can crash.

When it restarts, it needs to know:

- Which Saga is running.
- Which operations succeeded.
- Which operation is currently executing.
- Whether compensation has started.
- Which compensations are still pending.

A production-grade orchestrator should persist its state rather than relying entirely on in-memory execution.

### 6.4 Advantages

- Centralized workflow visibility.
- Easier to understand complex business processes.
- Explicit failure handling.
- Easier to monitor Saga progress.
- More straightforward implementation of compensation sequences.

### 6.5 Disadvantages

- The orchestrator introduces additional infrastructure and complexity.
- It must be highly available and recoverable.
- Business workflow logic becomes concentrated in one component.
- Poorly designed orchestration can create tight coupling.

### When to Use Orchestration

Use orchestration when:

- The business workflow contains many steps.
- Multiple services participate.
- Compensation logic is complicated.
- You need centralized workflow monitoring.
- The business process requires explicit state management.

---

# 7. Choreography vs Orchestration

| Criteria            | Choreography                        | Orchestration                |
| ------------------- | ----------------------------------- | ---------------------------- |
| Coordination        | Events                              | Central orchestrator         |
| Central coordinator | No                                  | Yes                          |
| Coupling            | Event-based coupling                | Command/API-based coupling   |
| Workflow visibility | Distributed                         | Centralized                  |
| Debugging           | More difficult in complex workflows | Generally easier             |
| Complexity          | Can grow with event dependencies    | Concentrated in orchestrator |
| Failure handling    | Distributed among services          | Managed by orchestrator      |
| Best for            | Simple event-driven workflows       | Complex business workflows   |

### Architecture Comparison

**Choreography**

```text
Service A
   |
   v
 Event A
   |
   v
Service B
   |
   v
 Event B
   |
   v
Service C
```

**Orchestration**

```text
       Orchestrator
        /   |   \
       v    v    v
      A     B    C
```

### Which One Should You Choose?

Neither is universally better.

For a simple workflow involving two or three services, choreography might be sufficient.

For a complicated order-processing workflow involving payment, inventory, shipping, discounts, refunds, and customer notifications, orchestration often provides better visibility and control.

---

# 8. Important Saga Concepts

## 8.1 Compensating Transactions

A compensating transaction is a business operation that reverses or counteracts the effects of a previously completed transaction.

Examples:

| Original Transaction | Compensation       |
| -------------------- | ------------------ |
| Charge payment       | Refund payment     |
| Reserve inventory    | Release inventory  |
| Create order         | Cancel order       |
| Book hotel           | Cancel reservation |
| Create shipment      | Cancel shipment    |

Important characteristics:

- Compensation is not a database rollback.
- Compensation can fail.
- Compensation can be retried.
- Compensation may not restore the exact original state.
- Compensation must be designed around business rules.

For example, if a shipment has already been delivered, simply executing `CancelShipment` might no longer be valid.

The business may need to initiate a return instead.

## 8.2 Eventual Consistency

Saga generally provides **eventual consistency**, rather than immediate global consistency.

Consider this situation:

```text
10:00:00 - Order created
10:00:01 - Payment completed
10:00:02 - Inventory reservation failed
10:00:03 - Payment refund started
10:00:05 - Payment refunded
10:00:06 - Order cancelled
```

Between 10:00:01 and 10:00:05, the system temporarily contains a completed payment for an order that cannot be fulfilled.

This is not necessarily a bug.

It is an intermediate state in a distributed business transaction.

The system eventually reaches the correct state after compensation completes.

Therefore, applications must be designed to tolerate intermediate states.

## 8.3 Idempotency

Distributed systems can deliver messages more than once.

For example:

1. Payment Service receives a charge command.
2. It successfully charges the customer.
3. It crashes before acknowledging the message.
4. The broker redelivers the message.
5. Payment Service receives the same command again.

Without idempotency, the customer might be charged twice.

A common solution is to use an idempotency key.

```json
{
  "idempotencyKey": "charge-order-123",
  "orderId": "order-123",
  "amount": 500
}
```

The Payment Service stores the result associated with the key.

When the same operation arrives again, it returns the previously recorded result rather than charging the customer again.

A database uniqueness constraint can help enforce this guarantee.

```sql
CREATE TABLE payment_operations (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    status VARCHAR(30) NOT NULL
);
```

Important: The idempotency record and the business operation must be handled atomically within the service's local transaction.

## 8.4 Transactional Outbox Pattern

A common problem in event-driven Saga implementations is the dual-write problem.

Consider:

```typescript
await database.orders.create({
  data: order,
});

await messageBroker.publish({
  eventType: "OrderCreated",
  orderId: order.id,
});
```

What happens if:

- The database insert succeeds.
- The application crashes before publishing the event?

The order exists, but downstream services never receive `OrderCreated`.

The Transactional Outbox Pattern addresses this problem.

Instead of directly publishing the event, the application saves the event into an outbox table within the same database transaction as the business operation.

```sql
BEGIN;

INSERT INTO orders (id, status)
VALUES ('order-123', 'PENDING');

INSERT INTO outbox_events (
    id,
    event_type,
    payload,
    published_at
)
VALUES (
    'event-123',
    'OrderCreated',
    '{"orderId":"order-123"}',
    NULL
);

COMMIT;
```

A background publisher then:

1. Reads unpublished outbox events.
2. Publishes them to the message broker.
3. Marks them as published.

```text
             Order Service
                   |
                   v
             Database TX
              /        \
             v          v
          Orders    Outbox Events
                        |
                        v
                 Outbox Publisher
                        |
                        v
                  Message Broker
                        |
                        v
                 Other Services
```

If the publisher crashes after publishing but before marking the event as published, it might publish the event again.

Therefore, consumers must also support idempotent processing.

The Transactional Outbox Pattern is commonly used alongside choreography-based Saga implementations.

It can also be used in orchestration-based architectures.

## 8.5 Retry and Dead Letter Queues

A compensating operation can fail too.

For example:

```text
Inventory reservation fails
          |
          v
Refund payment
          |
          X Payment provider unavailable
```

What should happen?

A robust Saga implementation needs a recovery strategy.

Typical approaches include:

- Retry transient failures with exponential backoff.
- Use a maximum retry count.
- Persist failed operations.
- Send unrecoverable messages to a Dead Letter Queue (DLQ).
- Alert operators.
- Support manual recovery when necessary.

Never assume compensation will always succeed.

---

# 9. Saga State Machine

A Saga is naturally modeled as a state machine.

For an order-processing workflow:

| State               | Meaning                                        |
| ------------------- | ---------------------------------------------- |
| PENDING             | Saga has started                               |
| CREATING_ORDER      | Order creation is executing                    |
| PROCESSING_PAYMENT  | Payment is executing                           |
| RESERVING_INVENTORY | Inventory reservation is executing             |
| SCHEDULING_SHIPMENT | Shipment scheduling is executing               |
| COMPLETED           | All operations succeeded                       |
| COMPENSATING        | Compensation is executing                      |
| COMPENSATED         | Compensation completed                         |
| FAILED              | Saga could not complete successfully           |
| MANUAL_INTERVENTION | Automated recovery requires human intervention |

A simplified transition diagram:

```text
                 PENDING
                    |
                    v
              PROCESSING
               /       \
              v         v
          COMPLETED  COMPENSATING
                         |
                    -----------
                    |         |
                    v         v
               COMPENSATED  MANUAL
```

In production, each transition should be persisted.

You should also distinguish between:

- A business operation failing.
- A temporary infrastructure failure.
- A timeout where the actual operation outcome is unknown.
- A compensation failure.

These situations require different recovery strategies.

---

# 10. Implementing Saga in Practice

There is no requirement to use a particular messaging technology.

Saga is an architectural pattern, not a message broker.

You can implement it using:

| Technology     | Role                                          |
| -------------- | --------------------------------------------- |
| RabbitMQ       | Commands and events                           |
| Kafka          | Event streaming and event-driven coordination |
| NATS JetStream | Persistent messaging                          |
| PostgreSQL     | Saga state and transactional outbox           |
| Redis          | Supporting coordination or caching            |
| Temporal       | Durable workflow orchestration                |

### Example Technology Stack

For a NestJS microservices application:

```text
NestJS
  |
  +-- Order Service
  |     |
  |     +-- PostgreSQL
  |     +-- Outbox Table
  |
  +-- Payment Service
  |     |
  |     +-- PostgreSQL
  |
  +-- Inventory Service
  |     |
  |     +-- PostgreSQL
  |
  +-- Saga Orchestrator
        |
        +-- RabbitMQ
        |
        +-- Saga State
```

Possible responsibilities:

- NestJS: Service implementation.
- RabbitMQ: Message transport.
- PostgreSQL: Local transactions and Saga persistence.
- Transactional Outbox: Reliable event publication.
- Idempotency keys: Duplicate operation protection.

---

# 11. Saga Pattern vs Two-Phase Commit

These are two different approaches to distributed transaction management.

| Criteria                  | Saga                                       | Two-Phase Commit                                |
| ------------------------- | ------------------------------------------ | ----------------------------------------------- |
| Transaction model         | Multiple local transactions                | Distributed transaction                         |
| Coordination              | Orchestration or choreography              | Transaction coordinator                         |
| Rollback                  | Compensating transactions                  | Database rollback                               |
| Consistency               | Eventual consistency                       | Atomic commit semantics                         |
| Availability              | Can allow independent services to progress | Participants may be blocked during coordination |
| Coupling                  | Generally lower                            | Requires transactional participant support      |
| Long-running workflows    | Suitable                                   | Generally unsuitable                            |
| Implementation complexity | Business compensation complexity           | Transaction coordination complexity             |

### Two-Phase Commit Overview

2PC consists of two phases:

**Phase 1: Prepare**

The coordinator asks every participant whether it can commit.

```text
Coordinator
    |
    +---- Prepare ----> Database A
    |
    +---- Prepare ----> Database B
    |
    +---- Prepare ----> Database C
```

Each participant votes:

- YES: Ready to commit.
- NO: Cannot commit.

**Phase 2: Commit or Abort**

If every participant votes YES, the coordinator instructs everyone to commit.

Otherwise, it instructs everyone to abort.

2PC provides atomic commit semantics, but it introduces coordination and blocking concerns.

Saga instead accepts intermediate states and uses compensation to recover from failures.

Neither pattern is universally superior.

---

# 12. Common Mistakes When Implementing Saga

1. **Assuming compensation is equivalent to rollback.**

   A refund is not the same as deleting a payment record.

2. **Not implementing idempotency.**

   Duplicate messages can cause duplicate business operations.

3. **Not persisting Saga state.**

   A coordinator crash can leave workflows impossible to recover correctly.

4. **Ignoring the Transactional Outbox Pattern.**

   Database writes and message publication can become inconsistent.

5. **Assuming compensation cannot fail.**

   Compensation needs retries and recovery mechanisms.

6. **Using Saga for every operation.**

   If all data belongs to one database, a normal local database transaction is often simpler.

7. **Not accounting for unknown operation outcomes.**

   A timeout does not necessarily mean the operation failed. The payment provider might have successfully charged the customer even though your service never received its response.

8. **Allowing concurrent Saga operations to conflict.**

   Two workflows might attempt to reserve the same inventory. Use appropriate database constraints, locking, or reservation strategies.

9. **Not defining business states.**

   Applications should explicitly represent intermediate states such as `PENDING`, `PROCESSING`, `COMPENSATING`, and `CANCELLED`.

---

# 13. When Should You Use Saga?

| Scenario                                             | Saga Appropriate? |
| ---------------------------------------------------- | ----------------- |
| Order processing across multiple services            | Yes               |
| Payment + inventory + shipping                       | Yes               |
| Hotel booking involving multiple providers           | Yes               |
| Flight + hotel + car reservation                     | Yes               |
| Multiple operations within one PostgreSQL database   | Usually no        |
| Simple CRUD operation                                | No                |
| Long-running business workflow                       | Yes               |
| Distributed transaction across independent databases | Potentially       |

### Decision Checklist

Before implementing Saga, ask:

- [ ] Does the business operation involve multiple independent services?
- [ ] Does each service own its own database?
- [ ] Can a failure occur after some services have committed?
- [ ] Can completed operations be compensated?
- [ ] Can the business tolerate temporary inconsistency?
- [ ] Can Saga progress be persisted and recovered?
- [ ] Are retries and idempotency implemented?

If these requirements apply, Saga is worth considering.

---

# 14. Final Mental Model

Remember these distinctions:

| Concept                  | Responsibility                                                 |
| ------------------------ | -------------------------------------------------------------- |
| Saga Pattern             | Coordinates a distributed business transaction                 |
| Choreography             | Services coordinate through events                             |
| Orchestration            | A central component coordinates services                       |
| Compensating Transaction | Counteracts a previously completed operation                   |
| Eventual Consistency     | Allows temporary inconsistency before convergence              |
| Idempotency              | Prevents duplicate operations from producing duplicate effects |
| Transactional Outbox     | Reliably connects database commits with event publication      |
| Message Broker           | Transports messages between services                           |
| Saga State Machine       | Tracks workflow progress and transitions                       |

**The most important takeaway:**

Saga does not make multiple independent database transactions behave like one ACID transaction.

Instead, it provides a way to manage a distributed business process through local transactions, compensating actions, and eventual consistency.

Think of it this way:

- ACID transaction: All operations commit together or roll back together.
- Saga: Operations commit independently, and the system compensates for completed operations if the overall business process cannot succeed.

---

# 15. Further Reading

- [Microservices.io – Saga Pattern](https://microservices.io/patterns/data/saga.html)
- [Microservices.io – Transactional Outbox](https://microservices.io/patterns/data/transactional-outbox.html)
- [AWS Prescriptive Guidance – Saga Pattern](https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/saga.html)
- [Microsoft – Saga distributed transactions pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/saga)
- [Temporal Documentation](https://docs.temporal.io/)

## Suggested Learning Order

1. Understand distributed transactions and why traditional ACID transactions cannot simply span independent service databases.
2. Understand local transactions and compensating transactions.
3. Implement a simple choreography-based Saga.
4. Implement an orchestration-based Saga.
5. Add idempotency and retry handling.
6. Implement the Transactional Outbox Pattern.
7. Handle coordinator crashes, timeouts, and recovery.
8. Build a complete order-processing workflow.

**Recommended practical project:** Build an order-processing Saga with NestJS, PostgreSQL, and RabbitMQ. Implement both choreography and orchestration so you can compare the architectural trade-offs firsthand.
