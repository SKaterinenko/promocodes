ALTER TABLE promocodes
DROP COLUMN IF EXISTS activation_count;

ALTER TABLE promocodes
DROP COLUMN IF EXISTS updated_at;