-- Tenant Contacts and Addresses
-- Separate, non-hash-chained tables for FK-referential contact data.
-- These reference the business UUID (id) of the tenant, not the hash-chained row.

-- ---------------------------------------------------------------------------
-- Contacts
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.tenant_contacts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    contact_type    VARCHAR(16) NOT NULL DEFAULT 'TECHNICAL',
    name            VARCHAR(256) NOT NULL,
    email           VARCHAR(256) NOT NULL,
    phone           VARCHAR(32),
    verified        BOOLEAN NOT NULL DEFAULT false,
    verified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE tis.tenant_contacts IS
    'Non-hash-chained contact directory. FK target is the business tenant.id.';

CREATE INDEX IF NOT EXISTS idx_tenant_contacts_tenant ON tis.tenant_contacts(tenant_id, contact_type);
CREATE INDEX IF NOT EXISTS idx_tenant_contacts_email ON tis.tenant_contacts(email);

-- ---------------------------------------------------------------------------
-- Addresses
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.tenant_addresses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    address_type    VARCHAR(16) NOT NULL DEFAULT 'REGISTERED',
    street          VARCHAR(256) NOT NULL,
    city            VARCHAR(128) NOT NULL,
    province        VARCHAR(128),
    postal_code     VARCHAR(16),
    country_code    VARCHAR(2) NOT NULL DEFAULT 'ZW',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tenant_addresses_tenant ON tis.tenant_addresses(tenant_id, address_type);
CREATE INDEX IF NOT EXISTS idx_tenant_addresses_country ON tis.tenant_addresses(country_code);
