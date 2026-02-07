-- Create analysis_cursors table
CREATE TABLE IF NOT EXISTS analysis_cursors (
    conversation_id VARCHAR(36) PRIMARY KEY,
    last_analyzed TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create index for better performance
CREATE INDEX IF NOT EXISTS idx_analysis_cursors_updated_at ON analysis_cursors(updated_at);
