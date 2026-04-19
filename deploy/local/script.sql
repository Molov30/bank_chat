INSERT INTO chats VALUES (
  '3b1ecbf8-79ec-11ed-adc7-461e464ebed8',  -- Some chat.
  '6aaa7ee4-05e1-446e-ba76-3f4f7ed71b8a',     -- client_id
  now()
);

INSERT INTO problems VALUES (
    '7503cc2e-79ec-11ed-b705-461e464ebed8', -- Some Problem.
     null,        -- resolved_at
     now(),       -- created_at
     null,        -- manager_id
     '3b1ecbf8-79ec-11ed-adc7-461e464ebed8' -- chat_id
);

DO $$
DECLARE
    author_id uuid;
BEGIN
    FOR i IN 1 .. 35 LOOP
        IF i % 4 = 0 THEN
            author_id = '5cdc09b6-79ee-11ed-a98d-461e464ebed8'; -- Some manager.
        ELSE
            author_id = '6aaa7ee4-05e1-446e-ba76-3f4f7ed71b8a';    -- Client.
        END IF;

        INSERT INTO messages VALUES (
             gen_random_uuid(),
             author_id,
             true,
             true,
             'message #' || i,
             null,
             false,
             false,
             clock_timestamp(),
             '3b1ecbf8-79ec-11ed-adc7-461e464ebed8',
             '7503cc2e-79ec-11ed-b705-461e464ebed8'
         );
    END LOOP;
END; $$
