-- Migration: 049_orderer_checkpoints (down)

DROP TRIGGER IF EXISTS trg_checkpoint_row_hash ON orderer.checkpoints;
DROP FUNCTION IF EXISTS orderer.compute_checkpoint_row_hash();
DROP TABLE IF EXISTS orderer.checkpoints;
