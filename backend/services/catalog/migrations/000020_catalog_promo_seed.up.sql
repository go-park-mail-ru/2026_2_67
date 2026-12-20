INSERT INTO catalog.promocode (code, discount, start_datetime, end_datetime)
VALUES ('VIBE10', 10, now(), now() + interval '1 year')
ON CONFLICT (upper(code)) DO NOTHING;
