-- Creates one database and one login role per service. Safe to run repeatedly.
-- Run through setup.ps1, which supplies the passwords as environment variables.
\set ON_ERROR_STOP on
\getenv user_pw USER_DB_PASSWORD
\getenv ledger_pw LEDGER_DB_PASSWORD
\getenv budget_pw BUDGET_DB_PASSWORD
\getenv report_pw REPORT_DB_PASSWORD

SELECT format('CREATE ROLE %I LOGIN', r)
FROM unnest(ARRAY['user_svc', 'ledger_svc', 'budget_svc', 'report_svc']) AS r
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r)
\gexec

ALTER ROLE user_svc PASSWORD :'user_pw';
ALTER ROLE ledger_svc PASSWORD :'ledger_pw';
ALTER ROLE budget_svc PASSWORD :'budget_pw';
ALTER ROLE report_svc PASSWORD :'report_pw';

SELECT format('CREATE DATABASE %I OWNER %I', s || '_db', s || '_svc')
FROM unnest(ARRAY['user', 'ledger', 'budget', 'report']) AS s
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = s || '_db')
\gexec

-- By default every role may connect to every database. Limit each to its owner.
REVOKE ALL ON DATABASE user_db, ledger_db, budget_db, report_db FROM PUBLIC;
