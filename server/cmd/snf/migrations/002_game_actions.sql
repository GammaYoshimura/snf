CREATE TABLE game_actions (
    profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    revision INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('farol', 'boya', 'light')),
    happened_at TEXT NOT NULL,
    outcome BLOB NOT NULL,
    PRIMARY KEY (profile_id, revision)
);

CREATE TABLE seal_movements (
    profile_id INTEGER NOT NULL,
    revision INTEGER NOT NULL,
    delta INTEGER NOT NULL CHECK (delta IN (-1, 1, 3)),
    PRIMARY KEY (profile_id, revision),
    FOREIGN KEY (profile_id, revision) REFERENCES game_actions(profile_id, revision) ON DELETE CASCADE
);
