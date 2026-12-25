\set ON_ERROR_STOP on

CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

SELECT 'CREATE DATABASE hatchet'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'hatchet')
\gexec

SELECT 'CREATE DATABASE langfuse'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'langfuse')
\gexec

SELECT 'CREATE DATABASE langfuse_shadow'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'langfuse_shadow')
\gexec

SELECT 'CREATE DATABASE openfga'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'openfga')
\gexec

SELECT 'CREATE DATABASE license'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'license')
\gexec
