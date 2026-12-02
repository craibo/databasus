-- +goose Up
-- Fork patch: Google Drive storages are kept in this fork, so upstream's refusal and table drops are
-- skipped. The file stays under its upstream name so the migration history matches upstream's and
-- merges leave the migration order untouched. See docs/fork-google-drive.md.
SELECT 1;

-- +goose Down
SELECT 1;
