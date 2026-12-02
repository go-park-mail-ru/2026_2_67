CREATE OR REPLACE FUNCTION update_auth_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE TRIGGER user_updated_at BEFORE UPDATE ON "user"
FOR EACH ROW EXECUTE FUNCTION update_auth_updated_at();
CREATE TRIGGER buyer_updated_at BEFORE UPDATE ON buyer
FOR EACH ROW EXECUTE FUNCTION update_auth_updated_at();
