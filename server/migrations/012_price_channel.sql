-- Channel-scoped price book items (B-02)

ALTER TABLE price_book_items ADD COLUMN IF NOT EXISTS channel_id TEXT NOT NULL DEFAULT '';

ALTER TABLE price_book_items DROP CONSTRAINT IF EXISTS price_book_items_pkey;
ALTER TABLE price_book_items ADD PRIMARY KEY (book_id, model_alias, channel_id);
