-- +goose Up
-- Currency
INSERT INTO currencies (key, display_name) VALUES
    ('fish_treat', '小鱼干');

-- Pet species
INSERT INTO pet_species (species_key, display_name, growth_curve, default_state, asset_refs) VALUES
('cat', '喵咪',
 '[{"level":1,"min_intimacy":0},{"level":2,"min_intimacy":100},{"level":3,"min_intimacy":300},{"level":4,"min_intimacy":700},{"level":5,"min_intimacy":1500}]',
 '{"satiety_max":100,"satiety_decay_per_hour":2.0,"intimacy_per_feed":5,"intimacy_per_play":8,"intimacy_per_daily_visit":2}',
 '{"idle":"cat_idle","happy":"cat_happy","hungry":"cat_hungry","play":"cat_play"}');

-- Reward rules (100 steps = 1 fish_treat; 1 active_minute = 2 fish_treats)
INSERT INTO reward_rules (key, activity_type, source, rate, bonus, active) VALUES
('steps_healthkit', 'steps', 'healthkit', 0.01,
 '{"daily_goal_steps":8000,"daily_goal_reward":50}', TRUE),
('steps_manual', 'steps', 'manual', 0.005,
 '{"daily_manual_cap":30}', TRUE),
('active_minutes_healthkit', 'active_minutes', 'healthkit', 2.0, NULL, TRUE);

-- Item categories
INSERT INTO item_categories (key, display_name) VALUES
    ('food',  '猫粮'),
    ('toy',   '玩具'),
    ('deco',  '装饰');

-- Items
INSERT INTO items (key, category_key, display_name, price, currency_key, effects, active) VALUES
('cat_food_basic', 'food', '基础猫粮', 10, 'fish_treat', '{"satiety":20,"intimacy":5}', TRUE),
('toy_ball',       'toy',  '毛线球',   25, 'fish_treat', '{"intimacy":15,"unlock_anim":"play_ball"}', TRUE),
('deco_bow',       'deco', '蝴蝶结',   50, 'fish_treat', '{"slot":"head","equip":"bow"}', TRUE);

-- +goose Down
DELETE FROM items;
DELETE FROM item_categories;
DELETE FROM reward_rules;
DELETE FROM pet_species;
DELETE FROM currencies;
