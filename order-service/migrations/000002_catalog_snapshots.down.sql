-- Rollback would discard immutable product identity and currency; require an explicit data migration instead.
DO $$ BEGIN RAISE EXCEPTION 'Catalog snapshot migration is irreversible; restore a verified backup or write a reviewed forward migration'; END $$;
