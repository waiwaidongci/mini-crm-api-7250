INSERT INTO stages (code, name, sort_order)
VALUES
    ('lead', 'Lead', 1),
    ('contacted', 'Contacted', 2),
    ('qualified', 'Qualified', 3),
    ('proposal', 'Proposal', 4),
    ('negotiation', 'Negotiation', 5),
    ('won', 'Won', 6),
    ('lost', 'Lost', 7)
ON CONFLICT (code) DO NOTHING;
