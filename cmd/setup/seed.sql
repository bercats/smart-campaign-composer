-- About 5,000 fake users and three months of their events. Setup runs this only when `users` is empty.
-- Sent as one simple-protocol query, so it is one implicit transaction: a crash leaves no half seed.
-- setseed makes every run produce the same users and events (same Postgres version, same plan);
-- event dates are relative to now(), so
-- "the last 30 days" means the same thing whenever the database is seeded.
-- Addresses use example.com and numbers use a range no operator assigns.

SELECT setseed(0.2026);

INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
SELECT CASE
           -- Every 97th user has a long double name, so length checks meet the worst case.
           WHEN n % 97 = 0 THEN (ARRAY['Abdurrahman Muhammed', 'Gülizar Nurhayat', 'Fatma Gülşen Nur'])[1 + n / 97 % 3]
           ELSE (ARRAY['Ayşe', 'Mehmet', 'Zeynep', 'Can', 'Elif', 'Mustafa', 'Fatma', 'Emre', 'Merve', 'Burak',
                       'Selin', 'Oğuz', 'Gizem', 'Hüseyin', 'İrem', 'Çağrı', 'Şule', 'Ümit', 'Deniz', 'Ece'])[1 + n % 20]
       END,
       'user' || n || '@example.com',
       '+90000000' || lpad(n::text, 4, '0'),
       -- Weighted: about 30% İstanbul.
       (ARRAY['İstanbul', 'İstanbul', 'İstanbul', 'Ankara', 'Ankara', 'İzmir', 'İzmir', 'Bursa', 'Antalya', 'Adana'])
           [1 + floor(random() * 10)::int],
       random() < 0.75,
       random() < 0.85
FROM generate_series(1, 5000) AS n;

-- Ten chances per user and type over 90 days: about 5 views, 1.5 cart adds and 0.6 purchases each.
-- That leaves a few hundred İstanbul users who added to the cart in the last 30 days and did not buy:
-- the case's example brief.
-- The draw sits in the select list: a bare `WHERE random() < t.p` mentions only t, so Postgres pushes it
-- down to the three-row VALUES list and draws once per type instead of once per row.
INSERT INTO events (user_id, type, occurred_at)
SELECT user_id, type, now() - random() * interval '90 days'
FROM (
    SELECT u.id AS user_id, t.type, t.p, random() AS draw
    FROM users u
    CROSS JOIN (VALUES ('product_view', 0.5), ('add_to_cart', 0.15), ('purchase', 0.06)) AS t (type, p)
    CROSS JOIN generate_series(1, 10)
) AS chances
WHERE draw < p;
