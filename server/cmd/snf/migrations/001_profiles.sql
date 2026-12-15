CREATE TABLE profiles (
    id INTEGER PRIMARY KEY,
    animo INTEGER NOT NULL DEFAULT 12 CHECK (animo >= 0),
    sellos INTEGER NOT NULL DEFAULT 0 CHECK (sellos >= 0),
    rango INTEGER NOT NULL DEFAULT 1 CHECK (rango >= 1),
    light INTEGER NOT NULL DEFAULT 0 CHECK (light >= 0),
    revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0)
);

CREATE TABLE sessions (
    token_hash BLOB PRIMARY KEY CHECK (length(token_hash) = 32),
    profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE
);
