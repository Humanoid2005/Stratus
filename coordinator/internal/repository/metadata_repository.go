package repository

import "context"

// MetadataRepository stores user-defined key-value metadata of objects.
type MetadataRepository struct{ db DBTX }

func (r *MetadataRepository) UpsertAll(ctx context.Context, objectID string, metadata map[string]string) error {
	for key, value := range metadata {
		_, err := exec(ctx, r.db, `
			INSERT INTO object_custom_metadata (object_id, key, value) VALUES ($1, $2, $3)
			ON CONFLICT (object_id, key) DO UPDATE SET value = EXCLUDED.value`, objectID, key, value)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *MetadataRepository) Find(ctx context.Context, objectID string) (map[string]string, error) {
	rows, err := r.db.Query(ctx, `SELECT key, value FROM object_custom_metadata WHERE object_id = $1`, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		result[key] = value
	}
	return result, rows.Err()
}
