begin;

-- Shared building blocks used by every later migration: extensions and the
-- natural-sort collation.

-- Extensions
-- ============================================================================
create extension if not exists "pg_trgm";

-- Collation
-- ============================================================================
create collation numeric (provider = icu, locale = 'en-u-kn-true');

commit;
