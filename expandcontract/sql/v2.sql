\set ON_ERROR_STOP on

DO $$
DECLARE
    last_id bigint := 0;
    max_id  bigint;
BEGIN
    SELECT coalesce(max(id), 0) INTO max_id FROM orders;
    WHILE last_id < max_id LOOP
        UPDATE orders SET total_cost = total_price
        WHERE id > last_id AND id <= last_id + 5000 AND total_cost IS NULL;
        last_id := last_id + 5000;
        COMMIT;
    END LOOP;
END $$;

SET lock_timeout = '2s';

-- NOT NULL without a long lock. VALIDATE fails if any row was missed.
ALTER TABLE orders ADD CONSTRAINT total_cost_not_null
    CHECK (total_cost IS NOT NULL) NOT VALID;
ALTER TABLE orders VALIDATE CONSTRAINT total_cost_not_null;
ALTER TABLE orders ALTER COLUMN total_cost SET NOT NULL;
ALTER TABLE orders DROP CONSTRAINT total_cost_not_null;

-- Must be 0. to check if there's left over
SELECT count(*) AS mismatched FROM orders
WHERE total_cost IS DISTINCT FROM total_price;
