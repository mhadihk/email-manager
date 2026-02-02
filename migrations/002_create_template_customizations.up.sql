CREATE TABLE template_customizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL UNIQUE,
    content_description TEXT,
    linkedin_page_url VARCHAR(500),
    linkedin_enabled BOOLEAN DEFAULT false,
    other_links JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_template_customizations_company_id ON template_customizations(company_id);










