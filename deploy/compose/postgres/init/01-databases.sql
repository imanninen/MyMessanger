-- Database per service: each service owns its database and connects with its own role.
-- Runs only when the postgres volume is empty (first start). Passwords are dev only.
-- By default every role may CONNECT to every database (granted to PUBLIC), so we revoke it:
-- only the owner (and superuser) can connect.

CREATE ROLE auth_service LOGIN PASSWORD 'auth_service';
CREATE DATABASE auth OWNER auth_service;
REVOKE CONNECT ON DATABASE auth FROM PUBLIC;

CREATE ROLE chat_service LOGIN PASSWORD 'chat_service';
CREATE DATABASE chat OWNER chat_service;
REVOKE CONNECT ON DATABASE chat FROM PUBLIC;
