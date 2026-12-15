CREATE TABLE problems (
    id INTEGER PRIMARY  KEY,
    title TEXT NOT NULL,
    difficulty TEXT NOT NULL CHECK(difficulty IN ('easy','medium','hard'))

); 