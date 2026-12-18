-- v3: stop syncing. Run once no V1 instance is left, then deploy app V3.
-- After this, going back to V1 needs a reverse backfill.
SET lock_timeout = '2s';

BEGIN;
DROP TRIGGER orders_sync_total_cost ON orders;
DROP FUNCTION sync_total_cost();
ALTER TABLE orders ALTER COLUMN total_price DROP NOT NULL;
COMMIT;
