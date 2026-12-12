-- Pages are addressed by their path (/schmuck/ringe/eichenstein). Equal names on one level get the id as suffix, so the unique index can exist.
UPDATE pages SET slug = slug || '-' || id
WHERE deleted_at IS NULL
  AND (id NOT IN (SELECT MIN(id) FROM pages WHERE deleted_at IS NULL GROUP BY parent_id, slug)
       OR (parent_id = 1 AND slug IN ('edit', 'api', 'static', 'media', 'login', 'invite', 'imprint', 'privacy', 'healthz')));

ALTER TABLE pages ADD COLUMN path TEXT NOT NULL DEFAULT '';

WITH RECURSIVE p(id, path) AS (
  SELECT id, '/' FROM pages WHERE id = 1
  UNION ALL
  SELECT c.id, CASE WHEN p.path = '/' THEN '/' ELSE p.path || '/' END || c.slug FROM pages c JOIN p ON c.parent_id = p.id
)
UPDATE pages SET path = (SELECT path FROM p WHERE p.id = pages.id) WHERE id IN (SELECT id FROM p);

CREATE UNIQUE INDEX pages_path ON pages(path) WHERE deleted_at IS NULL;
