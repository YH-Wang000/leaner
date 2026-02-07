-- Drop indexes
DROP INDEX IF EXISTS idx_messages_created_at;
DROP INDEX IF EXISTS idx_messages_conversation_id;

-- Drop messages table
DROP TABLE IF EXISTS messages;

-- Drop conversations table
DROP TABLE IF EXISTS conversations;
