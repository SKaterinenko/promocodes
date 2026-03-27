DROP TRIGGER IF EXISTS trg_check_promocode_activation
ON promocode_activations;
DROP FUNCTION IF EXISTS check_promocode_activation;
DROP TABLE IF EXISTS promocode_activations;
DROP TABLE IF EXISTS promocodes;