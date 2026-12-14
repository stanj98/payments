-- Runs once, when the Postgres data volume is first created.
-- One database per service: each service owns its data.
-- Keeping separate to avoid compromised DB node being read fully
CREATE DATABASE wallet;
CREATE DATABASE auth;
CREATE DATABASE transfer;