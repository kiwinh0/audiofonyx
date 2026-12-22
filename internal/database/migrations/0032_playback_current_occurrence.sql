ALTER TABLE user_playback ADD COLUMN current_index INTEGER CHECK (current_index >= 0);
