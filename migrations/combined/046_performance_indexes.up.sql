-- Combined Migration 047: Performance Indexes
-- Adds missing secondary, GIN, and BRIN indexes across all schemas.

-- ============================================================================
-- Factory Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_system_channel_status ON factory.system_channel(status, created_at);
CREATE INDEX IF NOT EXISTS idx_system_channel_created ON factory.system_channel(created_at);

CREATE INDEX IF NOT EXISTS idx_consortiums_name ON factory.consortiums(name);
CREATE INDEX IF NOT EXISTS idx_consortiums_status ON factory.consortiums(status, created_at);

CREATE INDEX IF NOT EXISTS idx_provisioning_steps_status ON factory.provisioning_steps(status);
CREATE INDEX IF NOT EXISTS idx_provisioning_steps_task ON factory.provisioning_steps(task_id);

CREATE INDEX IF NOT EXISTS idx_msp_configs_channel ON factory.msp_configs(channel_id);
CREATE INDEX IF NOT EXISTS idx_msp_configs_msp ON factory.msp_configs(msp_id, channel_id);

CREATE INDEX IF NOT EXISTS idx_tls_ca_expires ON factory.tls_ca_certificates(expires_at)
    WHERE status = 'ACTIVE';

CREATE INDEX IF NOT EXISTS idx_config_blocks_hash ON factory.config_blocks(block_hash);
CREATE INDEX IF NOT EXISTS idx_config_blocks_channel ON factory.config_blocks(channel_id, block_number);

-- GIN indexes on JSONB
CREATE INDEX IF NOT EXISTS idx_channels_capabilities_gin ON factory.channels USING GIN(capabilities);
CREATE INDEX IF NOT EXISTS idx_organizations_policies_gin ON factory.organizations USING GIN(policies);
CREATE INDEX IF NOT EXISTS idx_channel_join_requests_approvals_gin ON factory.channel_join_requests USING GIN(approvals);

-- BRIN indexes on time-series
CREATE INDEX IF NOT EXISTS idx_config_history_brin ON factory.config_history USING BRIN(applied_at);
CREATE INDEX IF NOT EXISTS idx_provisioning_tasks_brin ON factory.provisioning_tasks USING BRIN(created_at);

-- ============================================================================
-- CLM Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_chaincode_approval_status_msp ON clm.chaincode_approval_status(msp_id, approved);
CREATE INDEX IF NOT EXISTS idx_emergency_halt_policies_active ON clm.emergency_halt_policies(active, channel_id, chaincode_id);
CREATE INDEX IF NOT EXISTS idx_sboms_generated ON clm.sboms(generated_at);
CREATE INDEX IF NOT EXISTS idx_sboms_package ON clm.sboms(package_id, generated_at);

-- GIN indexes on JSONB
CREATE INDEX IF NOT EXISTS idx_chaincode_definitions_collections_gin ON clm.chaincode_definitions USING GIN(collections);
CREATE INDEX IF NOT EXISTS idx_chaincode_builds_options_gin ON clm.chaincode_builds USING GIN(build_options);

-- BRIN indexes
CREATE INDEX IF NOT EXISTS idx_emergency_halts_brin ON clm.emergency_halts USING BRIN(created_at);

-- ============================================================================
-- Policy Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_sanctions_list_sources_lookup ON policy.sanctions_list_sources(list_source, active);
CREATE INDEX IF NOT EXISTS idx_emergency_freeze_log_expires ON policy.emergency_freeze_log(expires_at)
    WHERE active = true;
CREATE INDEX IF NOT EXISTS idx_policy_evaluation_context_channel ON policy.policy_evaluation_context(channel_id, chaincode_id, created_at);
CREATE INDEX IF NOT EXISTS idx_policy_evaluation_context_tx ON policy.policy_evaluation_context(transaction_id, created_at);

-- GIN indexes on JSONB
CREATE INDEX IF NOT EXISTS idx_policy_eval_transient_gin ON policy.policy_evaluation_context USING GIN(transient_map);
CREATE INDEX IF NOT EXISTS idx_policy_eval_endorsements_gin ON policy.policy_evaluation_context USING GIN(endorsements);

-- ============================================================================
-- Oracle Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_verification_failures_source ON oracle.verification_failures(source_id, failed_at);
CREATE INDEX IF NOT EXISTS idx_outbound_requests_channel ON oracle.outbound_requests(channel_id, chaincode_id, status);
CREATE INDEX IF NOT EXISTS idx_oracle_scheduled_jobs_source ON oracle.oracle_scheduled_jobs(source_id, active);
CREATE INDEX IF NOT EXISTS idx_oracle_exchange_rates_timestamp ON oracle.oracle_exchange_rates(timestamp);

-- GIN indexes on JSONB
CREATE INDEX IF NOT EXISTS idx_oracle_scheduled_jobs_payload_gin ON oracle.oracle_scheduled_jobs USING GIN(payload_template);

-- BRIN indexes
CREATE INDEX IF NOT EXISTS idx_oracle_exchange_rates_brin ON oracle.oracle_exchange_rates USING BRIN(timestamp);
CREATE INDEX IF NOT EXISTS idx_source_health_checks_brin ON oracle.source_health_checks USING BRIN(checked_at);

-- ============================================================================
-- Compliance Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_regulatory_frameworks_jurisdiction ON compliance.regulatory_frameworks(jurisdiction, active);
CREATE INDEX IF NOT EXISTS idx_mirror_health_lag ON compliance.mirror_health(lag_blocks)
    WHERE healthy = false;
CREATE INDEX IF NOT EXISTS idx_mirror_transaction_endorsements_msp ON compliance.mirror_transaction_endorsements(endorser_msp_id, committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_block_metadata_type ON compliance.mirror_block_metadata(metadata_type, block_number, channel_id);

-- BRIN indexes on time-series mirror tables
CREATE INDEX IF NOT EXISTS idx_mirror_blocks_brin ON compliance.mirror_blocks USING BRIN(committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_transactions_brin ON compliance.mirror_transactions USING BRIN(committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_state_writes_brin ON compliance.mirror_state_writes USING BRIN(committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_chaincode_events_brin ON compliance.mirror_chaincode_events USING BRIN(committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_private_data_brin ON compliance.mirror_private_data USING BRIN(committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_key_history_brin ON compliance.mirror_key_history USING BRIN(committed_at);
