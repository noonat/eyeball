-- A comment made on a removed row is stored at level file with its quoted text
-- and, from here on, the row's number on the left side of the comparison. A
-- removed row has a different number against the review's base than against
-- the previous round, so old_base says which side it was read from: 1 for the
-- base, 0 for the previous round. A comment stored before this has no old
-- line, which was never recorded, and stays among its file's comments.
--
-- Both are added with ALTER TABLE, so no table is rebuilt and no existing row
-- is rewritten. old_line comes first because a column CHECK can name only the
-- columns declared before it. SQLite checks the new constraint against every
-- row already stored, and every one of them passes: old_line is NULL and
-- old_base is 0.
ALTER TABLE comments ADD COLUMN old_line INTEGER
    CHECK (old_line IS NULL OR (old_line >= 1 AND level = 'file'));

ALTER TABLE comments ADD COLUMN old_base INTEGER NOT NULL DEFAULT 0
    CHECK (old_base IN (0, 1) AND (old_base = 0 OR old_line IS NOT NULL));
