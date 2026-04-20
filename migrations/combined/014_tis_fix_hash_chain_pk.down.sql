-- Revert TIS hash-chain PK fixes (destructive — data loss on row_id)

ALTER TABLE tis.hsm_ceremonies DROP CONSTRAINT IF EXISTS hsm_ceremonies_id_version_unique;
ALTER TABLE tis.hsm_ceremonies DROP COLUMN IF EXISTS updated_at;
ALTER TABLE tis.hsm_ceremonies DROP COLUMN IF EXISTS row_id;
ALTER TABLE tis.hsm_ceremonies ADD PRIMARY KEY (id);

ALTER TABLE tis.revocations DROP CONSTRAINT IF EXISTS revocations_id_version_unique;
ALTER TABLE tis.revocations DROP COLUMN IF EXISTS updated_at;
ALTER TABLE tis.revocations DROP COLUMN IF EXISTS row_id;
ALTER TABLE tis.revocations ADD PRIMARY KEY (id);

ALTER TABLE tis.identities DROP CONSTRAINT IF EXISTS identities_id_version_unique;
ALTER TABLE tis.identities DROP COLUMN IF EXISTS updated_at;
ALTER TABLE tis.identities DROP COLUMN IF EXISTS row_id;
ALTER TABLE tis.identities ADD PRIMARY KEY (id);

ALTER TABLE tis.tenants DROP CONSTRAINT IF EXISTS tenants_id_version_unique;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS updated_at;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS row_id;
ALTER TABLE tis.tenants ADD PRIMARY KEY (id);
ALTER TABLE tis.tenants ADD CONSTRAINT tenants_msp_id_key UNIQUE (msp_id);
