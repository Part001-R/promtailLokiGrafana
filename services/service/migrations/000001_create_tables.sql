-- +goose Up
-- Создание таблиц

------------------------------------------------------------------------

-- Пользователи
CREATE TABLE users(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_login VARCHAR(50) NOT NULL UNIQUE,
    user_password TEXT NOT NULL,
    user_created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX users_user_login_indx ON users(user_login);

-- Токены
CREATE TABLE tokens(
    token TEXT NOT NULL UNIQUE,
    user_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expired_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX tokens_user_id_indx ON tokens(user_id);

-- Уровни доступа
CREATE TABLE accesses(
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_role VARCHAR(10) -- ('user', 'manager', 'admin', 'lock')
);

-- Связь пользователей и уровней доступа
CREATE TABLE access_users(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    access_id BIGINT NOT NULL,
    CONSTRAINT fk_user_access FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_access FOREIGN KEY (access_id) REFERENCES accesses(id) ON DELETE CASCADE
);
CREATE INDEX access_users_user_id_indx ON access_users(user_id);


------------------------------------------------------------------------

-- Хранение входящих сообщений
CREATE TABLE messages(
    m_number VARCHAR(100) UNIQUE NOT NULL,     -- номер сообщения (YYYYMMDDHHMMSSsss)
    m_source VARCHAR(30) NOT NULL,             -- источник сообщения
    m_message VARCHAR(100) NOT NULL,           -- сообщение
    m_time TIMESTAMPTZ NOT NULL
);
CREATE INDEX m_number_indx ON messages(m_number);

-- Сообщения находящиеся в обработке
CREATE TABLE processing_messages(
    pm_number VARCHAR(100) UNIQUE NOT NULL,    -- номер сообщения (YYYYMMDDHHMMSSsss)
    user_id BIGINT NOT NULL,                   -- кто отреагировал на сообщение
    pm_source VARCHAR(30) NOT NULL,            -- источник сообщения
    pm_message VARCHAR(100) NOT NULL,          -- сообщение
    pm_time TIMESTAMPTZ NOT NULL, -- дата создания сообщения
    CONSTRAINT fk_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX pgm_number_indx ON processing_messages(pm_number);

-- Обработанные сообщения
CREATE TABLE processed_messages(
    pm_number VARCHAR(100) UNIQUE NOT NULL,    -- номер сообщения (YYYYMMDDHHMMSSsss)
    user_id BIGINT NOT NULL,                   -- кто отреагировал на сообщение
    pm_source VARCHAR(30) NOT NULL,            -- источник сообщения
    pm_message VARCHAR(100) NOT NULL,          -- сообщение
    pm_time TIMESTAMPTZ NOT NULL, -- дата создания сообщения
    CONSTRAINT fk_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX pdm_number_indx ON processed_messages(pm_number);

------------------------------------------------------------------------




-- +goose Down
-- Удаление таблиц

DROP INDEX IF EXISTS tokens_user_id_indx;
DROP TABLE IF EXISTS tokens;

DROP TABLE IF EXISTS accesses;

DROP INDEX IF EXISTS access_users_user_id_indx;
DROP TABLE IF EXISTS access_users;

DROP INDEX IF EXISTS m_number_indx;
DROP TABLE IF EXISTS messages;

DROP INDEX IF EXISTS pgm_number_indx;
DROP TABLE IF EXISTS processing_messages;

DROP INDEX IF EXISTS pdm_number_indx;
DROP TABLE IF EXISTS processed_messages;

DROP INDEX IF EXISTS users_user_login_indx;
DROP TABLE IF EXISTS users;

