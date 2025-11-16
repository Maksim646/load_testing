CREATE TABLE IF NOT EXISTS requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT,       -- SessionID
    url TEXT NOT NULL,                 -- Url
    method TEXT NOT NULL,              -- Method
    headers TEXT,                      -- Headers как JSON
    body BLOB,                         -- Body как бинарные данные
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);