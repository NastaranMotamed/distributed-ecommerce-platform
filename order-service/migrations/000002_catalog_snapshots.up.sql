-- Legacy prices were supplied by clients. Preserve amounts, but never charge them as verified Catalog prices.
ALTER TABLE orders ADD COLUMN total_minor BIGINT, ADD COLUMN currency TEXT NOT NULL DEFAULT 'legacy';
UPDATE orders SET total_minor=(total_amount*100)::bigint;
ALTER TABLE orders ALTER COLUMN total_minor SET NOT NULL;
ALTER TABLE orders ADD CHECK (total_minor>=0);
ALTER TABLE orders ALTER COLUMN currency DROP DEFAULT;
ALTER TABLE orders DROP COLUMN total_amount;
ALTER TABLE order_items ADD COLUMN product_id BIGINT NOT NULL DEFAULT 0,
 ADD COLUMN price_minor BIGINT, ADD COLUMN currency TEXT NOT NULL DEFAULT 'legacy', ADD COLUMN line_total_minor BIGINT;
UPDATE order_items SET price_minor=(price*100)::bigint, line_total_minor=(price*100)::bigint*quantity;
ALTER TABLE order_items ALTER COLUMN price_minor SET NOT NULL, ALTER COLUMN line_total_minor SET NOT NULL;
ALTER TABLE order_items ALTER COLUMN product_id DROP DEFAULT, ALTER COLUMN currency DROP DEFAULT;
ALTER TABLE order_items ADD CHECK (price_minor>=0), ADD CHECK (line_total_minor=price_minor*quantity);
ALTER TABLE order_items DROP COLUMN price;
CREATE FUNCTION immutable_order_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'order item snapshots are immutable';
END $$;
CREATE TRIGGER order_item_immutable BEFORE UPDATE OR DELETE ON order_items FOR EACH ROW EXECUTE FUNCTION immutable_order_snapshot();
CREATE FUNCTION immutable_order_total() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.total_minor IS DISTINCT FROM OLD.total_minor OR NEW.currency IS DISTINCT FROM OLD.currency OR NEW.user_id IS DISTINCT FROM OLD.user_id THEN
  RAISE EXCEPTION 'order monetary snapshot and owner are immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER order_total_immutable BEFORE UPDATE ON orders FOR EACH ROW EXECUTE FUNCTION immutable_order_total();
