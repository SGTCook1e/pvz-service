CREATE TABLE IF NOT EXISTS pvz (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    registration_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    city TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS receptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    date_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    pvz_id UUID NOT NULL REFERENCES pvz(id),
    status TEXT NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress','close'))
); 

CREATE TABLE IF NOT EXISTS products(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    date_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    type TEXT NOT NULL CHECK(type IN ('электроника','одежда','обувь')),
    reception_id UUID NOT NULL REFERENCES receptions(id)
);

CREATE INDEX IF NOT EXISTS idx_receptions_pvz_status ON receptions(pvz_id,status);
CREATE INDEX IF NOT EXISTS idx_products_reception ON products(reception_id);