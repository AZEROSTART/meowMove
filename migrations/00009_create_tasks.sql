-- +goose Up
CREATE TABLE task_templates (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    key         TEXT        UNIQUE NOT NULL,
    title       TEXT        NOT NULL,
    subtitle    TEXT        NOT NULL DEFAULT '',
    icon        TEXT        NOT NULL DEFAULT '✅',
    reward      INTEGER     NOT NULL DEFAULT 1 CHECK (reward > 0),
    sort_order  INTEGER     NOT NULL DEFAULT 0,
    active      BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE task_completions (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_template_id   UUID        NOT NULL REFERENCES task_templates(id) ON DELETE CASCADE,
    completed_date     DATE        NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, task_template_id, completed_date)
);

CREATE INDEX idx_task_completions_user_date ON task_completions (user_id, completed_date);

-- Seed: 5 daily tasks matching existing iOS UI
INSERT INTO task_templates (key, title, subtitle, icon, reward, sort_order) VALUES
('morning_run',   '晨跑 30 分钟', '在早上9点前完成',   '🏃', 2, 1),
('walk_with_cat', '遛猫 20 分钟', '带小橘去公园散步',   '🐱', 3, 2),
('drink_water',   '喝水 8 杯',   '每2小时喝一杯水',    '💧', 1, 3),
('stretch',       '拉伸 15 分钟', '运动后做拉伸放松',   '🧘', 2, 4),
('evening_walk',  '晚间散步',    '晚饭后步行1公里',    '🌙', 2, 5);

-- +goose Down
DROP TABLE IF EXISTS task_completions;
DROP TABLE IF EXISTS task_templates;
