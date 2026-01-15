# PocketBase Migration Tool

This tool converts PocketBase JSON exports to PostgreSQL SQL migrations.

## Usage

1. Export your PocketBase data as JSON (from PocketBase admin panel)

2. Run the migration tool:

```bash
go run migrations/pocketbase_migration.go input.json output.sql
```

3. Review the generated SQL file

4. Apply the migration:

```bash
psql -U postgres -d freelance_marketplace -f output.sql
```

## PocketBase Export Format

The tool expects a JSON file with the following structure:

```json
{
  "collections": [
    {
      "id": "collection_id",
      "name": "collection_name",
      "type": "base",
      "schema": [
        {
          "id": "field_id",
          "name": "field_name",
          "type": "text",
          "required": true,
          "unique": false
        }
      ],
      "indexes": []
    }
  ],
  "records": [
    {
      "id": "record_id",
      "collectionId": "collection_id",
      "collectionName": "collection_name",
      "created": "2024-01-01T00:00:00Z",
      "updated": "2024-01-01T00:00:00Z",
      "data": {
        "field_name": "value"
      }
    }
  ]
}
```

## Field Type Mapping

| PocketBase Type | PostgreSQL Type |
|----------------|-----------------|
| text | TEXT |
| number | DECIMAL(12, 2) |
| bool | BOOLEAN |
| date | TIMESTAMP |
| select | VARCHAR(255) |
| json | JSONB |
| email | VARCHAR(255) |
| url | TEXT |
| relation | UUID |

## Notes

- All tables will have `id`, `created_at`, `updated_at`, and `deleted_at` columns added
- Soft delete support is automatically added
- UUIDs are preserved from PocketBase
- Timestamps are converted from PocketBase format to PostgreSQL format
