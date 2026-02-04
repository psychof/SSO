INSERT INTO apps (id, name, secret)
VALUES (1, 'test', 'teats-secret')
ON CONFLICT DO NOTHING;