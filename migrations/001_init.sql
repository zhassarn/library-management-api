CREATE TABLE IF NOT EXISTS books (
    id               SERIAL PRIMARY KEY,
    title            VARCHAR(255) NOT NULL CHECK (length(trim(title)) > 0),
    author           VARCHAR(255) NOT NULL CHECK (length(trim(author)) > 0),
    year             INTEGER      NOT NULL CHECK (year >= 1450 AND year <= 2100),
    genre            VARCHAR(100) NOT NULL CHECK (length(trim(genre)) > 0),
    total_copies     INTEGER      NOT NULL CHECK (total_copies >= 1 AND total_copies <= 1000),
    available_copies INTEGER      NOT NULL,
    CONSTRAINT books_available_copies_check CHECK (available_copies >= 0 AND available_copies <= total_copies)
);

CREATE TABLE IF NOT EXISTS readers (
    id         SERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL CHECK (length(trim(first_name)) > 0),
    last_name  VARCHAR(100) NOT NULL CHECK (length(trim(last_name)) > 0),
    email      VARCHAR(255) NOT NULL,
    age        INTEGER      NOT NULL CHECK (age >= 6 AND age <= 120),
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    CONSTRAINT readers_email_key UNIQUE (email)
);

CREATE TABLE IF NOT EXISTS loans (
    id          SERIAL PRIMARY KEY,
    book_id     INTEGER     NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    reader_id   INTEGER     NOT NULL REFERENCES readers (id) ON DELETE CASCADE,
    borrowed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    due_date    TIMESTAMPTZ NOT NULL,
    returned_at TIMESTAMPTZ NULL,
    is_returned BOOLEAN     NOT NULL DEFAULT FALSE,
    CONSTRAINT loans_due_date_check CHECK (due_date > borrowed_at),
    CONSTRAINT loans_returned_check CHECK (
        (is_returned = FALSE AND returned_at IS NULL) OR
        (is_returned = TRUE AND returned_at IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_loans_book_id ON loans (book_id);
CREATE INDEX IF NOT EXISTS idx_loans_reader_id ON loans (reader_id);
CREATE INDEX IF NOT EXISTS idx_loans_active ON loans (is_returned) WHERE is_returned = FALSE;

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(10)  NOT NULL DEFAULT 'USER' CHECK (role IN ('USER', 'ADMIN')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT users_username_key UNIQUE (username),
    CONSTRAINT users_email_key UNIQUE (email)
);
