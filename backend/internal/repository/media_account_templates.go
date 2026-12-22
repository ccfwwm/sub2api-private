package repository

import (
	"context"
	"encoding/json"

	"github.com/Wei-Shaw/sub2api/internal/media"
)

func (repo *accountRepository) PublishedMediaTemplates(ctx context.Context) (map[media.TemplateRef]media.ProtocolTemplate, error) {
	rows, err := repo.sql.QueryContext(ctx, `SELECT h.id,v.version,v.config FROM media_config_heads h
 JOIN media_config_versions v ON v.id=h.id AND v.kind=h.kind AND v.version=h.published_version
 WHERE h.kind='template' AND v.status='enabled'`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	templates := map[media.TemplateRef]media.ProtocolTemplate{}
	for rows.Next() {
		var ref media.TemplateRef
		var template media.ProtocolTemplate
		var raw []byte
		if err = rows.Scan(&ref.ID, &ref.Version, &raw); err != nil {
			return nil, err
		}
		if json.Unmarshal(raw, &template) == nil && template.Status == "enabled" {
			templates[ref] = template
		}
	}
	return templates, rows.Err()
}
