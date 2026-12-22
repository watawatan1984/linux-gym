ALTER TABLE scenario_runs ADD COLUMN mode TEXT NOT NULL DEFAULT 'normal' CHECK (mode IN ('normal', 'guide'));
ALTER TABLE scenario_runs ADD COLUMN guide_step INTEGER NOT NULL DEFAULT 0 CHECK (guide_step >= 0);
ALTER TABLE scenario_runs ADD COLUMN guide_generation INTEGER NOT NULL DEFAULT 0 CHECK (guide_generation >= 0);
