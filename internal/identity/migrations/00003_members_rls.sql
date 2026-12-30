-- +goose Up
ALTER TABLE members ENABLE ROW LEVEL SECURITY;
<<<<<<< HEAD
ALTER TABLE members FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON members
    USING (tenant_id = current_setting('app.tenant_id')::uuid)
    WITH CHECK (tenant_id = current_setting('app.tenant_id')::uuid);
=======
ALTER TABLE members FORCE ROW LEVEL SECURITY; -- we need to force RLS because when we enable RLS normal application roles is subject to RLS but table owner is not. We want to make sure that even table owner is subject to RLS. Eventhough we force RLS, the superuser and BYPASSRLS roles are still not subject to RLS. So we need to make sure that the application roles are not superuser or BYPASSRLS.

CREATE POLICY tenant_isolation ON members
    USING (tenant_id = current_setting('app.tenant_id')::uuid) -- this is the condition that will be applied to all queries on the members table. It ensures that only rows with a tenant_id matching the current tenant_id setting are visible to the user.
    WITH CHECK (tenant_id = current_setting('app.tenant_id')::uuid); -- with check is different from using because it is applied to INSERT and UPDATE statements. It ensures that any new rows inserted or updated in the members table have a tenant_id matching the current tenant_id setting.

>>>>>>> origin/main

-- +goose Down
DROP POLICY tenant_isolation ON members;
ALTER TABLE members NO FORCE ROW LEVEL SECURITY;
<<<<<<< HEAD
ALTER TABLE members DISABLE ROW LEVEL SECURITY;
=======
ALTER TABLE members DISABLE ROW LEVEL SECURITY;
>>>>>>> origin/main
