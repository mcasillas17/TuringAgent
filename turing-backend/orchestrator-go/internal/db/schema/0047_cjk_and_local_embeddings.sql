-- MEM-016 & MEM-013: Explicit CJK lexical bigram indexes and opt-in local
-- semantic embedding tables for messages and accepted memory beliefs.
--
-- Every table added here is a disposable derived projection owned by its
-- source table via NOT NULL ON DELETE CASCADE foreign keys:
--   - message_cjk_bigrams -> messages(id) -> sessions(id)
--   - memory_note_cjk_bigrams -> memory_notes(id)
--   - message_embeddings -> messages(id) & sessions(id)
--   - memory_embeddings -> memory_notes(id)
--
-- Existing unicode61 FTS5 tables (messages_fts, memory_notes_fts) and their
-- AFTER INSERT/DELETE/UPDATE triggers remain untouched so ASCII exact IDs,
-- literal phrases, and existing snippet/score guarantees are preserved.

CREATE TABLE message_cjk_bigrams (
  message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  gram TEXT NOT NULL CHECK (length(gram) = 2),
  tf INTEGER NOT NULL CHECK (tf > 0),
  PRIMARY KEY (gram, message_id)
) WITHOUT ROWID;

CREATE INDEX idx_message_cjk_bigrams_message
  ON message_cjk_bigrams(message_id);

