-- 由官方 postgres 镜像在空数据卷上执行，应用只拥有 adminx 数据库。
\getenv app_password ADMINX_DB_PASSWORD
CREATE ROLE adminx LOGIN PASSWORD :'app_password' NOSUPERUSER NOCREATEDB NOCREATEROLE;
ALTER DATABASE adminx OWNER TO adminx;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA public TO adminx;
