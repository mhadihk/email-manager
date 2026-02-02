CREATE TABLE smtp_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL UNIQUE,
    server_address VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    encryption_method VARCHAR(50) NOT NULL,
    from_address VARCHAR(255) NOT NULL,
    username VARCHAR(255),
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_smtp_configs_company_id ON smtp_configs(company_id);










