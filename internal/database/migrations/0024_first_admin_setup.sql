-- Existing sites remain initialized even if account storage is later empty.
CREATE TABLE first_admin_setup (
    singleton INTEGER PRIMARY KEY CHECK (singleton = 1),
    completed INTEGER NOT NULL CHECK (completed IN (0,1))
) STRICT;

INSERT INTO first_admin_setup (singleton, completed)
VALUES (1, EXISTS (SELECT 1 FROM users));
