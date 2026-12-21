package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// GetApprovedTemplateCategory retrieves the category of an approved
// template belonging to the specified merchant and WhatsApp account.
func (r *WhatsAppTemplateRepository) GetApprovedTemplateCategory(
	ctx context.Context,
	merchantID int64,
	accountID int64,
	templateName string,
	language string,
) (string, error) {

	if r == nil || r.DB == nil {
		return "", fmt.Errorf("database connection is not configured")
	}

	if merchantID <= 0 || accountID <= 0 {
		return "", fmt.Errorf("valid merchant and WhatsApp account IDs are required")
	}

	templateName = strings.TrimSpace(templateName)
	language = strings.TrimSpace(language)

	if templateName == "" || language == "" {
		return "", fmt.Errorf("template name and language are required")
	}

	var category string

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT t.category
		FROM whatsapp_message_templates t
		INNER JOIN whatsapp_accounts a
			ON a.id = t.whatsapp_account_id
		WHERE a.merchant_id = ?
			AND t.whatsapp_account_id = ?
			AND t.name = ?
			AND t.language = ?
			AND t.status = 'APPROVED'
		LIMIT 1`,
		merchantID,
		accountID,
		templateName,
		language,
	).Scan(&category)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("approved WhatsApp template not found")
		}
		return "", fmt.Errorf("failed to retrieve template category: %w", err)
	}

	category = strings.ToUpper(strings.TrimSpace(category))

	if category == "" {
		return "", fmt.Errorf("approved template has no pricing category")
	}

	return category, nil
}
