ALTER TABLE "users" ADD COLUMN "session_version" INTEGER NOT NULL DEFAULT 1;

CREATE FUNCTION bump_user_session_version() RETURNS trigger AS $$
BEGIN
  IF NEW.password_hash IS DISTINCT FROM OLD.password_hash
     OR NEW.role IS DISTINCT FROM OLD.role
     OR NEW.active IS DISTINCT FROM OLD.active THEN
    NEW.session_version := OLD.session_version + 1;
  ELSE
    NEW.session_version := OLD.session_version;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_session_version_before_update
BEFORE UPDATE ON "users"
FOR EACH ROW EXECUTE FUNCTION bump_user_session_version();
