BEGIN;

-- Migration: 055_fix_rls_policies
-- Description: Replace permissive USING (true) RLS policies with role-based predicates.
-- Standards: ISO/IEC 27001 — strict access control

-- Fix regulatory_webhooks_select_auditor
DROP POLICY IF EXISTS regulatory_webhooks_select_auditor ON shared.regulatory_webhook_subscriptions;
CREATE POLICY regulatory_webhooks_select_auditor ON shared.regulatory_webhook_subscriptions
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix orderer_checkpoints_select_auditor
DROP POLICY IF EXISTS orderer_checkpoints_select_auditor ON orderer.checkpoints;
CREATE POLICY orderer_checkpoints_select_auditor ON orderer.checkpoints
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix compliance_rules_select_auditor
DROP POLICY IF EXISTS compliance_rules_select_auditor ON compliance.compliance_rules;
CREATE POLICY compliance_rules_select_auditor ON compliance.compliance_rules
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix compliance_reports_select_auditor
DROP POLICY IF EXISTS compliance_reports_select_auditor ON compliance.reports;
CREATE POLICY compliance_reports_select_auditor ON compliance.reports
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix compliance_attestations_select_auditor
DROP POLICY IF EXISTS compliance_attestations_select_auditor ON compliance.attestations;
CREATE POLICY compliance_attestations_select_auditor ON compliance.attestations
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix compliance_anomalies_select_auditor
DROP POLICY IF EXISTS compliance_anomalies_select_auditor ON compliance.anomalies;
CREATE POLICY compliance_anomalies_select_auditor ON compliance.anomalies
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix compliance_submissions_select_auditor
DROP POLICY IF EXISTS compliance_submissions_select_auditor ON compliance.regulatory_submissions;
CREATE POLICY compliance_submissions_select_auditor ON compliance.regulatory_submissions
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix factory_organizations_select_auditor
DROP POLICY IF EXISTS factory_organizations_select_auditor ON factory.organizations;
CREATE POLICY factory_organizations_select_auditor ON factory.organizations
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix factory_channels_select_auditor
DROP POLICY IF EXISTS factory_channels_select_auditor ON factory.channels;
CREATE POLICY factory_channels_select_auditor ON factory.channels
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix factory_orderer_nodes_select_auditor
DROP POLICY IF EXISTS factory_orderer_nodes_select_auditor ON factory.orderer_nodes;
CREATE POLICY factory_orderer_nodes_select_auditor ON factory.orderer_nodes
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix factory_peer_nodes_select_auditor
DROP POLICY IF EXISTS factory_peer_nodes_select_auditor ON factory.peer_nodes;
CREATE POLICY factory_peer_nodes_select_auditor ON factory.peer_nodes
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix factory_ca_servers_select_auditor
DROP POLICY IF EXISTS factory_ca_servers_select_auditor ON factory.ca_servers;
CREATE POLICY factory_ca_servers_select_auditor ON factory.ca_servers
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix tis_tenants_select_auditor
DROP POLICY IF EXISTS tis_tenants_select_auditor ON tis.tenants;
CREATE POLICY tis_tenants_select_auditor ON tis.tenants
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix tis_identities_select_auditor
DROP POLICY IF EXISTS tis_identities_select_auditor ON tis.identities;
CREATE POLICY tis_identities_select_auditor ON tis.identities
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix tis_certificate_requests_select_auditor
DROP POLICY IF EXISTS tis_certificate_requests_select_auditor ON tis.certificate_requests;
CREATE POLICY tis_certificate_requests_select_auditor ON tis.certificate_requests
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix tis_revocation_events_select_auditor
DROP POLICY IF EXISTS tis_revocation_events_select_auditor ON tis.revocation_events;
CREATE POLICY tis_revocation_events_select_auditor ON tis.revocation_events
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

-- Fix shared_audit_logs_select_auditor
DROP POLICY IF EXISTS shared_audit_logs_select_auditor ON shared.audit_log;
CREATE POLICY shared_audit_logs_select_auditor ON shared.audit_log
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

-- Fix shared_idempotency_keys_select_auditor
DROP POLICY IF EXISTS shared_idempotency_keys_select_auditor ON shared.idempotency_keys;
CREATE POLICY shared_idempotency_keys_select_auditor ON shared.idempotency_keys
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

COMMIT;
