CREATE TABLE IF NOT EXISTS users 
(
    id integer primary key,
    email TEXT NOT NULL unique,
    login TEXT NOT NULL,
    userName TEXT NOT NULL,
    pass_hash TEXT not null
);
CREATE INDEX IF NOT EXISTS idx_email on users(email);

CREATE TABLE IF NOT EXISTS apps 
(
    id integer primary key,
    name TEXT NOT NULL unique,
    secret TEXT NOT NULL unique
);
