-- v4: contract. Run once no V2 instance is left.
-- CANNOT BE UNDONE: deletes the old column. Take a backup first.
SET lock_timeout = '2s';

ALTER TABLE orders DROP COLUMN total_price;
