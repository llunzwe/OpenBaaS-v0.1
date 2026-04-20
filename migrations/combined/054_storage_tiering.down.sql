-- Migration: 054_storage_tiering (down)

DROP TABLE IF EXISTS shared.storage_tier_registry;
DROP TYPE IF EXISTS storage_tier;
