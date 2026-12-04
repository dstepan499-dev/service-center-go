-- Apply once to an existing database; never grants access to app_users.
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='fixflow_report') THEN
  CREATE ROLE fixflow_report LOGIN PASSWORD 'fixflow_local_reports_2026';
 END IF;
END $$;
ALTER ROLE fixflow_report LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION;
ALTER ROLE fixflow_report SET default_transaction_read_only = on;
ALTER ROLE fixflow_report SET statement_timeout = '5s';
GRANT CONNECT ON DATABASE service_center_db TO fixflow_report;
GRANT USAGE ON SCHEMA public TO fixflow_report;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT SELECT ON cities,streets,banks,item_types,manufacturers,brands,faults,
 specializations,departments,qualifications,positions,individuals,legal_entities,
 discount_cards,employees,employment_records,suppliers,spare_parts,items,orders,
 order_faults,order_parts TO fixflow_report;