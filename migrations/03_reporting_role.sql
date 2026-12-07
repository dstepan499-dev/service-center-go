DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='service_center_report') THEN
  CREATE ROLE service_center_report LOGIN PASSWORD 'service_center_local_reports_2026';
 END IF;
END $$;
ALTER ROLE service_center_report LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION;
ALTER ROLE service_center_report SET default_transaction_read_only = on;
ALTER ROLE service_center_report SET statement_timeout = '5s';
GRANT CONNECT ON DATABASE service_center_db TO service_center_report;
GRANT USAGE ON SCHEMA public TO service_center_report;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT SELECT ON cities,streets,banks,item_types,manufacturers,brands,faults,
 specializations,departments,qualifications,positions,individuals,legal_entities,
 discount_cards,employees,employment_records,suppliers,spare_parts,items,orders,
 order_faults,order_parts TO service_center_report;