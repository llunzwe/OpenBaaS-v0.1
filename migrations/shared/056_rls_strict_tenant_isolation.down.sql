BEGIN;

-- Migration: 056_rls_strict_tenant_isolation
-- Down: Revert to permissive current_setting with empty-string fallback

DROP FUNCTION IF EXISTS app.current_tenant_id();

DROP POLICY IF EXISTS compliance_rules_tenant_isolation ON compliance.compliance_rules;
CREATE POLICY compliance_rules_tenant_isolation ON compliance.compliance_rules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS reports_tenant_isolation ON compliance.reports;
CREATE POLICY reports_tenant_isolation ON compliance.reports
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS attestations_tenant_isolation ON compliance.attestations;
CREATE POLICY attestations_tenant_isolation ON compliance.attestations
    FOR ALL USING (report_id IN ( SELECT id FROM compliance.reports WHERE tenant_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS anomalies_tenant_isolation ON compliance.anomalies;
CREATE POLICY anomalies_tenant_isolation ON compliance.anomalies
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS regulatory_submissions_tenant_isolation ON compliance.regulatory_submissions;
CREATE POLICY regulatory_submissions_tenant_isolation ON compliance.regulatory_submissions
    FOR ALL USING (report_id IN ( SELECT id FROM compliance.reports WHERE tenant_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS reports_current_tenant_isolation ON compliance.reports_current;
CREATE POLICY reports_current_tenant_isolation ON compliance.reports_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS organizations_tenant_isolation ON factory.organizations;
CREATE POLICY organizations_tenant_isolation ON factory.organizations
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS channel_members_tenant_isolation ON factory.channel_members;
CREATE POLICY channel_members_tenant_isolation ON factory.channel_members
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS join_requests_tenant_isolation ON factory.channel_join_requests;
CREATE POLICY join_requests_tenant_isolation ON factory.channel_join_requests
    FOR ALL USING (requester_msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS msp_configs_tenant_isolation ON factory.msp_configs;
CREATE POLICY msp_configs_tenant_isolation ON factory.msp_configs
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS tls_ca_tenant_isolation ON factory.tls_ca_certificates;
CREATE POLICY tls_ca_tenant_isolation ON factory.tls_ca_certificates
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS idempotency_keys_tenant_isolation ON shared.idempotency_keys;
CREATE POLICY idempotency_keys_tenant_isolation ON shared.idempotency_keys
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS saga_state_tenant_isolation ON shared.saga_state;
CREATE POLICY saga_state_tenant_isolation ON shared.saga_state
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS scheduled_jobs_tenant_isolation ON shared.scheduled_jobs;
CREATE POLICY scheduled_jobs_tenant_isolation ON shared.scheduled_jobs
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS notification_queue_tenant_isolation ON shared.notification_queue;
CREATE POLICY notification_queue_tenant_isolation ON shared.notification_queue
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS webhook_subscriptions_tenant_isolation ON shared.webhook_subscriptions;
CREATE POLICY webhook_subscriptions_tenant_isolation ON shared.webhook_subscriptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS api_request_log_tenant_isolation ON shared.api_request_log;
CREATE POLICY api_request_log_tenant_isolation ON shared.api_request_log
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS billing_events_tenant_isolation ON shared.billing_events;
CREATE POLICY billing_events_tenant_isolation ON shared.billing_events
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS data_retention_policies_tenant_isolation ON shared.data_retention_policies;
CREATE POLICY data_retention_policies_tenant_isolation ON shared.data_retention_policies
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS audit_log_tenant_isolation ON shared.audit_log;
CREATE POLICY audit_log_tenant_isolation ON shared.audit_log
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS sboms_tenant_isolation ON clm.sboms;
CREATE POLICY sboms_tenant_isolation ON clm.sboms
    FOR ALL USING (package_id IN ( SELECT id FROM clm.packages WHERE tenant_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS chaincode_definitions_tenant_isolation ON clm.chaincode_definitions;
CREATE POLICY chaincode_definitions_tenant_isolation ON clm.chaincode_definitions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS chaincode_collections_tenant_isolation ON clm.chaincode_collections;
CREATE POLICY chaincode_collections_tenant_isolation ON clm.chaincode_collections
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS chaincode_approval_tenant_isolation ON clm.chaincode_approval_status;
CREATE POLICY chaincode_approval_tenant_isolation ON clm.chaincode_approval_status
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS chaincode_builds_tenant_isolation ON clm.chaincode_builds;
CREATE POLICY chaincode_builds_tenant_isolation ON clm.chaincode_builds
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS validation_params_tenant_isolation ON clm.validation_parameters;
CREATE POLICY validation_params_tenant_isolation ON clm.validation_parameters
    FOR ALL USING (deployment_id IN (SELECT id FROM clm.deployments_current WHERE tenant_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS package_storage_tenant_isolation ON clm.package_storage;
CREATE POLICY package_storage_tenant_isolation ON clm.package_storage
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS rules_tenant_isolation ON policy.rules;
CREATE POLICY rules_tenant_isolation ON policy.rules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS decisions_tenant_isolation ON policy.decisions;
CREATE POLICY decisions_tenant_isolation ON policy.decisions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS exceptions_tenant_isolation ON policy.exceptions;
CREATE POLICY exceptions_tenant_isolation ON policy.exceptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS policy_sets_tenant_isolation ON policy.policy_sets;
CREATE POLICY policy_sets_tenant_isolation ON policy.policy_sets
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS rules_current_tenant_isolation ON policy.rules_current;
CREATE POLICY rules_current_tenant_isolation ON policy.rules_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS rate_limit_tenant_isolation ON policy.rate_limit_windows;
CREATE POLICY rate_limit_tenant_isolation ON policy.rate_limit_windows
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS value_ledger_tenant_isolation ON policy.value_threshold_ledger;
CREATE POLICY value_ledger_tenant_isolation ON policy.value_threshold_ledger
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS sanctions_match_tenant_isolation ON policy.sanctions_match_log;
CREATE POLICY sanctions_match_tenant_isolation ON policy.sanctions_match_log
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS freeze_log_tenant_isolation ON policy.emergency_freeze_log;
CREATE POLICY freeze_log_tenant_isolation ON policy.emergency_freeze_log
    FOR ALL USING (scope_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS evaluation_context_tenant_isolation ON policy.policy_evaluation_context;
CREATE POLICY evaluation_context_tenant_isolation ON policy.policy_evaluation_context
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS certificate_templates_tenant_isolation ON tis.certificate_templates;
CREATE POLICY certificate_templates_tenant_isolation ON tis.certificate_templates
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS intermediate_cas_tenant_isolation ON tis.intermediate_cas;
CREATE POLICY intermediate_cas_tenant_isolation ON tis.intermediate_cas
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS crl_dp_tenant_isolation ON tis.crl_distribution_points;
CREATE POLICY crl_dp_tenant_isolation ON tis.crl_distribution_points
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS api_keys_tenant_isolation ON tis.api_keys;
CREATE POLICY api_keys_tenant_isolation ON tis.api_keys
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS access_tokens_tenant_isolation ON tis.access_tokens;
CREATE POLICY access_tokens_tenant_isolation ON tis.access_tokens
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS mfa_enrollments_tenant_isolation ON tis.mfa_enrollments;
CREATE POLICY mfa_enrollments_tenant_isolation ON tis.mfa_enrollments
    FOR ALL USING (identity_id IN (SELECT id FROM tis.identities_current WHERE tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true))));

DROP POLICY IF EXISTS service_principals_tenant_isolation ON tis.service_principals;
CREATE POLICY service_principals_tenant_isolation ON tis.service_principals
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS identity_attributes_tenant_isolation ON tis.identity_attributes;
CREATE POLICY identity_attributes_tenant_isolation ON tis.identity_attributes
    FOR ALL USING (identity_id IN (SELECT id FROM tis.identities_current WHERE tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true))));

DROP POLICY IF EXISTS login_history_tenant_isolation ON tis.identity_login_history;
CREATE POLICY login_history_tenant_isolation ON tis.identity_login_history
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS auth_attempts_tenant_isolation ON tis.authentication_attempts;
CREATE POLICY auth_attempts_tenant_isolation ON tis.authentication_attempts
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

DROP POLICY IF EXISTS tenant_isolation ON tis.tenants;
CREATE POLICY tenant_isolation ON tis.tenants
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS identity_tenant_isolation ON tis.identities;
CREATE POLICY identity_tenant_isolation ON tis.identities
    FOR ALL USING (tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS revocation_tenant_isolation ON tis.revocations;
CREATE POLICY revocation_tenant_isolation ON tis.revocations
    FOR ALL USING (identity_id IN ( SELECT id FROM tis.identities WHERE tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ) ));

DROP POLICY IF EXISTS hsm_tenant_isolation ON tis.hsm_ceremonies;
CREATE POLICY hsm_tenant_isolation ON tis.hsm_ceremonies
    FOR ALL USING (tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS contacts_tenant_isolation ON tis.tenant_contacts;
CREATE POLICY contacts_tenant_isolation ON tis.tenant_contacts
    FOR ALL USING (tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS addresses_tenant_isolation ON tis.tenant_addresses;
CREATE POLICY addresses_tenant_isolation ON tis.tenant_addresses
    FOR ALL USING (tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS quotas_tenant_isolation ON tis.tenant_quotas;
CREATE POLICY quotas_tenant_isolation ON tis.tenant_quotas
    FOR ALL USING (tenant_id IN ( SELECT id FROM tis.tenants WHERE msp_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS sources_current_tenant_isolation ON oracle.sources_current;
CREATE POLICY sources_current_tenant_isolation ON oracle.sources_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS oracle_price_feeds_tenant_isolation ON oracle.oracle_price_feeds;
CREATE POLICY oracle_price_feeds_tenant_isolation ON oracle.oracle_price_feeds
    FOR ALL USING (source_id IN ( SELECT id FROM oracle.sources_current WHERE tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS oracle_exchange_rates_tenant_isolation ON oracle.oracle_exchange_rates;
CREATE POLICY oracle_exchange_rates_tenant_isolation ON oracle.oracle_exchange_rates
    FOR ALL USING (source_id IN ( SELECT id FROM oracle.sources_current WHERE tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true) ));

DROP POLICY IF EXISTS sources_tenant_isolation ON oracle.sources;
CREATE POLICY sources_tenant_isolation ON oracle.sources
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

DROP POLICY IF EXISTS oracle_webhooks_tenant_isolation ON oracle.webhook_subscriptions;
CREATE POLICY oracle_webhooks_tenant_isolation ON oracle.webhook_subscriptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

COMMIT;
