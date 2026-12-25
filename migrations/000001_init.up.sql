CREATE SCHEMA chronos;

CREATE TABLE chronos.users (
    id              SERIAL        PRIMARY KEY,
    version         BIGINT        NOT NULL DEFAULT 1,
    name       VARCHAR(100)  NOT NULL CHECK (char_length(name) BETWEEN 3 AND 100),

    email           VARCHAR(255)  NOT NULL UNIQUE,  
    password_hash   VARCHAR(255)  NOT NULL,

    role            VARCHAR(20)   NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),

    plan            VARCHAR(30)   NOT NULL DEFAULT 'Нет',
    status          VARCHAR(20)   NOT NULL DEFAULT 'Ожидание оплаты' CHECK (status IN ('Активен', 'Заблокирован', 'Ожидание оплаты', 'Не активен')),

    created_at      TIMESTAMPTZ   NOT NULL,
    updated_at      TIMESTAMPTZ   NOT NULL
);

CREATE SEQUENCE chronos.task_list_id_seq;

CREATE TABLE chronos.task (
    task_list_id    INTEGER         NOT NULL DEFAULT nextval('chronos.task_list_id_seq'),
    id              UUID,
    user_id         INTEGER         NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    list_created_at TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ,
    scheduled_on    DATE,
    position        INTEGER,
    title           VARCHAR(100),
    description     VARCHAR(1000),
    type            VARCHAR(50),
    completed       BOOLEAN,
    created_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    is_list_marker  BOOLEAN         NOT NULL DEFAULT false,

    CHECK (
        (is_list_marker
            AND id IS NULL
            AND list_created_at IS NOT NULL
            AND updated_at IS NOT NULL
            AND scheduled_on IS NULL
            AND position IS NULL
            AND title IS NULL
            AND description IS NULL
            AND type IS NULL
            AND completed IS NULL
            AND created_at IS NULL
            AND completed_at IS NULL)
        OR
        (NOT is_list_marker
            AND id IS NOT NULL
            AND list_created_at IS NULL
            AND updated_at IS NULL
            AND scheduled_on IS NOT NULL
            AND position IS NOT NULL AND position >= 0
            AND title IS NOT NULL AND char_length(title) BETWEEN 1 AND 100
            AND description IS NOT NULL AND char_length(description) <= 1000
            AND type IS NOT NULL AND type IN ('задача', 'встреча')
            AND completed IS NOT NULL
            AND created_at IS NOT NULL
            AND (
                (completed = false AND completed_at IS NULL)
                OR
                (completed = true AND completed_at IS NOT NULL AND completed_at >= created_at)
            ))
    )
);

ALTER SEQUENCE chronos.task_list_id_seq OWNED BY chronos.task.task_list_id;

CREATE UNIQUE INDEX task_list_marker_user_id_idx
    ON chronos.task (user_id) WHERE is_list_marker;
CREATE UNIQUE INDEX task_list_marker_id_idx
    ON chronos.task (task_list_id) WHERE is_list_marker;
CREATE UNIQUE INDEX task_item_id_idx
    ON chronos.task (id) WHERE NOT is_list_marker;
CREATE UNIQUE INDEX task_item_position_idx
    ON chronos.task (task_list_id, scheduled_on, position) WHERE NOT is_list_marker;

CREATE TABLE chronos.plans (
    id               SERIAL         PRIMARY KEY,
    version          BIGINT         NOT NULL DEFAULT 1,
    name             VARCHAR(100)   NOT NULL UNIQUE CHECK (char_length(name) BETWEEN 1 AND 100),
    price            NUMERIC(10,2)  NOT NULL CHECK (price >= 0),
    description      VARCHAR(500)   NOT NULL CHECK (char_length(description) BETWEEN 1 AND 500),
    duration_days    SMALLINT       NOT NULL CHECK (duration_days > 0),
    popular          BOOLEAN        NOT NULL DEFAULT false,
    active           BOOLEAN        NOT NULL DEFAULT false,
    trial            BOOLEAN        NOT NULL DEFAULT false,

    created_at       TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT now()
);

CREATE TABLE chronos.plan_features (
    id          SERIAL          PRIMARY KEY,
    position    SMALLINT        NOT NULL,             
    text        VARCHAR(200)    NOT NULL CHECK (char_length(text) BETWEEN 1 AND 200),
    UNIQUE (plan_id, position),

    plan_id     INTEGER         NOT NULL REFERENCES chronos.plans(id) ON DELETE CASCADE
);

CREATE TABLE chronos.telegram_links (
    id              BIGSERIAL       PRIMARY KEY,
    telegram_id     BIGINT          NOT NULL UNIQUE,
    web_user_id     INTEGER         NOT NULL UNIQUE REFERENCES chronos.users(id) ON DELETE CASCADE,
    linked_at       TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE TABLE chronos.telegram_link_tokens (
    token_hash      BYTEA           PRIMARY KEY,
    user_id         INTEGER         NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ     NOT NULL,
    consumed_at     TIMESTAMPTZ,

    CHECK (expires_at > created_at)
);

CREATE INDEX telegram_link_tokens_user_id_idx
    ON chronos.telegram_link_tokens (user_id);

CREATE INDEX telegram_link_tokens_expires_at_idx
    ON chronos.telegram_link_tokens (expires_at);

CREATE TABLE chronos.messages (
    id                  BIGSERIAL       PRIMARY KEY,
    user_id             INTEGER         NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    text                VARCHAR(4000)   NOT NULL CHECK (char_length(text) BETWEEN 1 AND 4000),
    source              VARCHAR(20)     NOT NULL CHECK (source IN ('web', 'telegram', 'bot')),
    telegram_id         BIGINT,
    telegram_update_id  BIGINT          UNIQUE,
    client_message_id   UUID,
    reply_to_message_id BIGINT          UNIQUE REFERENCES chronos.messages(id) ON DELETE CASCADE,
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    processed           BOOLEAN         NOT NULL DEFAULT false,

    UNIQUE (user_id, client_message_id)
);

CREATE INDEX messages_user_id_id_idx
    ON chronos.messages (user_id, id DESC);

CREATE INDEX messages_pending_web_idx
    ON chronos.messages (id)
    WHERE source = 'web' AND processed = false;

CREATE TABLE chronos.chat_ws_tickets (
    token_hash      BYTEA           PRIMARY KEY,
    user_id         INTEGER         NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    expires_at      TIMESTAMPTZ     NOT NULL
);

CREATE INDEX chat_ws_tickets_expires_at_idx
    ON chronos.chat_ws_tickets (expires_at);