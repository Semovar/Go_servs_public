-- Rollback: Remove doorman_user

-- Отозвать права
REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA public FROM doorman_user;
REVOKE ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public FROM doorman_user;
REVOKE USAGE ON SCHEMA public FROM doorman_user;
REVOKE CONNECT ON DATABASE budget_saas FROM doorman_user;

-- Удалить пользователя
DROP USER IF EXISTS doorman_user;

