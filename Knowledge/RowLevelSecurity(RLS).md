Row-Level Security (RLS) in PostgreSQL

1. What is Row-Level Security?

Row-Level Security (RLS) is a PostgreSQL security feature that controls which rows a database role can access or modify.

Normally, developers must explicitly filter records using:

```sql
SELECT *
FROM projects
WHERE tenant_id = 1;
```

However, developers may accidentally forget the WHERE condition:

```
SELECT * FROM projects;
```

Without RLS, this query can return records belonging to every tenant.

With RLS, PostgreSQL automatically enforces predefined security policies, even when developers forget to include tenant filters.

**Core idea:** Move part of the data isolation responsibility from application code into the database.

## **2. Why RLS Matters in Multi-Tenant SaaS**

Consider three tenants sharing one database table:

| Tenant    | tenant_id |
| --------- | --------- |
| Google    | 1         |
| Microsoft | 2         |
| Amazon    | 3         |

Without RLS:

```
SELECT * FROM projects;
```

Returns all tenants' records.

With RLS, PostgreSQL automatically restricts returned rows according to the current tenant context.

## **3. How RLS Works**

### **Step 1: Enable RLS**

```
ALTER TABLE projects
ENABLE ROW LEVEL SECURITY;
```

If RLS is enabled but no applicable policy exists, ordinary roles cannot access rows through normal queries. This is called **default deny**.

Exceptions:

- Superusers bypass RLS.
- Roles with BYPASSRLS bypass RLS.
- Table owners normally bypass RLS unless FORCE ROW LEVEL SECURITY is enabled.

### **Step 2: Create an RLS Policy**

```
CREATE POLICY tenant_isolation
ON projects
USING (
    tenant_id =
    current_setting('app.current_tenant_id')::BIGINT
);
```

| Component         | Responsibility                                 |
| ----------------- | ---------------------------------------------- |
| CREATE POLICY     | Defines a security policy                      |
| tenant_isolation  | Policy name                                    |
| ON projects       | Target table                                   |
| USING             | Determines which existing rows can be accessed |
| current_setting() | Retrieves a PostgreSQL configuration setting   |

### **Step 3: Set the Current Tenant**

```
SET app.current_tenant_id = '1';

SELECT * FROM projects;
```

Only tenant 1's records are returned.

Change the context:

```
SET app.current_tenant_id = '2';

SELECT * FROM projects;
```

Only tenant 2's records are returned.

**Important:** PostgreSQL automatically enforces the policy without requiring an explicit WHERE tenant_id condition.

## **4. USING vs WITH CHECK**

These are two fundamental expressions in PostgreSQL RLS.

| Expression | Responsibility                                           |
| ---------- | -------------------------------------------------------- |
| USING      | Controls which existing rows can be accessed or targeted |
| WITH CHECK | Validates inserted or updated row values                 |

Example:

```
CREATE POLICY tenant_isolation
ON projects
FOR ALL
USING (
    tenant_id =
    current_setting(
        'app.current_tenant_id',
        true
    )::BIGINT
)
WITH CHECK (
    tenant_id =
    current_setting(
        'app.current_tenant_id',
        true
    )::BIGINT
);
```

`FOR ALL` applies the policy to SELECT, INSERT, UPDATE and DELETE.

- **SELECT:** Only authorized tenant rows are visible.
- **UPDATE:** Only authorized tenant rows can be modified.
- **DELETE:** Only authorized tenant rows can be deleted.
- **INSERT:** New rows must belong to the current tenant.

## **5. RLS in Backend Architecture**

Consider a NestJS + PostgreSQL + Drizzle application.

Typical request lifecycle:

1. Client sends HTTP request.
2. Authentication Guard verifies JWT.
3. Backend identifies the authenticated user.
4. Backend resolves the authorized tenant ID.
5. Backend starts a database transaction.
6. Backend sets transaction-local tenant context.
7. Backend executes database queries.
8. PostgreSQL automatically enforces RLS.
9. Transaction commits or rolls back.

### **5.1 PostgreSQL Implementation**

```
ALTER TABLE projects
ENABLE ROW LEVEL SECURITY;

ALTER TABLE projects
FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation
ON projects
FOR ALL
USING (
    tenant_id =
    current_setting(
        'app.current_tenant_id',
        true
    )::BIGINT
)
WITH CHECK (
    tenant_id =
    current_setting(
        'app.current_tenant_id',
        true
    )::BIGINT
);
```

- `FORCE ROW LEVEL SECURITY`: Makes the table owner subject to RLS policies during ordinary operations.
- `current_setting(..., true)`: Returns NULL if the setting doesn't exist instead of throwing an error. The comparison then does not evaluate to true, denying access under this policy.

### **5.2 Set Tenant Context Inside a Transaction**

```
BEGIN;

SELECT set_config(
    'app.current_tenant_id',
    '1',
    true
);

SELECT * FROM projects;

COMMIT;
```

The third argument of `set_config()` is `true`, meaning the setting is transaction-local.

This is important when using connection pooling.

