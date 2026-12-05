-- A paused routine creates no new action items until it is resumed.
ALTER TABLE public.recurring_action_items ADD COLUMN IF NOT EXISTS paused_at timestamptz;
