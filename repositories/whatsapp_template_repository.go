package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"whatsapp-notification-api/models"
)

type WhatsAppTemplateRepository struct {
	DB *sql.DB
}

func NewWhatsAppTemplateRepository(db *sql.DB) *WhatsAppTemplateRepository {
	return &WhatsAppTemplateRepository{
		DB: db,
	}
}

// Create saves a newly submitted template. If the same account/name/language
// already exists, it updates that record instead of failing on the unique key.
func (r *WhatsAppTemplateRepository) Create(
	ctx context.Context,
	template *models.WhatsAppMessageTemplate,
) (int64, error) {
	if template == nil {
		return 0, fmt.Errorf("template is required")
	}

	if template.WhatsAppAccountID <= 0 {
		return 0, fmt.Errorf("valid WhatsApp account ID is required")
	}

	if template.Name == "" {
		return 0, fmt.Errorf("template name is required")
	}

	if template.Language == "" {
		return 0, fmt.Errorf("template language is required")
	}

	if template.Category == "" {
		return 0, fmt.Errorf("template category is required")
	}

	if len(template.Components) == 0 {
		return 0, fmt.Errorf("template components are required")
	}

	if template.Status == "" {
		template.Status = "PENDING"
	}

	result, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO whatsapp_message_templates (
            whatsapp_account_id,
            meta_template_id,
            name,
            language,
            category,
            components,
            status,
            rejection_reason,
            submitted_at,
            status_updated_at,
            last_synced_at
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        ON DUPLICATE KEY UPDATE
            id = LAST_INSERT_ID(id),
            meta_template_id = VALUES(meta_template_id),
            category = VALUES(category),
            components = VALUES(components),
            status = VALUES(status),
            rejection_reason = VALUES(rejection_reason),
            submitted_at = VALUES(submitted_at),
            status_updated_at = VALUES(status_updated_at),
            last_synced_at = VALUES(last_synced_at)`,
		template.WhatsAppAccountID,
		template.MetaTemplateID,
		template.Name,
		template.Language,
		template.Category,
		template.Components,
		template.Status,
		template.RejectionReason,
		template.SubmittedAt,
		template.StatusUpdatedAt,
		template.LastSyncedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to save WhatsApp template: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get template ID: %w", err)
	}

	return id, nil
}

// GetByID retrieves a template belonging to a specific merchant.
func (r *WhatsAppTemplateRepository) GetByID(
	ctx context.Context,
	merchantID int64,
	templateID int64,
) (*models.WhatsAppMessageTemplate, error) {

	template := &models.WhatsAppMessageTemplate{}

	var metaTemplateID sql.NullString
	var rejectionReason sql.NullString
	var submittedAt sql.NullTime
	var statusUpdatedAt sql.NullTime
	var lastSyncedAt sql.NullTime

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT
          t.id,
          t.whatsapp_account_id,
          t.meta_template_id,
          t.name,
          t.language,
          t.category,
          t.components,
          t.status,
          t.rejection_reason,
          t.submitted_at,
          t.status_updated_at,
          t.last_synced_at,
          t.created_at,
          t.updated_at
       FROM whatsapp_message_templates t
       INNER JOIN whatsapp_accounts a
          ON a.id = t.whatsapp_account_id
       WHERE t.id = ?
          AND a.merchant_id = ?`,
		templateID,
		merchantID,
	).Scan(
		&template.ID,
		&template.WhatsAppAccountID,
		&metaTemplateID,
		&template.Name,
		&template.Language,
		&template.Category,
		&template.Components,
		&template.Status,
		&rejectionReason,
		&submittedAt,
		&statusUpdatedAt,
		&lastSyncedAt,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("WhatsApp template not found")
		}
		return nil, fmt.Errorf("failed to retrieve WhatsApp template: %w", err)
	}

	if metaTemplateID.Valid {
		template.MetaTemplateID = &metaTemplateID.String
	}

	if rejectionReason.Valid {
		template.RejectionReason = &rejectionReason.String
	}

	if submittedAt.Valid {
		template.SubmittedAt = &submittedAt.Time
	}

	if statusUpdatedAt.Valid {
		template.StatusUpdatedAt = &statusUpdatedAt.Time
	}

	if lastSyncedAt.Valid {
		template.LastSyncedAt = &lastSyncedAt.Time
	}

	return template, nil
}

// GetByAccountID retrieves all templates belonging to a merchant's account.
func (r *WhatsAppTemplateRepository) GetByAccountID(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]models.WhatsAppMessageTemplate, error) {

	return r.getTemplates(
		ctx,
		merchantID,
		accountID,
		"",
	)
}

// GetApprovedByAccountID retrieves only approved templates.
func (r *WhatsAppTemplateRepository) GetApprovedByAccountID(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]models.WhatsAppMessageTemplate, error) {

	return r.getTemplates(
		ctx,
		merchantID,
		accountID,
		"APPROVED",
	)
}

