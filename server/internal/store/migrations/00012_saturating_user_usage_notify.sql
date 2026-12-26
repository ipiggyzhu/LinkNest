-- +goose Up
DROP TRIGGER users_notify_update ON users;
CREATE TRIGGER users_notify_update AFTER UPDATE ON users FOR EACH ROW
    WHEN (OLD.plan_id IS DISTINCT FROM NEW.plan_id
       OR OLD.uuid IS DISTINCT FROM NEW.uuid
       OR OLD.banned IS DISTINCT FROM NEW.banned
       OR OLD.expires_at IS DISTINCT FROM NEW.expires_at
       OR OLD.speed_limit_mbps IS DISTINCT FROM NEW.speed_limit_mbps
       OR OLD.device_limit IS DISTINCT FROM NEW.device_limit
       OR (OLD.used_up::numeric + OLD.used_down::numeric < OLD.transfer_bytes::numeric)
          IS DISTINCT FROM (NEW.used_up::numeric + NEW.used_down::numeric < NEW.transfer_bytes::numeric))
    EXECUTE FUNCTION linknest_notify_nodes();

-- +goose Down
DROP TRIGGER users_notify_update ON users;
CREATE TRIGGER users_notify_update AFTER UPDATE ON users FOR EACH ROW
    WHEN (OLD.plan_id IS DISTINCT FROM NEW.plan_id
       OR OLD.uuid IS DISTINCT FROM NEW.uuid
       OR OLD.banned IS DISTINCT FROM NEW.banned
       OR OLD.expires_at IS DISTINCT FROM NEW.expires_at
       OR OLD.speed_limit_mbps IS DISTINCT FROM NEW.speed_limit_mbps
       OR OLD.device_limit IS DISTINCT FROM NEW.device_limit
       OR (OLD.used_up + OLD.used_down < OLD.transfer_bytes) IS DISTINCT FROM (NEW.used_up + NEW.used_down < NEW.transfer_bytes))
    EXECUTE FUNCTION linknest_notify_nodes();
