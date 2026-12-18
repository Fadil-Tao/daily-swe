
SET lock_timeout = '2s';

BEGIN;

ALTER TABLE orders ADD COLUMN total_cost bigint;

CREATE FUNCTION sync_total_cost() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.total_cost := NEW.total_price;
    RETURN NEW;
END $$;

CREATE TRIGGER orders_sync_total_cost
    BEFORE INSERT OR UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION sync_total_cost();

COMMIT;
