-- Seed categories
INSERT INTO categories (id, name, slug, description) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Electronics', 'electronics', 'Electronic devices and gadgets'),
    ('22222222-2222-2222-2222-222222222222', 'Clothing', 'clothing', 'Apparel and fashion'),
    ('33333333-3333-3333-3333-333333333333', 'Home & Garden', 'home-garden', 'Home and garden products')
ON CONFLICT (slug) DO NOTHING;