### **5.3 NestJS + Drizzle Example**

Illustrative implementation:

```
async findAll(tenantId: number) {
    return this.db.transaction(async (tx) => {
        await tx.execute(sql`
            SELECT set_config(
                'app.current_tenant_id',
                ${String(tenantId)},
                true
            )
        `);

        return tx.select()
            .from(projects);
    });
}
```

Explanation:

- `tenantId` comes from authenticated server-side context.
- `tx` represents the current database transaction.
- `set_config()` establishes the tenant context.
- The SELECT query doesn't require an explicit tenant filter because RLS enforces it.

The exact execution syntax can vary depending on the Drizzle driver.

## **6. RLS vs Application-Level Filtering**

### **Without RLS**

```
async findAll(tenantId: number) {
    return this.db
        .select()
        .from(projects)
        .where(eq(projects.tenantId, tenantId));
}
```

Every relevant query must correctly include the tenant condition.

A developer can accidentally forget it.

### **With RLS**

```
async findAll(tenantId: number) {
    return this.db.transaction(async (tx) => {
        await tx.execute(sql`
            SELECT set_config(
                'app.current_tenant_id',
                ${String(tenantId)},
                true
            )
        `);

        return tx.select().from(projects);
    });
}
```

PostgreSQL automatically enforces tenant isolation.

**Important:** RLS doesn't eliminate the need for WHERE conditions. It eliminates reliance on WHERE tenant_id as the sole security boundary.

## **7. Security Considerations**

### **7.1 Never Trust tenant_id From the Client**

Bad:

```
GET /api/projects?tenant_id=2
```

A client must not be able to access another tenant simply by changing a query parameter.

Instead:

1. Authenticate the user.
2. Verify tenant membership.
3. Derive tenant ID from trusted server-side context.
4. Set the database tenant context using that verified value.

### **7.2 RLS Is Not Authentication**

A custom PostgreSQL setting such as `app.current_tenant_id` is not an authentication mechanism.

A role capable of executing arbitrary SQL can generally change this setting.

Never trust a tenant ID supplied directly by an untrusted caller.

### **7.3 Database Privileges**

RLS does not replace PostgreSQL GRANT privileges.

Avoid giving the application database role:

- SUPERUSER
- BYPASSRLS
- Unnecessary ownership privileges

Follow the principle of least privilege.

### **7.4 Multiple Policies**

PostgreSQL supports:

- **Permissive policies:** Combined using OR.
- **Restrictive policies:** Combined using AND.

At least one applicable permissive policy must allow access.

Adding another permissive policy can unintentionally broaden access.

### **7.5 Testing**

Always test using the actual restricted application database role.

Testing as a superuser can be misleading because superusers bypass RLS.

## **8. RLS and Connection Pooling**

Connection pooling allows multiple requests to reuse database connections.

Potential problem:

If tenant context is set at the session level, it can persist when a connection is reused.

Use transaction-local settings instead:

```
BEGIN;

SELECT set_config(
    'app.current_tenant_id',
    '1',
    true
);

SELECT * FROM projects;

COMMIT;
```

When the transaction ends, the local setting is reset.

**Rule:** Set tenant context and execute tenant-specific queries inside the same transaction, using the same transaction connection.

## **9. RLS vs Authentication vs Authorization**

| Mechanism      | Responsibility                                      |
| -------------- | --------------------------------------------------- |
| Authentication | Who is making the request?                          |
| Authorization  | Is the user allowed to perform this operation?      |
| RLS            | Which database rows can this role access or modify? |

These mechanisms complement each other. RLS does not replace application-level authorization.

## **10. Practical Multi-Tenant Request Flow**

```
HTTP Request
     |
     v
JWT Authentication
     |
     v
Resolve Authorized Tenant
     |
     v
Start Database Transaction
     |
     v
SET LOCAL Tenant Context
     |
     v
Execute Database Queries
     |
     v
PostgreSQL RLS Enforcement
     |
     v
Return Authorized Data
     |
     v
Commit / Rollback
```

## **11. Key Takeaways**

1. RLS stands for Row-Level Security.
2. It controls access to individual database rows.
3. `ENABLE ROW LEVEL SECURITY` activates RLS.
4. `CREATE POLICY` defines access rules.
5. `USING` controls access to existing rows.
6. `WITH CHECK` validates inserted and updated row values.
7. `current_setting()` retrieves the current tenant context.
8. `set_config()` establishes tenant context.
9. Transaction-local settings help prevent tenant context leakage across reused connections.
10. RLS provides defense in depth but does not replace authentication or authorization.
11. Superusers and roles with BYPASSRLS bypass RLS.
12. Always test using the actual restricted application database role.

## **12. Further Learning**

- PostgreSQL Connection Pooling (PgBouncer)
- Transaction Isolation Levels
- PostgreSQL MVCC
- Database Roles and Privileges
- Permissive vs Restrictive RLS Policies
- Composite Foreign Keys for Tenant Isolation
- Tenant-Aware Redis and Background Jobs
- Database Migrations in Multi-Tenant Systems
