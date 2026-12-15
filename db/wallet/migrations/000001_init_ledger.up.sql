BEGIN;

-- Debit or credit: two sides of an entry
CREATE TYPE entry_direction AS ENUM ('debit', 'credit');

-- An account is anything that holds money: a user's wallet or a
-- system account, like the bank account where deposits come from.
CREATE TABLE accounts(
    id                  uuid                PRIMARY KEY DEFAULT get_random_uuid(),
    -- the user from the auth service; NULL for system accounts
    owner_id            uuid
    name                text                NOT NULL CHECK (name <> ''),
    currency            text                NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    normal_balance      entry_direction     NOT NULL,
    created_at          timestampz          NOT NULL DEFAULT now(),
    UNIQUE (id, currency)
);

CREATE INDEX accounts_owner_id_idx ON accounts (owner_id);

-- The journal: one row per movement of money.
CREATE TABLE transactions(
    id              uuid            PRIMARY KEY DEFAULT get_random_uuid(),
    description     text            NOT NULL,
    created_at      timestampz      NOT NULL DEFAULT now(),
);

-- One line of transaction: an amount debited or credited to an account
CREATE TABLE entries (
    id                  bigint              GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_id      uuid                NOT NULL REFERENCES transactions (id),
    account_id          uuid                NOT NULL,
    direction           entry_direction     NOT NULL,
    amount              bigint              NOT NULL CHECK (amount > 0)

)