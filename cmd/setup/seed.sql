-- Twenty fake users. Inserts nothing when the table already has rows, so setup can run on every start.
-- The addresses use example.com and the numbers use a range no operator assigns.
INSERT INTO users (first_name, email, phone)
SELECT (ARRAY['Ayşe', 'Mehmet', 'Zeynep', 'Can', 'Elif'])[1 + n % 5],
       'user' || n || '@example.com',
       '+90000000' || lpad(n::text, 4, '0')
FROM generate_series(1, 20) AS n
WHERE NOT EXISTS (SELECT 1 FROM users);
