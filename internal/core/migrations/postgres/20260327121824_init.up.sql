-- Таблица промокодов
CREATE TABLE promocodes (
                            id SERIAL PRIMARY KEY,
                            code TEXT UNIQUE NOT NULL,
                            discount_percent INTEGER NOT NULL CHECK (discount_percent > 0 AND discount_percent <= 100),
                            activation_limit INTEGER NOT NULL CHECK (activation_limit >= 0),
                            expires_at TIMESTAMP NOT NULL,
                            created_at TIMESTAMP DEFAULT NOW()
);

-- Таблица активаций
CREATE TABLE promocode_activations (
                                       id SERIAL PRIMARY KEY,
                                       promocode_id INTEGER NOT NULL REFERENCES promocodes(id) ON DELETE CASCADE,
                                       email TEXT NOT NULL,
                                       activated_at TIMESTAMP DEFAULT NOW(),

                                       UNIQUE (promocode_id, email)
);

CREATE OR REPLACE FUNCTION check_promocode_activation()
RETURNS TRIGGER AS $$
DECLARE
current_count INTEGER;
    max_limit INTEGER;
    expiry TIMESTAMP;
BEGIN
    -- Получаем лимит и срок
SELECT activation_limit, expires_at
INTO max_limit, expiry
FROM promocodes
WHERE id = NEW.promocode_id;

-- Проверка срока действия
IF expiry < NOW() THEN
        RAISE EXCEPTION 'Promocode expired';
END IF;

    -- Проверка лимита
SELECT COUNT(*) INTO current_count
FROM promocode_activations
WHERE promocode_id = NEW.promocode_id;

IF current_count >= max_limit THEN
        RAISE EXCEPTION 'Activation limit exceeded';
END IF;

RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_check_promocode_activation
    BEFORE INSERT ON promocode_activations
    FOR EACH ROW
    EXECUTE FUNCTION check_promocode_activation();