// Shared template retrieval method.
func (r *WhatsAppTemplateRepository) getTemplates(
	ctx context.Context,
	merchantID int64,
	accountID int64,
	status string,
) ([]models.WhatsAppMessageTemplate, error) {

	query := `SELECT
       t.id,
       t.whatsapp_account_id,
       t.meta_template_id,
       t.name,
       t.language,
       t.category,
       t.components,
       t.status,
       t.rejection_reason,
       t.submitted_at,
       t.status_updated_at,
       t.last_synced_at,
       t.created_at,
       t.updated_at
    FROM whatsapp_message_templates t
    INNER JOIN whatsapp_accounts a
       ON a.id = t.whatsapp_account_id
    WHERE a.merchant_id = ?
       AND t.whatsapp_account_id = ?`

	args := []interface{}{merchantID, accountID}

	if status != "" {
		query += ` AND t.status = ?`
		args = append(args, status)
	}

	query += ` ORDER BY t.created_at DESC`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve WhatsApp templates: %w", err)
	}
	defer rows.Close()

	templates := make([]models.WhatsAppMessageTemplate, 0)

	for rows.Next() {
		var template models.WhatsAppMessageTemplate

		var metaTemplateID sql.NullString
		var rejectionReason sql.NullString
		var submittedAt sql.NullTime
		var statusUpdatedAt sql.NullTime
		var lastSyncedAt sql.NullTime

		err := rows.Scan(
			&template.ID,
			&template.WhatsAppAccountID,
			&metaTemplateID,
			&template.Name,
			&template.Language,
			&template.Category,
			&template.Components,
			&template.Status,
			&rejectionReason,
			&submittedAt,
			&statusUpdatedAt,
			&lastSyncedAt,
			&template.CreatedAt,
			&template.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan WhatsApp template: %w", err)
		}

		if metaTemplateID.Valid {
			template.MetaTemplateID = &metaTemplateID.String
		}

		if rejectionReason.Valid {
			template.RejectionReason = &rejectionReason.String
		}

		if submittedAt.Valid {
			template.SubmittedAt = &submittedAt.Time
		}

		if statusUpdatedAt.Valid {
			template.StatusUpdatedAt = &statusUpdatedAt.Time
		}

		if lastSyncedAt.Valid {
			template.LastSyncedAt = &lastSyncedAt.Time
		}

		templates = append(templates, template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read WhatsApp templates: %w", err)
	}

	return templates, nil
}

// SaveSyncedTemplate inserts a template from Meta or updates its existing record.
func (r *WhatsAppTemplateRepository) SaveSyncedTemplate(
	ctx context.Context,
	template *models.WhatsAppMessageTemplate,
) error {

	if template == nil {
		return fmt.Errorf("template is required")
	}

	if template.WhatsAppAccountID <= 0 {
		return fmt.Errorf("valid WhatsApp account ID is required")
	}

	if template.MetaTemplateID == nil || *template.MetaTemplateID == "" {
		return fmt.Errorf("Meta template ID is required")
	}

	now := time.Now()

	_, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO whatsapp_message_templates (
          whatsapp_account_id,
          meta_template_id,
          name,
          language,
          category,
          components,
          status,
          rejection_reason,
          submitted_at,
          status_updated_at,
          last_synced_at
       ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
       ON DUPLICATE KEY UPDATE
          meta_template_id = VALUES(meta_template_id),
          category = VALUES(category),
          components = VALUES(components),
          status = VALUES(status),
          rejection_reason = VALUES(rejection_reason),
          status_updated_at = VALUES(status_updated_at),
          last_synced_at = VALUES(last_synced_at)`,
		template.WhatsAppAccountID,
		template.MetaTemplateID,
		template.Name,
		template.Language,
		template.Category,
		template.Components,
		template.Status,
		template.RejectionReason,
		template.SubmittedAt,
		template.StatusUpdatedAt,
		&now,
	)

	if err != nil {
		return fmt.Errorf("failed to synchronize WhatsApp template: %w", err)
	}

	return nil
}

// UpdateStatus updates a template's status using its Meta template ID.
func (r *WhatsAppTemplateRepository) UpdateStatus(
	ctx context.Context,
	accountID int64,
	metaTemplateID string,
	status string,
	rejectionReason *string,
) error {

	if accountID <= 0 {
		return fmt.Errorf("valid WhatsApp account ID is required")
	}

	if metaTemplateID == "" {
		return fmt.Errorf("Meta template ID is required")
	}

	if status == "" {
		return fmt.Errorf("template status is required")
	}

	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE whatsapp_message_templates
       SET status = ?,
          rejection_reason = ?,
          status_updated_at = CURRENT_TIMESTAMP(6)
       WHERE whatsapp_account_id = ?
          AND meta_template_id = ?`,
		status,
		rejectionReason,
		accountID,
		metaTemplateID,
	)

	if err != nil {
		return fmt.Errorf("failed to update WhatsApp template status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check template status update: %w", err)
	}

	if rowsAffected == 0 {
		var exists bool

		err := r.DB.QueryRowContext(
			ctx,
			`SELECT EXISTS(
             SELECT 1
             FROM whatsapp_message_templates
             WHERE whatsapp_account_id = ?
                AND meta_template_id = ?
          )`,
			accountID,
			metaTemplateID,
		).Scan(&exists)

		if err != nil {
			return fmt.Errorf("failed to verify WhatsApp template: %w", err)
		}

		if !exists {
			return fmt.Errorf("WhatsApp template not found")
		}
	}

	return nil
}
