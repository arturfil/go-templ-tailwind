-- Add tags column to urls table
ALTER TABLE urls ADD COLUMN IF NOT EXISTS tags TEXT[] DEFAULT '{}';

-- Create index on tags for faster filtering
CREATE INDEX IF NOT EXISTS idx_urls_tags ON urls USING GIN(tags);
