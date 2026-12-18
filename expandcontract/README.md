# Zero-Downtime Database Migration Using the Expand and Contract Pattern

Case study: a busy food ordering app.

**Design:** a migration process that lets the old and new versions of an app use the same table at the same time.

**Requirements:**

- No long locks
- Instant rollback
- Renames and `NOT NULL` changes must not break old clients

**Case:**

- Changing the type and name of a column in the `orders` table, from `integer` to `bigint` and from `total_price` to `total_cost`

**Test:**

- Continuous inserts into the table must not be interrupted, with no downtime

## What is the Expand and Contract pattern?

Expand and Contract is a pattern for migrating a database or an API in smaller, safer phases. First you **expand**: add the new structure next to the old one. Then you move the data and the traffic over. Finally you **contract**: remove the old structure.

The problem is that changing a table in place is risky on a busy system. In PostgreSQL, changing a column's type usually rewrites the whole table while holding an `ACCESS EXCLUSIVE` lock, which blocks both reads and writes. Renaming a column is fast, but it immediately breaks every app instance that still uses the old name.

With Expand and Contract, the old and new structures exist side by side, so we can migrate the database with zero downtime and roll back easily.

## Steps

Let's say we want to change the `total_price` column (`integer`) in the `orders` table to `total_cost` (`bigint`). V1 is the old app, V2 is the transition app and V3 is the new app.

### Step 1: Build and deploy the new schema

Add the new `total_cost` column next to `total_price`. It is nullable, so no table rewrite is needed.

```sql
ALTER TABLE orders ADD COLUMN total_cost bigint;
```

### Step 2: Expand the interface

A trigger copies `total_price` into `total_cost` on every insert and update, so the older version keeps working without changes.

```sql
CREATE FUNCTION sync_total_cost() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.total_cost := NEW.total_price;
    RETURN NEW;
END $$;

CREATE TRIGGER orders_sync_total_cost
    BEFORE INSERT OR UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION sync_total_cost();
```

or we can just use any background job, but i choose to use trigger for now.

The app code does not change. V1 still writes and reads only the old column.

```go
// V1
_, err := pool.Exec(ctx, `
	INSERT INTO orders (user_id, merchant_id, total_price, status, address)
	VALUES ($1, $2, $3, $4, $5)`,
	o.UserID, o.MerchantID, o.TotalCost, o.Status, o.Address)
```

### Step 3: Migrate existing data to the new schema

Copy the old rows into `total_cost` in small batches to avoid long locks.

```sql
-- one batch: repeat for the next ids and commit after each one
UPDATE orders SET total_cost = total_price
WHERE id > 0 AND id <= 5000 AND total_cost IS NULL;
```

### Step 4: Test the new interface

Check that both columns hold the same values. The number of mismatched rows must be `0`.

```sql
SELECT count(*) AS mismatched FROM orders
WHERE total_cost IS DISTINCT FROM total_price;
```

### Step 5: Cut reads over to the new interface, but still write to both

Deploy V2. It reads `total_cost` and writes both columns, so you can still roll back to V1.

```go
// V2: write both
_, err := pool.Exec(ctx, `
	INSERT INTO orders (user_id, merchant_id, total_price, total_cost, status, address)
	VALUES ($1, $2, $3::bigint, $3::bigint, $4, $5)`,
	o.UserID, o.MerchantID, o.TotalCost, o.Status, o.Address)

// V2: read new
err = pool.QueryRow(ctx, `SELECT total_cost FROM orders WHERE id = $1`, o.ID).
	Scan(&o.TotalCost)
```

### Step 6: Stop writing to the original structure

When no V1 instance is left, remove the trigger, then deploy V3. From here, rolling back to V1 needs the old column to be filled again.

```sql
DROP TRIGGER orders_sync_total_cost ON orders;
DROP FUNCTION sync_total_cost();
ALTER TABLE orders ALTER COLUMN total_price DROP NOT NULL;
```

```go
// V3: write only the new column
_, err := pool.Exec(ctx, `
	INSERT INTO orders (user_id, merchant_id, total_cost, status, address)
	VALUES ($1, $2, $3, $4, $5)`,
	o.UserID, o.MerchantID, o.TotalCost, o.Status, o.Address)
```

### Step 7: Remove the original structure from the system

When no V2 instance is left, drop `total_price`. This cannot be undone, so take a backup first.

```sql
ALTER TABLE orders DROP COLUMN total_price;
```

## Reference

1. [Prisma: Expand and contract pattern](https://www.prisma.io/dataguide/types/relational/expand-and-contract-pattern)
2. (Encore: Zero-Downtime Database Migration: Expand-Contract and Safe Cutover)[https://encore.dev/articles/zero-downtime-migration]
