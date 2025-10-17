CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY, 
    
    name TEXT NOT NULL, 
    
    age INTEGER NOT NULL
);


INSERT INTO users (id, name, age)
SELECT
    'user_' || g.i::text AS id,
    'User Name ' || g.i::text AS name,
    (20 + (g.i % 40)) AS age
FROM
    generate_series(1, 1000000) AS g(i);