-- Backfill CJK bigrams for existing messages that contain at least one CJK
-- rune. The GLOB character class skips ASCII and non-CJK multibyte text
-- (em-dashes, smart quotes, emoji, accented Latin, Cyrillic) in O(N) C code
-- without entering the recursive CTE. Chunks strings into 256-rune overlapping
-- windows (step 255, capped at 65,536 runes) so substr() stays O(N).
INSERT INTO message_cjk_bigrams(message_id, gram, tf)
SELECT msg_id, gram, COUNT(*) FROM (
  WITH RECURSIVE chunks(msg_id, total_len, offset_pos, chunk) AS (
    SELECT id, length(content), 1, substr(content, 1, 256)
    FROM messages
    WHERE length(content) >= 2
      AND content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*'
    UNION ALL
    SELECT msg_id, total_len, offset_pos + 255, substr((SELECT content FROM messages WHERE id = msg_id), offset_pos + 255, 256)
    FROM chunks
    WHERE offset_pos + 255 < total_len AND offset_pos < 65536
  ),
  pairs(msg_id, chunk, pos, c1, c2) AS (
    SELECT msg_id, chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
    FROM chunks
    WHERE length(chunk) >= 2
    UNION ALL
    SELECT msg_id, chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
    FROM pairs
    WHERE pos + 1 < length(chunk)
  )
  SELECT msg_id, c1 || c2 AS gram
  FROM pairs
  WHERE (
    (unicode(c1) = 0x3005) OR
    (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
    (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
    (unicode(c1) = 0x30FC) OR
    (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
    (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
    (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
    (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
    (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
    (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
    (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
  ) AND (
    (unicode(c2) = 0x3005) OR
    (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
    (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
    (unicode(c2) = 0x30FC) OR
    (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
    (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
    (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
    (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
    (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
    (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
    (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
  )
) GROUP BY msg_id, gram;

CREATE TRIGGER messages_cjk_bigrams_ai AFTER INSERT ON messages
WHEN length(new.content) >= 2
  AND new.content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*' BEGIN
  INSERT INTO message_cjk_bigrams(message_id, gram, tf)
  SELECT new.id, gram, COUNT(*) FROM (
    WITH RECURSIVE chunks(total_len, offset_pos, chunk) AS (
      SELECT length(new.content), 1, substr(new.content, 1, 256)
      UNION ALL
      SELECT total_len, offset_pos + 255, substr(new.content, offset_pos + 255, 256)
      FROM chunks
      WHERE offset_pos + 255 < total_len AND offset_pos < 65536
    ),
    pairs(chunk, pos, c1, c2) AS (
      SELECT chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
      FROM chunks
      WHERE length(chunk) >= 2
      UNION ALL
      SELECT chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
      FROM pairs
      WHERE pos + 1 < length(chunk)
    )
    SELECT c1 || c2 AS gram
    FROM pairs
    WHERE (
      (unicode(c1) = 0x3005) OR
      (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c1) = 0x30FC) OR
      (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
    ) AND (
      (unicode(c2) = 0x3005) OR
      (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c2) = 0x30FC) OR
      (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
    )
  ) GROUP BY gram;
END;

CREATE TRIGGER messages_cjk_bigrams_au AFTER UPDATE OF content ON messages
WHEN old.content <> new.content BEGIN
  DELETE FROM message_cjk_bigrams WHERE message_id = old.id;
  INSERT INTO message_cjk_bigrams(message_id, gram, tf)
  SELECT new.id, gram, COUNT(*) FROM (
    WITH RECURSIVE chunks(total_len, offset_pos, chunk) AS (
      SELECT length(new.content), 1, substr(new.content, 1, 256)
      WHERE length(new.content) >= 2
        AND new.content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*'
      UNION ALL
      SELECT total_len, offset_pos + 255, substr(new.content, offset_pos + 255, 256)
      FROM chunks
      WHERE offset_pos + 255 < total_len AND offset_pos < 65536
    ),
    pairs(chunk, pos, c1, c2) AS (
      SELECT chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
      FROM chunks
      WHERE length(chunk) >= 2
      UNION ALL
      SELECT chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
      FROM pairs
      WHERE pos + 1 < length(chunk)
    )
    SELECT c1 || c2 AS gram
    FROM pairs
    WHERE (
      (unicode(c1) = 0x3005) OR
      (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c1) = 0x30FC) OR
      (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
    ) AND (
      (unicode(c2) = 0x3005) OR
      (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c2) = 0x30FC) OR
      (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
    )
  ) GROUP BY gram;
END;

CREATE TABLE memory_note_cjk_bigrams (
  note_id TEXT NOT NULL REFERENCES memory_notes(id) ON DELETE CASCADE,
  gram TEXT NOT NULL CHECK (length(gram) = 2),
  tf INTEGER NOT NULL CHECK (tf > 0),
  PRIMARY KEY (gram, note_id)
) WITHOUT ROWID;

CREATE INDEX idx_memory_note_cjk_bigrams_note
  ON memory_note_cjk_bigrams(note_id);

INSERT INTO memory_note_cjk_bigrams(note_id, gram, tf)
SELECT n_id, gram, COUNT(*) FROM (
  WITH RECURSIVE chunks(n_id, total_len, offset_pos, chunk) AS (
    SELECT id, length(content), 1, substr(content, 1, 256)
    FROM memory_notes
    WHERE length(content) >= 2
      AND content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*'
    UNION ALL
    SELECT n_id, total_len, offset_pos + 255, substr((SELECT content FROM memory_notes WHERE id = n_id), offset_pos + 255, 256)
    FROM chunks
    WHERE offset_pos + 255 < total_len AND offset_pos < 65536
  ),
  pairs(n_id, chunk, pos, c1, c2) AS (
    SELECT n_id, chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
    FROM chunks
    WHERE length(chunk) >= 2
    UNION ALL
    SELECT n_id, chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
    FROM pairs
    WHERE pos + 1 < length(chunk)
  )
  SELECT n_id, c1 || c2 AS gram
  FROM pairs
  WHERE (
    (unicode(c1) = 0x3005) OR
    (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
    (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
    (unicode(c1) = 0x30FC) OR
    (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
    (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
    (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
    (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
    (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
    (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
    (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
  ) AND (
    (unicode(c2) = 0x3005) OR
    (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
    (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
    (unicode(c2) = 0x30FC) OR
    (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
    (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
    (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
    (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
    (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
    (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
    (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
  )
) GROUP BY n_id, gram;

CREATE TRIGGER memory_notes_cjk_bigrams_ai AFTER INSERT ON memory_notes
WHEN length(new.content) >= 2
  AND new.content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*' BEGIN
  INSERT INTO memory_note_cjk_bigrams(note_id, gram, tf)
  SELECT new.id, gram, COUNT(*) FROM (
    WITH RECURSIVE chunks(total_len, offset_pos, chunk) AS (
      SELECT length(new.content), 1, substr(new.content, 1, 256)
      UNION ALL
      SELECT total_len, offset_pos + 255, substr(new.content, offset_pos + 255, 256)
      FROM chunks
      WHERE offset_pos + 255 < total_len AND offset_pos < 65536
    ),
    pairs(chunk, pos, c1, c2) AS (
      SELECT chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
      FROM chunks
      WHERE length(chunk) >= 2
      UNION ALL
      SELECT chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
      FROM pairs
      WHERE pos + 1 < length(chunk)
    )
    SELECT c1 || c2 AS gram
    FROM pairs
    WHERE (
      (unicode(c1) = 0x3005) OR
      (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c1) = 0x30FC) OR
      (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
    ) AND (
      (unicode(c2) = 0x3005) OR
      (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c2) = 0x30FC) OR
      (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
    )
  ) GROUP BY gram;
END;

CREATE TRIGGER memory_notes_cjk_bigrams_au AFTER UPDATE OF content ON memory_notes
WHEN old.content <> new.content BEGIN
  DELETE FROM memory_note_cjk_bigrams WHERE note_id = old.id;
  INSERT INTO memory_note_cjk_bigrams(note_id, gram, tf)
  SELECT new.id, gram, COUNT(*) FROM (
    WITH RECURSIVE chunks(total_len, offset_pos, chunk) AS (
      SELECT length(new.content), 1, substr(new.content, 1, 256)
      WHERE length(new.content) >= 2
        AND new.content GLOB '*[々ぁ-ゖァ-ヺー㐀-䶿一-鿿豈-﫿가-힣ᄀ-ᇿㄱ-㆏𠀀-𯨟]*'
      UNION ALL
      SELECT total_len, offset_pos + 255, substr(new.content, offset_pos + 255, 256)
      FROM chunks
      WHERE offset_pos + 255 < total_len AND offset_pos < 65536
    ),
    pairs(chunk, pos, c1, c2) AS (
      SELECT chunk, 1, substr(chunk, 1, 1), substr(chunk, 2, 1)
      FROM chunks
      WHERE length(chunk) >= 2
      UNION ALL
      SELECT chunk, pos + 1, substr(chunk, pos + 1, 1), substr(chunk, pos + 2, 1)
      FROM pairs
      WHERE pos + 1 < length(chunk)
    )
    SELECT c1 || c2 AS gram
    FROM pairs
    WHERE (
      (unicode(c1) = 0x3005) OR
      (unicode(c1) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c1) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c1) = 0x30FC) OR
      (unicode(c1) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c1) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c1) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c1) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c1) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c1) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c1) BETWEEN 0x20000 AND 0x2FA1F)
    ) AND (
      (unicode(c2) = 0x3005) OR
      (unicode(c2) BETWEEN 0x3041 AND 0x3096) OR
      (unicode(c2) BETWEEN 0x30A1 AND 0x30FA) OR
      (unicode(c2) = 0x30FC) OR
      (unicode(c2) BETWEEN 0x3400 AND 0x4DBF) OR
      (unicode(c2) BETWEEN 0x4E00 AND 0x9FFF) OR
      (unicode(c2) BETWEEN 0xF900 AND 0xFAFF) OR
      (unicode(c2) BETWEEN 0xAC00 AND 0xD7AF) OR
      (unicode(c2) BETWEEN 0x1100 AND 0x11FF) OR
      (unicode(c2) BETWEEN 0x3130 AND 0x318F) OR
      (unicode(c2) BETWEEN 0x20000 AND 0x2FA1F)
    )
  ) GROUP BY gram;
END;

-- Opt-in local semantic embeddings for messages (MEM-013).
-- Both message_id and session_id are NOT NULL with ON DELETE CASCADE so
-- deleting either a message or a session removes every derived vector row
-- transactionally.
CREATE TABLE message_embeddings (
  message_id TEXT PRIMARY KEY NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  model TEXT NOT NULL CHECK (length(model) > 0),
  dimensions INTEGER NOT NULL CHECK (dimensions > 0 AND dimensions <= 8192),
  content_hash TEXT NOT NULL CHECK (length(content_hash) > 0),
  vector_blob BLOB NOT NULL CHECK (length(vector_blob) = dimensions * 4),
  norm REAL NOT NULL CHECK (norm >= 0.0),
  updated_at TEXT NOT NULL
);

CREATE INDEX idx_message_embeddings_session_model
  ON message_embeddings(session_id, model);

CREATE INDEX idx_message_embeddings_model
  ON message_embeddings(model);

-- Drop stale vector immediately whenever message content changes (for example
-- when an assistant placeholder is filled in or edited).
CREATE TRIGGER messages_embeddings_invalidate_au AFTER UPDATE OF content ON messages
WHEN old.content <> new.content BEGIN
  DELETE FROM message_embeddings WHERE message_id = old.id;
END;

-- Opt-in local semantic embeddings for accepted memory beliefs (MEM-013).
-- Candidates in inbox/ are never embedded; deleting or withdrawing a note
-- drops its vector immediately.
CREATE TABLE memory_embeddings (
  note_id TEXT PRIMARY KEY NOT NULL REFERENCES memory_notes(id) ON DELETE CASCADE,
  model TEXT NOT NULL CHECK (length(model) > 0),
  dimensions INTEGER NOT NULL CHECK (dimensions > 0 AND dimensions <= 8192),
  content_hash TEXT NOT NULL CHECK (length(content_hash) > 0),
  vector_blob BLOB NOT NULL CHECK (length(vector_blob) = dimensions * 4),
  norm REAL NOT NULL CHECK (norm >= 0.0),
  updated_at TEXT NOT NULL
);

CREATE INDEX idx_memory_embeddings_model
  ON memory_embeddings(model);

CREATE TRIGGER memory_notes_embeddings_invalidate_au AFTER UPDATE OF content, status ON memory_notes
WHEN old.content <> new.content OR new.status = 'withdrawn' BEGIN
  DELETE FROM memory_embeddings WHERE note_id = old.id;
END;
