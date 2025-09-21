CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

DO $$ BEGIN
	CREATE TYPE user_role AS ENUM ('user', 'admin', 'manager');
EXCEPTION
	WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
	CREATE TYPE user_status AS ENUM ('active', 'inactive', 'banned', 'pending');
EXCEPTION
	WHEN duplicate_object THEN null;
END $$;

CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
	username VARCHAR(50) NOT NULL UNIQUE,
	email VARCHAR(100) NOT NULL UNIQUE,
	password_hash VARCHAR(255) NOT NULL,
	role user_role NOT NULL DEFAULT 'user',
	status user_status NOT NULL DEFAULT 'active',
	email_verified BOOLEAN NOT NULL DEFAULT FALSE,
	mfa_enabled BOOLEAN NOT NULL DEFAULT FALSE,
	last_login TIMESTAMP WITH TIME ZONE,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
